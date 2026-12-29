// Chat-Verschlüsselung mit dem Signal-Protokoll (Change chat-signal-protokoll).
//
// Dieser Browser ist ein eigenes Gerät. Es meldet sich beim Start ohne Zutun der
// Person an, holt seine Umschläge ab, entschlüsselt jeden genau einmal und legt
// den Inhalt lokal ab. Angezeigt wird immer aus dem lokalen Speicher; der Server
// liefert nur Reihenfolge, Zeit und Kennungen.
//
// Reihenfolge-Regel: Der neue Zustand der Sitzungen ist gespeichert, BEVOR ein
// Geheimtext das Gerät verlässt oder ein Umschlag quittiert wird. Sonst würden
// Schlüssel nach einem Absturz doppelt benutzt oder Nachrichten gingen verloren.
import { api } from '../api'
import { loadInstance } from '../instance'
import * as c from './crypto'
import { clearMediaKeys, registerMediaKey } from './media'
import { anySeenOn, rememberMode, seenMode } from './seen'
import { Bundle, Device, type PublicPreKey } from './signal/signal'
import { loadSignal } from './signal/load'
import * as store from './store'
import type { Batch, Stored } from './store'

export type E2eeStatus =
  | 'off' // Instanz verschlüsselt nicht
  | 'loading'
  | 'ready'
  | 'removed' // die Person hat dieses Gerät abgemeldet
  | 'unavailable' // Impersonation, kein Speicher oder Abruf fehlgeschlagen

export interface OwnDevice {
  id: number
  label: string
  identity: string
  createdAt: string
  lastSeenAt: string
}
export interface E2eeState {
  status: E2eeStatus
  mode: '' | 'prepare' | 'on'
  // Die Instanz hat früher verschlüsselt und meldet jetzt „aus".
  downgraded: boolean
  deviceId: number
  // Eigene Geräte, die seit dem letzten Bestätigen dazugekommen sind.
  newDevices: OwnDevice[]
}

export interface MediaRef {
  k: string
  t: string
  w?: number
  h?: number
}
export interface Payload {
  id: string
  t: 'text' | 'poll'
  text: string
  r: number | null
  q?: string // Kennung der zitierten Nachricht: bindet r an ihren Inhalt
  m?: MediaRef[]
  o?: string[]
}
// Was wirklich verschlüsselt wird: der Inhalt samt Chat, Absender und Zufallswert.
interface Sealed extends Payload {
  conv: number
  u: number
  n: string
}
interface Marker {
  v: 2
  c: string
  d: number
  f: string
  g?: string
}
interface PeerDevice {
  id: number
  identity: string
}
export interface Peer {
  userId: number
  name: string
  devices: PeerDevice[]
}
interface ConvDevices {
  type: 'direct' | 'group'
  members: Peer[]
}
interface DeviceInfo {
  id: number
  nextPreKey: number
  signedId: number
  signedAt: number
}
interface GroupKey {
  id: string
  made: number
  to: number[]
}
interface PeerRecord {
  keys: Record<number, string>
  verified: string[] // geprüfte Geräteschlüssel
  notice?: boolean // neues Gerät, noch nicht angesehen
}
interface ConvRecord {
  members: number[]
  added?: string[]
  firstEnc?: number
  direct?: number
}

const DAY = 86_400_000
const PREKEYS = 50
const PREKEYS_LOW = 20
const ROTATE_KEYS = 7 * DAY
const KEEP_KEYS = 5 // so viele wöchentliche Vorschlüssel bleiben für späte Nachrichten
const ROTATE_GROUP = 14 * DAY
const GROUP_KIND = 7
const GONE_KIND = 0

export const NOT_HERE = 'Diese Nachricht ist nur auf deinen bisherigen Geräten.'
export const COMING = 'Diese Nachricht wird nachgeliefert, sobald das Gerät der anderen Person online ist.'
export const TAMPERED = 'Nicht lesbar: Die Echtheitsprüfung dieser Nachricht ist fehlgeschlagen.'
const LEGACY = 'Nicht lesbar: Diese Nachricht nutzt eine frühere Verschlüsselung.'

export class NotReadyError extends Error {}
class StaleError extends Error {}

// Meldung eigener Fehler; null bei allem anderen (→ errorMessage).
export function encryptionMessage(e: unknown): string | null {
  return e instanceof NotReadyError && e.message ? e.message : null
}

const OFF: E2eeState = { status: 'off', mode: '', downgraded: false, deviceId: 0, newDevices: [] }
let me = 0
let state = OFF
let plaintextAllowed = false
const listeners = new Set<() => void>()
const convs = new Map<number, Promise<ConvDevices>>()
const payloads = new Map<number, Payload>()
const names = new Map<number, string>()
const newMembers = new Map<number, Set<string>>()
const notices = new Map<number, { name: string; verified: boolean }>() // Einzelchat → neues Gerät
const directs = new Map<number, number>() // Einzelchat → Gegenüber, wie in der Chatliste angezeigt
const shown = new Map<number, Set<number>>() // Mitglieder, wie in der Chatliste angezeigt
const waiting = new Set<number>() // Nachrichten, um deren Wiederholung gebeten wurde

export const getState = () => state
export function subscribe(fn: () => void): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}
function setState(next: Partial<E2eeState>) {
  state = { ...state, ...next }
  listeners.forEach((fn) => fn())
}

function clear() {
  device?.free()
  device = null
  plaintextAllowed = false
  for (const m of [convs, payloads, names, newMembers, notices, waiting]) m.clear()
  clearMediaKeys()
}
export function stop() {
  me = 0
  clearTimeout(retry)
  clear()
  directs.clear()
  shown.clear()
  setState(OFF)
}

// ── Gerät ───────────────────────────────────────────────────────────────────

let device: Device | null = null
let deviceVersion = -1
let chain: Promise<unknown> = Promise.resolve()

// Nur ein Tab arbeitet gleichzeitig mit den Schlüsseln.
function lock<T>(fn: () => Promise<T>): Promise<T> {
  if (typeof navigator !== 'undefined' && navigator.locks) {
    return navigator.locks.request(`teamwerk-chat-${me}`, fn) as Promise<T>
  }
  const run = chain.then(fn, fn)
  chain = run.catch(() => {})
  return run
}

interface Box {
  user: number
  dev: Device
  info: DeviceInfo
  self: string
  save: (extra?: Batch) => Promise<void>
}
const address = (userId: number, deviceId: number) => `${userId}:${deviceId}`

// exclusive gibt das Gerät im aktuellen Stand heraus. Bei jedem Fehler wird der
// Stand im Arbeitsspeicher verworfen; gültig ist nur, was gespeichert wurde.
function exclusive<T>(fn: (b: Box) => Promise<T>): Promise<T> {
  const user = me
  return lock(async () => {
    const info = await store.kv<DeviceInfo>(user, 'device')
    if (user === 0 || user !== me || !info?.id) throw new NotReadyError('Die Verschlüsselung ist noch nicht bereit. Bitte gleich noch einmal versuchen.')
    const version = (await store.kv<number>(user, 'version')) ?? 0
    if (!device || deviceVersion !== version) {
      device?.free()
      device = Device.load(await store.signalRows(user))
      deviceVersion = version
    }
    const dev = device
    const save = async (extra: Batch = {}) => {
      await store.commit(user, { ...extra, signal: dev.takeChanges(), kv: { ...extra.kv, version: deviceVersion + 1 } })
      deviceVersion++
    }
    try {
      return await fn({ user, dev, info, self: address(user, info.id), save })
    } catch (e) {
      if (device === dev) device = null
      throw e
    }
  })
}

function deviceLabel(): string {
  const ua = navigator.userAgent
  const os = /iPhone/.test(ua) ? 'iPhone' : /iPad/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1) ? 'iPad'
    : /Android/.test(ua) ? 'Android' : /Windows/.test(ua) ? 'Windows' : /Macintosh/.test(ua) ? 'Mac' : /Linux/.test(ua) ? 'Linux' : ''
  const browser = /Firefox|FxiOS/.test(ua) ? 'Firefox' : /Edg/.test(ua) ? 'Edge' : /SamsungBrowser/.test(ua) ? 'Samsung Internet'
    : /Chrome|CriOS/.test(ua) ? 'Chrome' : /Safari/.test(ua) ? 'Safari' : 'Browser'
  return os ? `${browser} auf ${os}` : browser
}
const publicKey = (k: PublicPreKey) => ({ id: k.id, key: c.toB64(k.key), sig: c.toB64(k.signature) })

// register legt ein neues Gerät mit frischer Identität an. Der lokale Verlauf
// bleibt; nur die Schlüssel sind neu.
async function register(user: number): Promise<number> {
  const now = Date.now()
  const dev = Device.create()
  const body = {
    label: deviceLabel(),
    registration: dev.registrationId(),
    identity: c.toB64(dev.identityKey()),
    signed: publicKey(dev.createSignedPreKey(1, now)),
    kyber: publicKey(dev.createKyberPreKey(1, now)),
    preKeys: dev.createPreKeys(1, PREKEYS).map((k) => ({ id: k.id, key: c.toB64(k.key) })),
  }
  const info: DeviceInfo = { id: 0, nextPreKey: PREKEYS + 1, signedId: 1, signedAt: now }
  const version = ((await store.kv<number>(user, 'version')) ?? 0) + 1
  // Erst speichern: Ein Gerät, das seine Schlüssel nicht behalten kann, darf sich
  // nicht anmelden.
  await store.commit(user, { resetSignal: true, signal: dev.takeChanges(), kv: { version, device: info, last: 0, asks: [] } })
  dev.free()
  const { data } = await api.post<{ id: number }>('/chat/e2ee/devices', body)
  await store.commit(user, { kv: { device: { ...info, id: data.id } } })
  void navigator.storage?.persist?.().catch(() => false)
  return data.id
}

interface MeResponse {
  mode: E2eeState['mode']
  impersonated: boolean
  devices: OwnDevice[]
  state: 'active' | 'expired' | 'removed' | 'unknown'
  preKeys: number
}
const fetchMe = async (id: number) => (await api.get<MeResponse>('/chat/e2ee/me', { params: { device: id } })).data

export async function start(userId: number): Promise<void> {
  if (me === userId && state.status !== 'unavailable') return
  clear()
  me = userId
  setState({ ...OFF, status: 'loading' })
  try {
    const info = await store.kv<DeviceInfo>(userId, 'device').catch(() => undefined)
    let remote = await fetchMe(info?.id ?? 0)
    const mode = remote?.mode ?? ''
    if (mode === 'on') rememberMode(userId, 'on')
    const downgraded = mode !== 'on' && seenMode(userId) === 'on'
    if (me !== userId) return
    if (remote?.impersonated) return setState({ status: 'unavailable', mode })
    if (!mode) return setState({ status: 'off', mode, downgraded })
    setState({ mode, downgraded })
    if (remote.state === 'removed') {
      // Abgemeldet heißt auch: Der Verlauf verschwindet von diesem Gerät.
      await forget(userId, info!.id)
      if (me === userId) setState({ status: 'removed' })
      return
    }
    await loadSignal()
    let id = info?.id ?? 0
    if (remote.state !== 'active') {
      id = await lock(async () => {
        // Ein zweiter Tab kann schneller gewesen sein.
        const now = await store.kv<DeviceInfo>(userId, 'device')
        return now?.id && now.id !== info?.id ? now.id : register(userId)
      })
      remote = await fetchMe(id)
    }
    if (me !== userId) return
    for (const m of (await store.kv<number[]>(userId, 'asks')) ?? []) waiting.add(m)
    setState({ status: 'ready', deviceId: id })
    await noticeOwn(remote.devices)
    void maintain(remote.preKeys).catch(() => {})
    void sync().then(serveResends).catch(() => {})
    retryIn = RETRY_MIN
  } catch {
    if (me !== userId) return
    setState({ status: 'unavailable' })
    // Meist nur ein Funkloch: von selbst weiterversuchen, niemand soll neu laden müssen.
    clearTimeout(retry)
    retry = setTimeout(() => { if (me === userId && state.status === 'unavailable') void start(userId) }, retryIn)
    retryIn = Math.min(retryIn * 2, RETRY_MAX)
  }
}
const RETRY_MIN = 3000
const RETRY_MAX = 60_000
let retryIn = RETRY_MIN
let retry: ReturnType<typeof setTimeout> | undefined

// Vorschlüssel nachfüllen und wöchentlich wechseln.
async function maintain(left: number): Promise<void> {
  const body = await exclusive(async ({ dev, info, save }) => {
    const now = Date.now()
    const next = { ...info }
    const out: { preKeys: { id: number; key: string }[]; signed?: object; kyber?: object } = { preKeys: [] }
    if (left < PREKEYS_LOW) {
      out.preKeys = dev.createPreKeys(info.nextPreKey, PREKEYS).map((k) => ({ id: k.id, key: c.toB64(k.key) }))
      next.nextPreKey += PREKEYS
    }
    if (now - info.signedAt > ROTATE_KEYS) {
      next.signedId++
      next.signedAt = now
      out.signed = publicKey(dev.createSignedPreKey(next.signedId, now))
      out.kyber = publicKey(dev.createKyberPreKey(next.signedId, now))
      // Nie negativ: WASM macht daraus eine riesige Zahl und löscht damit alle.
      dev.dropPreKeysBefore(Math.max(0, next.signedId - KEEP_KEYS))
    }
    if (out.preKeys.length === 0 && !out.signed) return null
    await save({ kv: { device: next } })
    return out
  })
  if (body) await api.put(`/chat/e2ee/devices/${state.deviceId}/keys`, body)
}

// ── Eigene Geräte ───────────────────────────────────────────────────────────

async function noticeOwn(devices: OwnDevice[]): Promise<void> {
  const user = me
  const known = await store.kv<number[]>(user, 'own')
  // Beim ersten Start gibt es nichts zu vergleichen.
  if (!known) await store.commit(user, { kv: { own: devices.map((d) => d.id) } })
  const fresh = known ? devices.filter((d) => d.id !== state.deviceId && !known.includes(d.id)) : []
  if (me === user) setState({ newDevices: fresh })
}
export async function ownDevices(): Promise<OwnDevice[]> {
  return (await fetchMe(state.deviceId)).devices
}
export async function confirmDevice(id: number): Promise<void> {
  await store.commit(me, { kv: { own: [...((await store.kv<number[]>(me, 'own')) ?? []), id] } })
  setState({ newDevices: state.newDevices.filter((d) => d.id !== id) })
}
export async function removeDevice(id: number): Promise<void> {
  await api.delete(`/chat/e2ee/devices/${id}`)
  convs.clear()
  if (id === state.deviceId) {
    await lock(() => forget(me, id))
    payloads.clear()
    setState({ status: 'removed', newDevices: [] })
  } else {
    setState({ newDevices: state.newDevices.filter((d) => d.id !== id) })
  }
}
async function forget(user: number, id: number): Promise<void> {
  device?.free()
  device = null
  await store.wipe(user)
  // Nur die Nummer bleibt: Daran erkennt der nächste Start die Abmeldung.
  await store.commit(user, { kv: { device: { id, nextPreKey: 0, signedId: 0, signedAt: 0 } } })
}
// Nach einer Abmeldung auf ausdrücklichen Wunsch wieder anmelden.
export async function rejoin(): Promise<void> {
  const user = me
  await loadSignal()
  await lock(() => register(user))
  me = 0
  await start(user)
}

// ── Ereignisse ──────────────────────────────────────────────────────────────

// Von der AppShell für jedes Chat-Ereignis aufgerufen, auch wenn der Chat zu ist.
export async function onChatEvent(event: string): Promise<void> {
  if (state.status !== 'ready') return
  try {
    if (event.startsWith('chat:keys-changed')) {
      convs.clear()
      if (Number(event.split(':')[2]) === me) {
        const remote = await fetchMe(state.deviceId)
        if (remote.state === 'removed') {
          const user = me
          me = 0
          await start(user)
          return
        }
        await noticeOwn(remote.devices)
      }
      await serveResends()
    } else if (event === 'chat:resend') await serveResends()
    else if (event === 'chat:transfer') transferHere?.()
    else if (event.startsWith('chat:new-message') || event.startsWith('chat:resent') || event === 'chat:report') await sync()
  } catch {
    // Beim nächsten Anlass erneut.
  }
}

// ── Klartext-Sperre ─────────────────────────────────────────────────────────

export function acceptDowngrade(): void {
  plaintextAllowed = true
  rememberMode(me, 'accepted')
  setState({ downgraded: false })
}

// shouldEncrypt entscheidet vor jedem Schreiben. Wirft, wenn verschlüsselt
// werden müsste, es aber nicht geht: nie still auf Klartext ausweichen. Auch
// nicht, solange der Zustand noch lädt: der Server lehnte Klartext zwar ab,
// hätte ihn dann aber schon gesehen.
export async function shouldEncrypt(): Promise<boolean> {
  if (state.status === 'off' || state.status === 'loading' || state.status === 'unavailable') {
    const expected = state.mode === 'on' || (await loadInstance()).chat_e2ee === 'on' || anySeenOn()
    if (expected && !plaintextAllowed && getState().status !== 'ready') {
      throw new NotReadyError('Die Verschlüsselung ist noch nicht bereit. Bitte gleich noch einmal versuchen.')
    }
  }
  if (state.downgraded && !plaintextAllowed) {
    throw new NotReadyError('Der Server meldet, dass die Verschlüsselung aus ist. Bitte erst oben bestätigen.')
  }
  if (state.mode !== 'on') return false
  if (state.status !== 'ready') throw new NotReadyError('Dieses Gerät ist für verschlüsselte Chats abgemeldet.')
  return true
}

// ── Empfänger ───────────────────────────────────────────────────────────────

function note(convId: number, name: string) {
  newMembers.set(convId, (newMembers.get(convId) ?? new Set()).add(name))
}
export const newMemberNames = (convId: number) => [...(newMembers.get(convId) ?? [])]
export const deviceNotice = (convId: number) => notices.get(convId)

function conv(convId: number, reload = false): Promise<ConvDevices> {
  let p = convs.get(convId)
  if (!p || reload) {
    p = api.get<ConvDevices>(`/chat/conversations/${convId}/devices`).then(async ({ data }) => {
      await observe(convId, data)
      return data
    })
    convs.set(convId, p)
    p.catch(() => {
      if (convs.get(convId) === p) convs.delete(convId)
    })
  }
  return p
}

// observe vergleicht die gemeldeten Geräte mit dem, was dieses Gerät schon weiß.
// Ein bekanntes Gerät wechselt nie seinen Schlüssel; ein neues erscheint als
// Hinweis, hält aber nichts auf.
async function observe(convId: number, cv: ConvDevices): Promise<void> {
  const user = me
  const rec = (await store.kv<ConvRecord>(user, `conv:${convId}`)) ?? { members: [] }
  const partner = rec.direct ?? directs.get(convId)
  const ids = cv.members.map((m) => m.userId)
  if ((partner !== undefined || cv.type === 'direct') && (ids.some((id) => id !== user && partner !== undefined && id !== partner) || ids.length > 2)) {
    throw new NotReadyError('Der Server meldet weitere Personen in diesem Einzelchat. Die Nachricht wurde nicht gesendet.')
  }
  for (const name of rec.added ?? []) note(convId, name)
  const kv: Record<string, unknown> = {}
  for (const m of cv.members) {
    names.set(m.userId, m.name)
    const peer = await observePeer(user, m, kv)
    if (m.userId === user) continue
    const list = shown.get(convId)
    if ((rec.members.length > 0 && !rec.members.includes(m.userId)) || (list && !list.has(m.userId))) note(convId, m.name)
    if (cv.type === 'direct') {
      if (peer.notice) notices.set(convId, { name: m.name, verified: peer.verified.length > 0 })
      else notices.delete(convId)
    }
  }
  await store.commit(user, {
    kv: { ...kv, [`conv:${convId}`]: { ...rec, members: ids, added: newMemberNames(convId), direct: cv.type === 'direct' ? ids.find((id) => id !== user) : undefined } },
  })
}
async function observePeer(user: number, m: Peer, kv: Record<string, unknown>): Promise<PeerRecord> {
  const rec = (await store.kv<PeerRecord>(user, `peer:${m.userId}`)) ?? { keys: {}, verified: [] }
  const known = Object.keys(rec.keys).length > 0
  const next: PeerRecord = { ...rec, keys: { ...rec.keys } }
  let changed = false
  for (const d of m.devices) {
    const old = rec.keys[d.id]
    if (old === d.identity) continue
    if (old) throw new NotReadyError(`Der Server meldet für ein Gerät von ${m.name} einen anderen Schlüssel als bisher. Bitte melde das dem Verein.`)
    next.keys[d.id] = d.identity
    changed = true
    if (known && m.userId !== user) next.notice = true
  }
  if (changed) kv[`peer:${m.userId}`] = next
  return next
}
export async function dismissNotice(convId: number): Promise<void> {
  const partner = (await store.kv<ConvRecord>(me, `conv:${convId}`))?.direct
  const rec = partner && (await store.kv<PeerRecord>(me, `peer:${partner}`))
  if (rec) await store.commit(me, { kv: { [`peer:${partner}`]: { ...rec, notice: false } } })
  notices.delete(convId)
  setState({})
}

interface Target extends PeerDevice {
  userId: number
}
// openSessions holt für Geräte ohne Sitzung die Schlüsselpakete und baut sie auf.
async function openSessions(b: Box, targets: Target[]): Promise<void> {
  const now = Date.now()
  const fresh = targets.filter((t) => !b.dev.hasSession(address(t.userId, t.id), now))
  for (let i = 0; i < fresh.length; i += 200) {
    const part = fresh.slice(i, i + 200)
    const { data } = await api.post<
      { id: number; userId: number; registration: number; identity: string; signed: Pub; kyber: Pub; preKey: Pub | null }[]
    >('/chat/e2ee/bundles', { devices: part.map((t) => t.id) })
    for (const t of part) {
      const k = data.find((x) => x.id === t.id)
      if (!k) throw new StaleError()
      if (k.userId !== t.userId || k.identity !== t.identity) throw new NotReadyError('Der Server liefert widersprüchliche Schlüssel. Die Nachricht wurde nicht gesendet.')
      const bundle = new Bundle(k.registration, c.fromB64(k.identity))
      bundle.signed(k.signed.id, c.fromB64(k.signed.key), c.fromB64(k.signed.sig))
      bundle.kyber(k.kyber.id, c.fromB64(k.kyber.key), c.fromB64(k.kyber.sig))
      if (k.preKey) bundle.oneTime(k.preKey.id, c.fromB64(k.preKey.key))
      b.dev.startSession(b.self, address(t.userId, t.id), bundle, now)
      bundle.free()
    }
  }
}
interface Pub {
  id: number
  key: string
  sig: string
}
interface Envelope {
  d: number
  k: number
  b: string
}
function sealFor(b: Box, targets: Target[], text: string): Envelope[] {
  const plain = c.pad(text)
  const now = Date.now()
  return targets.map((t) => {
    const s = b.dev.encrypt(b.self, address(t.userId, t.id), plain, now)
    const out = { d: t.id, k: s.kind, b: c.toB64(s.body) }
    s.free()
    return out
  })
}

// ── Senden ──────────────────────────────────────────────────────────────────

const responseOf = (e: unknown) => (e as { response?: { status?: number; data?: { error?: string } } }).response
const isStale = (e: unknown) => e instanceof StaleError || (responseOf(e)?.status === 409 && responseOf(e)?.data?.error === 'devices_stale')

export function newPayload(p: Omit<Payload, 'id'>): Payload {
  const q = p.r === null ? undefined : payloads.get(p.r)?.id
  return { id: c.toB64(c.randomBytes(16)), ...p, ...(q ? { q } : {}) }
}
export const payloadOf = (msgId: number) => payloads.get(msgId)

// sendEncrypted verschlüsselt für jedes Gerät aller Beteiligten (auch die eigenen
// anderen) und übergibt an `post`. Hat sich die Geräteliste geändert, wird sie
// neu geholt und noch einmal verschlüsselt.
export async function sendEncrypted<T>(convId: number, payload: Payload, post: (enc: string) => Promise<T>): Promise<T> {
  const user = me
  const { id, t, text, r, q, m, o } = payload
  const raw = JSON.stringify({ id, t, text, r, q, m, o, conv: convId, u: user, n: c.toB64(c.randomBytes(32)) } satisfies Sealed)
  const k = store.messageKey(convId, user, id)
  const before = await store.message(user, k) // gesetzt beim Bearbeiten
  for (let attempt = 0; ; attempt++) {
    let written = false
    try {
      const cv = await conv(convId, attempt > 0)
      const targets: Target[] = cv.members.flatMap((p) => p.devices.filter((d) => d.id !== state.deviceId).map((d) => ({ ...d, userId: p.userId })))
      const missing = cv.members.filter((p) => p.devices.length === 0).map((p) => p.userId)
      const ids = targets.map((x) => x.id)
      const record: Stored = {
        u: user, k, conv: convId, sender: user, id: before?.id ?? 0, f: c.frank(raw), raw, at: before?.at ?? new Date().toISOString(),
        to: [...new Set([...(before?.to ?? []), ...ids])], missing,
      }
      const { enc, group } = await exclusive(async (b) => {
        const msg = { v: 2, c: id, d: b.info.id, f: record.f, devices: ids, missing }
        let out
        let gk: GroupKey | null = null
        if (cv.type === 'group') {
          gk = (await store.kv<GroupKey>(user, `group:${convId}`)) ?? null
          // Ist ein Gerät weggefallen, darf es mit dem alten Schlüssel nichts mehr lesen.
          if (gk && (gk.to.some((d) => !ids.includes(d)) || Date.now() - gk.made > ROTATE_GROUP)) {
            b.dev.dropGroupKey(b.self, gk.id)
            gk = null
          }
          gk ??= { id: crypto.randomUUID(), made: Date.now(), to: [] }
          const need = targets.filter((x) => !gk!.to.includes(x.id))
          await openSessions(b, need)
          // Legt den Schlüssel auch an, wenn ihn gerade niemand braucht.
          const key = c.toB64(b.dev.groupKey(b.self, gk.id))
          const env = sealFor(b, need, JSON.stringify({ t: 'gk', conv: convId, u: user, key }))
          out = { ...msg, g: c.toB64(b.dev.groupEncrypt(b.self, gk.id, c.pad(raw))), env }
        } else {
          await openSessions(b, targets)
          out = { ...msg, env: sealFor(b, targets, raw) }
        }
        await b.save({ messages: before ? [] : [record], kv: gk ? { [`group:${convId}`]: gk } : {} })
        written = !before
        return { enc: JSON.stringify(out), group: gk && { ...gk, to: ids } }
      })
      const res = await post(enc)
      const msgId = before?.id || Number((res as { data?: { id?: number } } | undefined)?.data?.id ?? 0)
      // Erst jetzt gilt der Gruppenschlüssel als verteilt.
      await lock(async () => {
        const cur = group && (await store.kv<GroupKey>(user, `group:${convId}`))
        await store.commit(user, {
          messages: [{ ...record, id: msgId }],
          kv: cur && cur.id === group.id ? { [`group:${convId}`]: { ...cur, to: [...new Set([...cur.to, ...group.to])] } } : {},
        })
      })
      if (msgId) payloads.set(msgId, JSON.parse(raw) as Payload)
      return res
    } catch (e) {
      // Sicher abgelehnt: der Eintrag hat keine Nachricht. Ohne Antwort kann sie
      // trotzdem angekommen sein, dann findet die Anzeige den Eintrag wieder.
      if (written && responseOf(e)) await store.commit(user, { dropMessages: [k] })
      if (!isStale(e) || attempt >= 3) throw e
    }
  }
}

// serveResends verschlüsselt eigene Nachrichten noch einmal: für Personen, die
// beim Senden noch kein Gerät hatten, und für Geräte, die etwas nicht öffnen
// konnten. Nur dafür: Sonst käme ein untergeschobenes Gerät an alte Nachrichten.
let serving: Promise<void> | null = null
let serveAgain = false
function serveResends(): Promise<void> {
  if (serving) {
    serveAgain = true
    return serving
  }
  serving = (async () => {
    do {
      serveAgain = false
      await doServe()
    } while (serveAgain)
  })().finally(() => { serving = null })
  return serving
}
async function doServe(): Promise<void> {
  if (state.status !== 'ready' || state.mode !== 'on') return
  const user = me
  const { data } = await api.get<{ messageId: number; conversationId: number; userId: number; deviceId: number }[]>(
    '/chat/e2ee/resends', { params: { device: state.deviceId } })
  const renewed = new Set<number>()
  const loaded = new Set<number>()
  for (const it of data ?? []) {
    try {
      const rec = (await store.byServerId(user, it.messageId)).find((x) => x.sender === user && x.conv === it.conversationId)
      const allowed = rec && (it.deviceId ? rec.to?.includes(it.deviceId) : rec.missing?.includes(it.userId))
      let env: Envelope[] = []
      if (allowed) {
        const cv = await conv(it.conversationId, !loaded.has(it.conversationId))
        loaded.add(it.conversationId)
        const peer = cv.members.find((p) => p.userId === it.userId)
        const targets = (peer?.devices ?? []).filter((d) => !it.deviceId || d.id === it.deviceId).map((d) => ({ ...d, userId: it.userId }))
        if (targets.length === 0) continue
        env = await exclusive(async (b) => {
          for (const t of targets) {
            if (!it.deviceId || renewed.has(t.id)) continue
            b.dev.dropSession(address(t.userId, t.id))
            renewed.add(t.id)
          }
          await openSessions(b, targets)
          const out = sealFor(b, targets, rec.raw)
          const ids = targets.map((t) => t.id)
          const gk = await store.kv<GroupKey>(user, `group:${it.conversationId}`)
          await b.save({
            messages: [{ ...rec, to: [...new Set([...(rec.to ?? []), ...ids])], missing: rec.missing?.filter((x) => x !== it.userId) }],
            // Den Gruppenschlüssel hat das Gerät dann auch nicht: mit der nächsten
            // Nachricht noch einmal mitschicken.
            kv: gk && it.deviceId ? { [`group:${it.conversationId}`]: { ...gk, to: gk.to.filter((d) => !ids.includes(d)) } } : {},
          })
          return out
        })
      }
      await api.post(`/chat/messages/${it.messageId}/envelopes`, { device: state.deviceId, userId: it.userId, deviceId: it.deviceId, env })
    } catch {
      // Beim nächsten Anlass erneut.
    }
  }
}

// ── Empfangen ───────────────────────────────────────────────────────────────

interface QueueItem {
  id: number
  messageId: number
  conversationId: number
  reportId: number
  userId: number
  deviceId: number
  kind: number
  body: string
  enc: string
  sentAt: string
}

function parseMarker(raw: string): Marker | null {
  try {
    const m = JSON.parse(raw) as Marker
    return m.v === 2 && typeof m.c === 'string' && typeof m.f === 'string' ? m : null
  } catch {
    return null
  }
}

let syncing: Promise<void> | null = null
let syncAgain = false
export function sync(): Promise<void> {
  if (state.status !== 'ready') return Promise.resolve()
  if (syncing) {
    syncAgain = true
    return syncing
  }
  syncing = (async () => {
    do {
      syncAgain = false
      while (await receive());
      await askAgain()
    } while (syncAgain)
  })().finally(() => { syncing = null })
  return syncing
}

// receive holt einen Schwung Umschläge; true = es gibt noch mehr.
function receive(): Promise<boolean> {
  return exclusive(async (b) => {
    const { data } = await api.get<QueueItem[]>('/chat/e2ee/queue', { params: { device: b.info.id } })
    if (!data?.length) return false
    const last = (await store.kv<number>(b.user, 'last')) ?? 0
    const messages = new Map<string, Stored>()
    const drop: string[] = []
    const kv: Record<string, unknown> = {}
    const asks = new Set((await store.kv<number[]>(b.user, 'asks')) ?? [])
    const load = async (k: string) => messages.get(k) ?? (await store.message(b.user, k))

    const accept = async (raw: string, it: QueueItem, mk: Marker) => {
      // Passt der Prüfwert nicht, ist der Umschlag von einer älteren Fassung, oder
      // der Absender hat falsch gerechnet. Beides wird nicht angezeigt.
      if (c.frank(raw) !== mk.f) return
      const p = JSON.parse(raw) as Sealed
      if (p.id !== mk.c || p.conv !== it.conversationId || p.u !== it.userId) return
      const k = store.messageKey(p.conv, p.u, p.id)
      const old = await load(k)
      if (old && old.id !== 0 && old.id !== it.messageId) return // Wiederholung unter fremder Nummer
      messages.set(k, { u: b.user, k, conv: p.conv, sender: p.u, id: it.messageId, f: mk.f, raw, at: it.sentAt })
      asks.delete(it.messageId)
    }

    for (const it of data) {
      // Schon verarbeitet, nur die Quittung kam nicht an.
      if (it.id <= last) continue
      const peer = address(it.userId, it.deviceId)
      try {
        if (it.kind === GONE_KIND) {
          for (const m of await store.byServerId(b.user, it.messageId)) drop.push(m.k)
          for (const [k, m] of messages) if (m.id === it.messageId) messages.delete(k)
          asks.delete(it.messageId)
          continue
        }
        const mk = it.enc ? parseMarker(it.enc) : null
        if (it.kind === GROUP_KIND) {
          if (!mk?.g || mk.d !== it.deviceId) continue // gelöscht oder schon neuere Fassung
          if ((await load(store.messageKey(it.conversationId, it.userId, mk.c)))?.f === mk.f) continue
          await accept(c.unpad(b.dev.groupDecrypt(peer, c.fromB64(mk.g))), it, mk)
          continue
        }
        const text = c.unpad(b.dev.decrypt(b.self, peer, it.kind, c.fromB64(it.body)))
        const msg = JSON.parse(text) as { t: string; u: number; conv?: number; key?: string; msg?: number }
        if (msg.u !== it.userId) continue
        if (msg.t === 'gk') {
          if (msg.conv === it.conversationId) b.dev.acceptGroupKey(peer, c.fromB64(msg.key!))
        } else if (msg.t === 'rk') {
          if (it.reportId) kv[`report:${it.reportId}`] = { key: msg.key, msg: msg.msg, from: it.userId } satisfies ReportKey
        } else if (mk) await accept(text, it, mk)
      } catch {
        if (it.messageId && it.enc) asks.add(it.messageId)
      }
    }
    await b.save({ messages: [...messages.values()], dropMessages: drop, kv: { ...kv, last: data[data.length - 1].id, asks: [...asks] } })
    waiting.clear()
    asks.forEach((x) => waiting.add(x))
    await api.post('/chat/e2ee/queue/ack', { device: b.info.id, upTo: data[data.length - 1].id })
    return data.length >= 200
  })
}

// Bittet die Absender um Wiederholung; je Nachricht und Sitzung einmal.
const asked = new Set<number>()
async function askAgain(): Promise<void> {
  for (const id of waiting) {
    if (asked.has(id)) continue
    try {
      await api.post(`/chat/messages/${id}/resend-request`, { device: state.deviceId })
      asked.add(id)
    } catch (e) {
      if (responseOf(e)?.status === 404) asked.add(id)
    }
  }
}

// ── Anzeigen ────────────────────────────────────────────────────────────────

type Found = { ok: true; payload: Payload } | { ok: false; reason: string; gap: boolean }

async function find(convId: number, senderId: number, msgId: number, enc: string): Promise<Found> {
  if (state.status !== 'ready') return { ok: false, reason: 'Verschlüsselte Nachricht', gap: false }
  const mk = parseMarker(enc)
  if (!mk) return { ok: false, reason: LEGACY, gap: false }
  const k = store.messageKey(convId, senderId, mk.c)
  let rec = await store.message(me, k)
  if (!rec || rec.f !== mk.f) {
    if (waiting.has(msgId)) return { ok: false, reason: COMING, gap: false }
    return { ok: false, reason: NOT_HERE, gap: true }
  }
  // Dieselbe Nachricht darf nicht unter einer zweiten Nummer wieder auftauchen.
  if (rec.id !== 0 && rec.id !== msgId) return { ok: false, reason: TAMPERED, gap: false }
  if (rec.id === 0) {
    rec = { ...rec, id: msgId }
    await store.commit(me, { messages: [rec] })
  }
  const payload = JSON.parse(rec.raw) as Payload
  payloads.set(msgId, payload)
  return { ok: true, payload }
}

interface RawMessage {
  id: number
  senderId: number
  preview: string
  truncated: boolean
  replyToId: number | null
  replyToBody: string | null
  mediaWidth?: number
  mediaHeight?: number
  media?: { id: number; url: string; width?: number; height?: number }[]
  poll: { options: { label: string }[] } | null
  enc?: string
  replyToEnc?: string
  encState?: 'ok' | 'failed'
  encGap?: boolean
  plain?: boolean
  isSystem?: boolean
  deletedAt?: string | null
}

export async function decryptMessages<T>(convId: number, msgs: T[]): Promise<T[]> {
  const list = msgs as unknown as RawMessage[]
  if (state.status === 'off') return msgs
  const user = me
  if (state.status === 'ready') {
    // Den Hinweis auf ein neues Gerät auch zeigen, wenn niemand etwas schreibt.
    if (directs.has(convId) && !convs.has(convId)) void conv(convId).then(() => setState({})).catch(() => {})
    if (await anyMissing(list.map((m) => ({ conv: convId, sender: m.senderId, enc: m.enc })))) await sync().catch(() => {})
    const gone = []
    for (const m of list) if (m.deletedAt) gone.push(...(await store.byServerId(user, m.id)).map((r) => r.k))
    if (gone.length) await store.commit(user, { dropMessages: gone })
  }
  const out: RawMessage[] = []
  for (const raw of list) out.push(await showOne(convId, raw))
  // Klartext nach der ersten verschlüsselten Nachricht kennzeichnen: der Server
  // könnte ihn unter fremdem Namen eingefügt haben.
  const key = `conv:${convId}`
  const rec = state.status === 'ready' ? await store.kv<ConvRecord>(user, key) : undefined
  const first = Math.min(rec?.firstEnc ?? Infinity, ...out.filter((m) => m.encState === 'ok').map((m) => m.id))
  if (state.status === 'ready' && first < (rec?.firstEnc ?? Infinity)) {
    await store.commit(user, { kv: { [key]: { ...(rec ?? { members: [] }), firstEnc: first } } })
  }
  for (const m of out) m.plain = m.id > first && !m.enc && !m.isSystem && !m.deletedAt
  return out as unknown as T[]
}

async function anyMissing(list: { conv: number; sender: number; enc?: string }[]): Promise<boolean> {
  for (const x of list) {
    const mk = x.enc && parseMarker(x.enc)
    if (mk && (await store.message(me, store.messageKey(x.conv, x.sender, mk.c)))?.f !== mk.f) return true
  }
  return false
}

async function showOne(convId: number, raw: RawMessage): Promise<RawMessage> {
  const m = { ...raw }
  if (!m.enc) {
    if (m.replyToEnc) m.replyToBody = 'Verschlüsselte Nachricht'
    return m
  }
  const o = await find(convId, m.senderId, m.id, m.enc)
  if (!o.ok) return { ...m, preview: o.reason, truncated: false, media: [], poll: null, replyToId: null, replyToBody: null, encState: 'failed', encGap: o.gap }
  const p = o.payload
  // Der Server darf weder den Bezug noch den Text eines Zitats austauschen.
  if ((p.r ?? null) !== (m.replyToId ?? null)) {
    m.replyToId = null
    m.replyToBody = null
  } else if (m.replyToEnc) {
    const mk = parseMarker(m.replyToEnc)
    const quoted = mk && p.r !== null ? (await store.byServerId(me, p.r)).find((x) => x.conv === convId) : undefined
    const q = quoted && (JSON.parse(quoted.raw) as Payload)
    if (q && q.id === p.q) m.replyToBody = q.text || 'Bild'
    else m.replyToBody = 'Nachricht nicht auf diesem Gerät'
  }
  m.preview = p.text
  m.truncated = false
  m.encState = 'ok'
  // Nur Bilder, deren Schlüssel in der Nachricht steht: alles andere hätte der
  // Server im Klartext angehängt.
  m.media = (m.media ?? []).flatMap((item, i) => {
    const ref = p.m?.[i]
    if (!ref || !registerMediaKey(item.url, { key: ref.k, type: ref.t })) return []
    return [{ ...item, width: ref.w, height: ref.h }]
  })
  if (p.t !== 'poll') m.poll = null
  m.mediaWidth = m.media[0]?.width
  m.mediaHeight = m.media[0]?.height
  if (m.poll) m.poll = labelPoll(m.id, m.poll)
  return m
}

// labelPoll setzt die Optionstexte ein; der Server kennt nur „1", „2", ….
export function labelPoll<T extends { options: { label: string }[] }>(msgId: number, poll: T): T {
  const labels = payloads.get(msgId)?.o
  if (!labels) return poll
  return { ...poll, options: poll.options.map((o, i) => ({ ...o, label: labels[i] ?? 'Unbekannte Option' })) }
}

interface ListedConv {
  id: number
  type?: string
  members?: { id: number; name?: string }[]
  lastMessage: { body: string; enc?: string } | null
}
export async function decryptConversations<T>(list: T[]): Promise<T[]> {
  const items = list as unknown as ListedConv[]
  for (const cv of items) {
    const partner = cv.type === 'direct' ? cv.members?.find((m) => m.id !== me)?.id : undefined
    if (me !== 0 && partner !== undefined) directs.set(cv.id, partner)
    if (cv.members) shown.set(cv.id, new Set(cv.members.map((m) => m.id)))
    for (const m of cv.members ?? []) if (m.name) names.set(m.id, m.name)
  }
  if (state.status !== 'ready') return list
  const body = async (cv: ListedConv) => {
    const mk = parseMarker(cv.lastMessage!.enc!)
    // Wer sie schrieb, steht nicht in der Liste; die Kennung ist eindeutig genug
    // für eine Vorschau, der Prüfwert bindet sie an den Inhalt.
    for (const m of mk ? (cv.members ?? []) : []) {
      const rec = await store.message(me, store.messageKey(cv.id, m.id, mk!.c))
      if (rec?.f === mk!.f) return (JSON.parse(rec.raw) as Payload).text || 'Bild'
    }
    return null
  }
  const read = () => Promise.all(items.map((cv) => (cv.lastMessage?.enc ? body(cv) : Promise.resolve(''))))
  let texts = await read()
  if (texts.includes(null)) {
    await sync().catch(() => {})
    texts = await read()
  }
  return list.map((item, i) => {
    const last = items[i].lastMessage
    return last?.enc ? { ...item, lastMessage: { ...last, body: texts[i] ?? 'Verschlüsselte Nachricht' } } : item
  })
}

// ── Suche auf dem Gerät ─────────────────────────────────────────────────────

export interface LocalHit {
  kind: 'message'
  id: number
  conversationId: number
  conversationName: string
  senderName: string
  snippet: string
  sentAt: string
}
const MAX_HITS = 100

export async function searchLocal(q: string, nameOf: (convId: number) => string): Promise<LocalHit[]> {
  if (state.status !== 'ready') return []
  const needle = q.toLowerCase()
  const hits: LocalHit[] = []
  for (const m of (await store.messages(me)).sort((a, b) => b.id - a.id)) {
    // Nur Chats, die die Person noch sieht.
    if (m.id === 0 || !shown.has(m.conv)) continue
    const { text } = JSON.parse(m.raw) as Payload
    const at = text.toLowerCase().indexOf(needle)
    if (at < 0) continue
    const from = Math.max(0, at - 60)
    hits.push({
      kind: 'message',
      id: m.id,
      conversationId: m.conv,
      conversationName: nameOf(m.conv),
      senderName: names.get(m.sender) ?? '',
      snippet: (from > 0 ? '…' : '') + text.slice(from, from + 140) + (from + 140 < text.length ? '…' : ''),
      sentAt: m.at,
    })
    if (hits.length >= MAX_HITS) break
  }
  return hits
}

// ── Sicherheitsnummern ──────────────────────────────────────────────────────

export interface MemberSecurity {
  userId: number
  name: string
  hasKey: boolean
  verified: boolean
  changed: boolean
  safetyNumber: string
  identities: string[]
}

export async function memberSecurity(convId: number): Promise<MemberSecurity[]> {
  const user = me
  const cv = await conv(convId, true)
  // Angesehen: Hinweise auf neue Mitglieder und Geräte haben ihren Zweck erfüllt.
  const rec = await store.kv<ConvRecord>(user, `conv:${convId}`)
  if (rec?.added?.length) await store.commit(user, { kv: { [`conv:${convId}`]: { ...rec, added: [] } } })
  newMembers.delete(convId)
  const own = cv.members.find((m) => m.userId === user)?.devices.map((d) => d.identity) ?? []
  const mine = await exclusive(async (b) => c.toB64(b.dev.identityKey()))
  if (!own.includes(mine)) throw new NotReadyError('Der Server kennt dieses Gerät nicht. Bitte lade die Seite neu.')
  const out: MemberSecurity[] = []
  for (const m of cv.members) {
    if (m.userId === user) continue
    const peer = await store.kv<PeerRecord>(user, `peer:${m.userId}`)
    const identities = m.devices.map((d) => d.identity)
    const verified = identities.length > 0 && identities.every((k) => peer?.verified.includes(k))
    out.push({
      userId: m.userId,
      name: m.name,
      hasKey: identities.length > 0,
      verified,
      changed: !verified && (peer?.verified.length ?? 0) > 0,
      identities,
      safetyNumber: identities.length ? c.safetyNumber({ userId: user, identities: own }, { userId: m.userId, identities }) : '',
    })
  }
  if (notices.has(convId)) await dismissNotice(convId)
  return out.sort((a, b) => a.name.localeCompare(b.name, 'de'))
}

// Bestätigt genau die Schlüssel, deren Nummer angezeigt wurde. Neu laden und dann
// bestätigen gäbe dem Server Gelegenheit, sie dazwischen auszutauschen.
export async function setVerified(m: MemberSecurity, verified: boolean): Promise<void> {
  const rec = (await store.kv<PeerRecord>(me, `peer:${m.userId}`)) ?? { keys: {}, verified: [] }
  await store.commit(me, { kv: { [`peer:${m.userId}`]: { ...rec, verified: verified ? m.identities : [] } } })
}

// Inhalt des QR-Codes: beide Nutzer-IDs und die Sicherheitsnummer. Beide Geräte
// zeigen denselben Code. Er enthält nichts Geheimes.
const QR_PREFIX = 'TEAMWERK-CHAT:2:'
export function qrText(m: MemberSecurity): string {
  const [a, b] = me < m.userId ? [me, m.userId] : [m.userId, me]
  return `${QR_PREFIX}${a}:${b}:${m.safetyNumber.replace(/ /g, '')}`
}

// foreign = kein Code aus dem Chat, other = Code eines anderen Paars,
// mismatch = richtige Personen, aber andere Schlüssel.
export type ScanResult = 'match' | 'mismatch' | 'other' | 'foreign'
export function compareScan(m: MemberSecurity, scanned: string): ScanResult {
  if (!m.hasKey || !scanned.startsWith(QR_PREFIX)) return 'foreign'
  const own = qrText(m)
  if (scanned === own) return 'match'
  const pair = own.slice(0, own.lastIndexOf(':') + 1)
  return scanned.startsWith(pair) ? 'mismatch' : 'other'
}

export async function encryptImage(blob: Blob): Promise<{ data: Blob; ref: MediaRef }> {
  const { blob: sealed, key } = await c.encryptFile(new Uint8Array(await blob.arrayBuffer()))
  const ref: MediaRef = { k: key, t: blob.type }
  try {
    const bmp = await createImageBitmap(blob)
    ref.w = bmp.width
    ref.h = bmp.height
    bmp.close()
  } catch {
    // Ohne Maße misst AuthImage selbst.
  }
  return { data: new Blob([sealed as unknown as BlobPart], { type: 'application/octet-stream' }), ref }
}

// ── Verlauf auf ein anderes eigenes Gerät ───────────────────────────────────

// Ein Gerät zeigt den QR-Code, das andere scannt ihn. Danach gleichen beide ihren
// Verlauf ab; es ist egal, welches das neue ist. Ohne den Code bekommt niemand
// den Verlauf: weder der Server noch, wer nur das Passwort kennt.
const LINK_PREFIX = 'TEAMWERK-LINK:1:'
const MAX_TRANSFER = 11 << 20 // Zeichen; das Verschlüsselte bleibt unter dem Limit des Servers
let transferHere: (() => void) | null = null

export interface Transfer {
  code: string
  done: Promise<number>
  cancel: () => void
}
type Moved = Pick<Stored, 'k' | 'conv' | 'sender' | 'id' | 'f' | 'raw' | 'at'>

async function exportHistory(): Promise<Moved[]> {
  const out: Moved[] = []
  let size = 0
  for (const m of (await store.messages(me)).sort((a, b) => b.id - a.id)) {
    if (m.id === 0) continue
    size += m.raw.length * 2 + 200
    if (size > MAX_TRANSFER) break
    out.push({ k: m.k, conv: m.conv, sender: m.sender, id: m.id, f: m.f, raw: m.raw, at: m.at })
  }
  return out
}
async function importHistory(list: Moved[]): Promise<number> {
  const user = me
  const messages: Stored[] = []
  for (const { k, conv: convId, sender, id, f, raw, at } of list) {
    const p = JSON.parse(raw) as Sealed
    if (c.frank(raw) !== f || p.conv !== convId || p.u !== sender || k !== store.messageKey(convId, sender, p.id)) continue
    if (await store.message(user, k)) continue
    messages.push({ u: user, k, conv: convId, sender, id, f, raw, at })
  }
  await store.commit(user, { messages })
  return messages.length
}
const transferUrl = (id: string) => `/chat/e2ee/transfers/${id}`
async function putHistory(keys: { id: string; key: Uint8Array }): Promise<void> {
  const data = await c.sealJson(await exportHistory(), keys.key, `transfer|${me}`)
  await api.put(transferUrl(keys.id), new Blob([data as unknown as BlobPart]), {
    params: { device: state.deviceId }, headers: { 'Content-Type': 'application/octet-stream' },
  })
}
async function takeHistory(keys: { id: string; key: Uint8Array }): Promise<number | null> {
  try {
    const { data } = await api.get<ArrayBuffer>(transferUrl(keys.id), { params: { device: state.deviceId }, responseType: 'arraybuffer' })
    return await importHistory((await c.openJson(new Uint8Array(data), keys.key, `transfer|${me}`)) as Moved[])
  } catch (e) {
    if (responseOf(e)?.status === 404) return null
    throw e
  }
}
// Wartet auf den Verlauf des anderen Geräts: auf das Ereignis und, falls es
// verloren geht, alle paar Sekunden.
function awaitHistory(keys: { id: string; key: Uint8Array }): { done: Promise<number>; cancel: () => void } {
  let stopWaiting = () => {}
  const done = new Promise<number>((resolve, reject) => {
    let busy = false
    const finish = (fn: () => void) => { stopWaiting(); fn() }
    const look = () => {
      if (busy) return
      busy = true
      takeHistory(keys)
        .then((n) => { if (n !== null) finish(() => resolve(n)) }, (e) => finish(() => reject(e)))
        .finally(() => { busy = false })
    }
    const timer = setInterval(look, 4000)
    const limit = setTimeout(() => finish(() => reject(new NotReadyError('Das andere Gerät hat sich nicht gemeldet. Bitte noch einmal versuchen.'))), 9 * 60_000)
    transferHere = look
    stopWaiting = () => { clearInterval(timer); clearTimeout(limit); transferHere = null }
    look()
  })
  return { done, cancel: () => stopWaiting() }
}

export function offerHistory(): Transfer {
  const secret = c.randomBytes(32)
  const keys = c.transferKeys(secret)
  const wait = awaitHistory(keys)
  return {
    code: `${LINK_PREFIX}${me}:${c.toB64(secret)}`,
    // Erst nach dem Scan geht der eigene Verlauf hinaus.
    done: wait.done.then(async (n) => { await putHistory(keys); return n }),
    cancel: wait.cancel,
  }
}
export async function joinHistory(code: string): Promise<number> {
  const [user, secret] = code.startsWith(LINK_PREFIX) ? code.slice(LINK_PREFIX.length).split(':') : []
  if (!secret) throw new NotReadyError('Das ist kein Code zum Übertragen von Nachrichten.')
  if (Number(user) !== me) throw new NotReadyError('Dieser Code gehört zu einem anderen Konto.')
  const keys = c.transferKeys(c.fromB64(secret))
  await putHistory(keys)
  return awaitHistory(keys).done
}

// ── Meldungen ───────────────────────────────────────────────────────────────

export interface ReportSource {
  id: number
  senderId: number
  senderName: string
  sentAt: string
  preview: string
}
interface ReportItem {
  id: number
  senderId: number
  name: string
  at: string
  text: string
  raw: string | null
}
interface ReportKey {
  key?: string
  msg?: number
  from: number
}

export async function reportRecipients(messageId: number): Promise<Peer[]> {
  return (await api.get<Peer[]>(`/chat/messages/${messageId}/report-recipients`)).data
}

// reportMessage verschlüsselt die Nachricht (letztes Element) samt Kontext für
// alle Geräte der zuständigen Personen.
export async function reportMessage(convId: number, sources: ReportSource[], text: string, recipients: Peer[]): Promise<void> {
  const user = me
  const target = sources[sources.length - 1]
  const items: ReportItem[] = []
  for (const s of sources) {
    const rec = (await store.byServerId(user, s.id)).find((m) => m.conv === convId && m.sender === s.senderId)
    items.push({ id: s.id, senderId: s.senderId, name: s.senderName, at: s.sentAt, text: s.preview, raw: rec?.raw ?? null })
  }
  const key = c.randomBytes(32)
  const sealed = c.toB64(await c.sealJson({ note: text, items }, key, `report|${target.id}`))
  if (recipients.some((r) => r.userId === target.senderId || r.userId === user)) throw new NotReadyError('Die Meldung hätte die falschen Empfänger.')
  const kv: Record<string, unknown> = {}
  for (const r of recipients) await observePeer(user, r, kv)
  const targets = recipients.flatMap((r) => r.devices.map((d) => ({ ...d, userId: r.userId })))
  const env = await exclusive(async (b) => {
    await openSessions(b, targets)
    const out = sealFor(b, targets, JSON.stringify({ t: 'rk', u: user, msg: target.id, key: c.toB64(key) }))
    await b.save({ kv })
    return out
  })
  await api.post(`/chat/messages/${target.id}/report`, { device: state.deviceId, sealed, env })
}

export interface RawReport {
  id: number
  messageId: number
  reporterId: number
  reporterName: string
  reportedUserId: number
  reportedName: string
  sealed: string
  franks: { messageId: number; userId: number; frank: string }[]
  createdAt: string
  closedAt: string | null
}
export interface OpenedReport {
  note: string
  // proven: Der Prüfwert vom Senden passt genau zu diesem Text. Sonst ist der Text
  // nur die Angabe der meldenden Person.
  items: { id: number; name: string; at: string; text: string; proven: boolean; images: number }[]
}

export async function openReport(r: RawReport): Promise<OpenedReport> {
  const k = await store.kv<ReportKey>(me, `report:${r.id}`)
  if (!k?.key || k.from !== r.reporterId || k.msg !== r.messageId) throw new NotReadyError(NOT_HERE)
  const body = (await c.openJson(c.fromB64(r.sealed), c.fromB64(k.key), `report|${r.messageId}`)) as { note: string; items: ReportItem[] }
  return {
    note: body.note,
    items: body.items.map((it) => {
      const known = it.raw !== null && r.franks.find((f) => f.messageId === it.id && f.frank === c.frank(it.raw!))
      if (!known) return { id: it.id, name: it.name, at: it.at, text: it.text, proven: false, images: 0 }
      const p = JSON.parse(it.raw!) as Payload
      // Den Namen gibt die meldende Person an; bei Nachweis zählt der echte.
      const name = known.userId === r.reportedUserId ? r.reportedName : known.userId === r.reporterId ? r.reporterName : it.name
      return { id: it.id, name, at: it.at, text: p.text, proven: true, images: p.m?.length ?? 0 }
    }),
  }
}
