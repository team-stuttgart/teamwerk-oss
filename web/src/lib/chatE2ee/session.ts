// Zustand der Chat-Verschlüsselung im laufenden Tab: eigener Konto-Schlüssel,
// Chat-Schlüssel je Generation und die Umwandlung zwischen Server-Antworten
// (Umschläge) und den Klartext-Objekten, mit denen die Oberfläche arbeitet.
import { api } from '../api'
import * as c from './crypto'
import * as store from './store'
import { loadInstance } from '../instance'
import { anySeenOn, rememberMode, seenMode } from './seen'
import { clearMediaKeys, registerMediaKey } from './media'

export type E2eeStatus =
  | 'off' // Instanz verschlüsselt nicht
  | 'loading'
  | 'setup' // noch kein Konto-Schlüssel
  | 'locked' // Schlüssel existiert, aber nicht auf diesem Gerät
  | 'ready'
  | 'unavailable' // Impersonation oder Abruf fehlgeschlagen

export interface E2eeState {
  status: E2eeStatus
  mode: '' | 'prepare' | 'on'
  // Die Instanz hat früher verschlüsselt und meldet jetzt „aus".
  downgraded: boolean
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
  q?: string // id der zitierten Nachricht: bindet r an ihren Inhalt
  m?: MediaRef[]
  o?: string[]
}

export interface ChatMember {
  userId: number
  name: string
  key: c.PublicIdentity | null
}
interface KeysResponse {
  epoch: number
  stale: boolean
  members: ChatMember[]
  wraps: { epoch: number; keyId: number; wrapped: string; signerKeyId: number; sig: string }[]
  signers: c.PublicIdentity[]
}
interface Conv {
  epoch: number
  stale: boolean
  members: ChatMember[]
  signers: Map<number, c.PublicIdentity>
  keys: Map<number, Uint8Array>
  // Generationen, deren Schlüssel nachweislich von einem Mitglied stammt. Nur
  // damit wird verschlüsselt und nur sie werden weitergegeben.
  trusted: Set<number>
}

export const UNREADABLE = 'Nicht lesbar: Auf diesem Gerät fehlt der Schlüssel für diese Nachricht.'
export const TAMPERED = 'Nicht lesbar: Die Echtheitsprüfung dieser Nachricht ist fehlgeschlagen.'

// Eine geprüfte Person hat einen neuen Schlüssel: erst bestätigen, dann senden.
export class VerifiedKeyChangedError extends Error {
  names: string[]
  constructor(names: string[]) {
    super(`Neuer Schlüssel bei ${names.join(', ')}. Bitte erst die Sicherheitsnummer prüfen.`)
    this.names = names
  }
}
export class NotReadyError extends Error {}

// Meldung eigener Fehler; null bei allem anderen (→ errorMessage).
export function encryptionMessage(e: unknown): string | null {
  return (e instanceof NotReadyError || e instanceof VerifiedKeyChangedError) && e.message ? e.message : null
}

let me = 0
let state: E2eeState = { status: 'off', mode: '', downgraded: false }
let identity: c.Identity | null = null
let ownKeyId = 0
let backup = ''
let plaintextAllowed = false
const convs = new Map<number, Promise<Conv>>()
const payloads = new Map<number, Payload>()
const seenIds = new Map<string, number>() // Chat:Absender:Payload-ID → Nachricht
const changedKeys = new Map<number, Set<string>>()
const newMembers = new Map<number, Set<string>>()
const directs = new Map<number, number>() // Einzelchat → Gegenüber, wie in der Chatliste angezeigt
const shown = new Map<number, Set<number>>() // Mitglieder, wie in der Chatliste angezeigt
const listeners = new Set<() => void>()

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
  identity = null
  ownKeyId = 0
  backup = ''
  plaintextAllowed = false
  convs.clear()
  payloads.clear()
  seenIds.clear()
  changedKeys.clear()
  newMembers.clear()
  clearMediaKeys()
}

export function stop() {
  me = 0
  clear()
  directs.clear()
  shown.clear()
  setState({ status: 'off', mode: '', downgraded: false })
}

export async function start(userId: number): Promise<void> {
  if (me === userId && state.status !== 'unavailable') return
  clear()
  me = userId
  setState({ status: 'loading' })
  try {
    const { data } = await api.get('/chat/e2ee/me')
    const mode = (data?.mode ?? '') as E2eeState['mode']
    if (mode === 'on') rememberMode(userId, 'on')
    const downgraded = mode !== 'on' && seenMode(userId) === 'on'
    if (me !== userId) return
    if (data?.impersonated) return setState({ status: 'unavailable', mode, downgraded: false })
    const remote = data?.identity as c.PublicIdentity | null
    if (!remote) return setState({ status: mode ? 'setup' : 'off', mode, downgraded })
    backup = data.backup ?? ''
    ownKeyId = remote.keyId
    const secret = await store.loadSecret(userId)
    const id = secret && c.identityFromSecret(secret)
    if (me !== userId) return
    if (id && c.toB64(id.signPub) === remote.signPub && c.toB64(id.kemPub) === remote.kemPub) {
      identity = id
      setState({ status: 'ready', mode, downgraded })
      void sharePending()
    } else {
      setState({ status: 'locked', mode, downgraded })
    }
  } catch {
    if (me === userId) setState({ status: 'unavailable' })
  }
}

// Neuer Konto-Schlüssel. Erst wird der Code gezeigt und bestätigt, dann
// gespeichert: sonst gäbe es Schlüssel, deren Code niemand notiert hat.
export function prepareIdentity(): { code: string; commit: (replace: boolean) => Promise<void> } {
  const id = c.newIdentity()
  const code = c.newRecoveryCode()
  const userId = me
  return {
    code,
    commit: async (replace) => {
      const nextBackup = await c.makeBackup(id, code, userId)
      const { data } = await api.post('/chat/e2ee/identity', {
        kemPub: c.toB64(id.kemPub),
        signPub: c.toB64(id.signPub),
        selfSig: c.selfSignature(id, userId),
        backup: nextBackup,
        replace,
      })
      await store.saveSecret(userId, id.secret)
      clear()
      identity = id
      backup = nextBackup
      ownKeyId = data.keyId
      setState({ status: 'ready' })
    },
  }
}

// Neuer Wiederherstellungscode für denselben Schlüssel: Verlauf und
// Sicherheitsnummern bleiben, der alte Code gilt nicht mehr.
export function prepareNewCode(): { code: string; commit: () => Promise<void> } {
  const code = c.newRecoveryCode()
  const id = identity
  const userId = me
  const keyId = ownKeyId
  return {
    code,
    commit: async () => {
      if (!id) throw new NotReadyError('Bitte zuerst die Verschlüsselung auf diesem Gerät einrichten.')
      const next = await c.makeBackup(id, code, userId)
      await api.put('/chat/e2ee/backup', { backup: next, sig: c.signBackup(id, userId, keyId, next) })
      if (me === userId) backup = next
    },
  }
}

export async function unlock(code: string): Promise<void> {
  // Der Code kann inzwischen auf einem anderen Gerät erneuert worden sein.
  const { data } = await api.get('/chat/e2ee/me')
  if (data?.identity?.keyId === ownKeyId && data.backup) backup = data.backup
  const id = await c.openBackup(backup, code, me)
  await store.saveSecret(me, id.secret)
  identity = id
  convs.clear()
  setState({ status: 'ready' })
  void sharePending()
}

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
    if (expected && !plaintextAllowed && (getState().status !== 'ready')) {
      throw new NotReadyError('Die Verschlüsselung ist noch nicht bereit. Bitte gleich noch einmal versuchen.')
    }
  }
  if (state.downgraded && !plaintextAllowed) {
    throw new NotReadyError('Der Server meldet, dass die Verschlüsselung aus ist. Bitte erst oben bestätigen.')
  }
  if (state.mode !== 'on') return false
  if (state.status !== 'ready') throw new NotReadyError('Bitte zuerst die Verschlüsselung auf diesem Gerät einrichten.')
  return true
}

// ── Chat-Schlüssel ──────────────────────────────────────────────────────────

async function fetchConv(convId: number): Promise<Conv> {
  const { data } = await api.get<KeysResponse>(`/chat/conversations/${convId}/keys`)
  for (const name of (await store.loadConv(me, convId))?.added ?? []) note(newMembers, convId, name)
  const signers = new Map<number, c.PublicIdentity>()
  for (const s of data.signers) if (c.verifyIdentity(s)) signers.set(s.keyId, s)
  const keys = new Map<number, Uint8Array>()
  const trusted = new Set<number>()
  const cv: Conv = { epoch: data.epoch, stale: data.stale, members: data.members, signers, keys, trusted }
  if (identity) {
    for (const w of data.wraps) {
      const signer = signers.get(w.signerKeyId)
      if (!signer || w.keyId !== ownKeyId) continue
      try {
        const target = { convId, epoch: w.epoch, userId: me, keyId: w.keyId, signerKeyId: w.signerKeyId }
        keys.set(w.epoch, await c.unwrapChatKey(w.wrapped, w.sig, target, identity, signer))
        if (await trusts(convId, cv, signer)) trusted.add(w.epoch)
      } catch {
        // Ungültiger Umschlag: die Generation bleibt unlesbar.
      }
    }
  }
  return cv
}

function conv(convId: number, reload = false): Promise<Conv> {
  let p = convs.get(convId)
  if (!p || reload) {
    p = fetchConv(convId)
    convs.set(convId, p)
    p.catch(() => {
      if (convs.get(convId) === p) convs.delete(convId)
    })
  }
  return p
}
export function invalidate(convId: number) {
  convs.delete(convId)
}

const isOwn = (p: c.PublicIdentity) =>
  identity !== null && p.signPub === c.toB64(identity.signPub) && p.kemPub === c.toB64(identity.kemPub)

function note(map: Map<number, Set<string>>, convId: number, name: string) {
  map.set(convId, (map.get(convId) ?? new Set()).add(name))
}

// acceptKey vergleicht den aktuellen Schlüssel einer Person mit dem gemerkten.
// Beim ersten Kontakt wird er gemerkt, ein Wechsel erscheint als Hinweis. false =
// die Person war geprüft und hat einen neuen Schlüssel: erst bestätigen.
async function acceptKey(convId: number, name: string, key: c.PublicIdentity): Promise<boolean> {
  const fp = c.fingerprint(key)
  const pin = await store.loadPin(me, key.userId)
  if (pin?.fingerprint === fp) {
    if (pin.changed) note(changedKeys, convId, name)
    return true
  }
  if (pin?.verified) return false
  if (pin) note(changedKeys, convId, name)
  await store.savePin(me, key.userId, {
    fingerprint: fp,
    verified: false,
    known: [...(pin?.known ?? []), fp],
    changed: pin !== undefined,
  })
  return true
}

// trusts: gehört dieser Schlüssel wirklich der Person, für die der Server ihn
// ausgibt? Jeder kann einen in sich gültigen Schlüssel auf eine fremde Nutzer-ID
// ausstellen; erst der Vergleich mit den gemerkten Schlüsseln schützt davor.
const trustCache = new WeakMap<Conv, Map<number, boolean>>()
async function trusts(convId: number, cv: Conv, p: c.PublicIdentity): Promise<boolean> {
  if (p.userId === me) return isOwn(p)
  const cache = trustCache.get(cv) ?? new Map<number, boolean>()
  trustCache.set(cv, cache)
  const hit = cache.get(p.keyId)
  if (hit !== undefined) return hit
  const cur = cv.members.find((m) => m.userId === p.userId)
  if (cur?.key && cur.key.userId === cur.userId && c.verifyIdentity(cur.key)) await acceptKey(convId, cur.name, cur.key)
  else if (!(await store.loadPin(me, p.userId))) await acceptKey(convId, cur?.name ?? '', p)
  const ok = (await store.loadPin(me, p.userId))?.known.includes(c.fingerprint(p)) ?? false
  cache.set(p.keyId, ok)
  return ok
}

// checkMembers prüft vor dem Verschlüsseln, für wen der Schlüssel gilt.
const membersChecked = new WeakSet<ChatMember[]>() // je geladenem Stand nur einmal
async function checkMembers(convId: number, members: ChatMember[]): Promise<void> {
  if (membersChecked.has(members)) return
  const rec = (await store.loadConv(me, convId)) ?? { maxEpoch: 0, members: [] }
  const partner = rec.direct ?? directs.get(convId)
  // Ein Einzelchat hat genau zwei Beteiligte, und das Gegenüber wechselt nie.
  if (partner !== undefined && members.some((m) => m.userId !== me && m.userId !== partner)) {
    throw new NotReadyError('Der Server meldet weitere Personen in diesem Einzelchat. Die Nachricht wurde nicht gesendet.')
  }
  const blocked: string[] = []
  for (const m of members) {
    if (m.userId === me) continue
    // Wer den Schlüssel bekommt, aber neu ist oder in der angezeigten
    // Mitgliederliste fehlt, wird genannt: niemand liest unbemerkt mit.
    const list = shown.get(convId)
    if ((rec.members.length > 0 && !rec.members.includes(m.userId)) || (list && !list.has(m.userId))) note(newMembers, convId, m.name)
    if (!m.key) continue
    if (m.key.userId !== m.userId || !c.verifyIdentity(m.key)) throw new NotReadyError(`Ungültiger Schlüssel bei ${m.name}`)
    if (!(await acceptKey(convId, m.name, m.key))) blocked.push(m.name)
  }
  if (blocked.length > 0) throw new VerifiedKeyChangedError(blocked)
  await store.saveConv(me, convId, { ...rec, members: members.map((m) => m.userId), added: newMemberNames(convId), direct: partner })
  membersChecked.add(members)
}
export const changedNames = (convId: number) => [...(changedKeys.get(convId) ?? [])]
export const newMemberNames = (convId: number) => [...(newMembers.get(convId) ?? [])]

async function rememberEpoch(convId: number, cv: Conv): Promise<void> {
  const rec = await store.loadConv(me, convId)
  if (rec?.maxEpoch === cv.epoch) return
  await store.saveConv(me, convId, { ...(rec ?? { members: [] }), maxEpoch: cv.epoch, epochMembers: cv.members.map((m) => m.userId) })
}

// createEpoch verteilt einen frischen Chat-Schlüssel. Weiter benutzt wird der
// selbst erzeugte, nicht der, den der Server danach zurückgibt.
async function createEpoch(convId: number, cv: Conv): Promise<void> {
  if (!identity) throw new NotReadyError()
  const own = cv.members.find((m) => m.userId === me)?.key
  // Nie an einen fremden „eigenen" Schlüssel verpacken, den der Server unterschiebt.
  if (!own || own.keyId !== ownKeyId || own.kemPub !== c.toB64(identity.kemPub)) throw new Error('own key mismatch')
  const chatKey = c.randomBytes(32)
  const epoch = cv.epoch + 1
  const members = []
  for (const m of cv.members) {
    if (!m.key) {
      members.push({ userId: m.userId, keyId: null })
      continue
    }
    const target = { convId, epoch, userId: m.userId, keyId: m.key.keyId, signerKeyId: ownKeyId }
    members.push({ userId: m.userId, keyId: m.key.keyId, ...(await c.wrapChatKey(chatKey, m.key.kemPub, target, identity)) })
  }
  await api.post(`/chat/conversations/${convId}/epochs`, { epoch, members })
  cv.epoch = epoch
  cv.stale = false
  cv.keys.set(epoch, chatKey)
  cv.trusted.add(epoch)
}

function isStale(e: unknown): boolean {
  const r = (e as { response?: { status?: number; data?: { error?: string } } }).response
  return r?.status === 409 && r.data?.error === 'epoch_stale'
}

// sendEncrypted verschlüsselt und übergibt an `post`. Hat sich die Mitgliedschaft
// geändert (409), wird vorher ein neuer Chat-Schlüssel verteilt.
export async function sendEncrypted<T>(convId: number, payload: Payload, post: (enc: string) => Promise<T>): Promise<T> {
  for (let attempt = 0; ; attempt++) {
    try {
      const cv = await conv(convId, attempt > 0)
      await checkMembers(convId, cv.members)
      // Dem aktuellen Schlüssel nur folgen, wenn er von einem Mitglied stammt und
      // nicht hinter den Stand zurückfällt, den dieses Gerät schon kennt (den
      // alten könnten Ausgetretene haben). Sonst einen neuen verteilen.
      const rec = await store.loadConv(me, convId)
      const known = Math.max(rec?.maxEpoch ?? 0, ...cv.trusted)
      // Jemand ist gegangen, der Server verlangt aber keinen neuen Schlüssel.
      const left = rec?.maxEpoch === cv.epoch && rec.epochMembers?.some((id) => !cv.members.some((m) => m.userId === id))
      if (cv.stale || left || !cv.trusted.has(cv.epoch) || cv.epoch < known) await createEpoch(convId, cv)
      const key = cv.keys.get(cv.epoch)
      if (!identity || !key) throw new NotReadyError('Der Schlüssel dieses Chats fehlt auf diesem Gerät.')
      await rememberEpoch(convId, cv)
      return await post(await c.encryptMessage(payload, key, convId, cv.epoch, ownKeyId, identity))
    } catch (e) {
      if (!isStale(e) || attempt >= 3) throw e
    }
  }
}

export function newPayload(p: Omit<Payload, 'id'>): Payload {
  const q = p.r === null ? undefined : payloads.get(p.r)?.id
  return { id: c.toB64(c.randomBytes(16)), ...p, ...(q ? { q } : {}) }
}
export const payloadOf = (msgId: number) => payloads.get(msgId)

// sharePending reicht Mitgliedern, die erst jetzt einen Schlüssel haben, die
// Chat-Schlüssel nach. Läuft beim Start und bei `chat:keys-changed`.
let sharing: Promise<void> | null = null
export function sharePending(): Promise<void> {
  sharing ??= doShare().finally(() => {
    sharing = null
  })
  return sharing
}
async function doShare(): Promise<void> {
  if (!identity) return
  try {
    const { data } = await api.get<{ conversationId: number; epoch: number; key: c.PublicIdentity }[]>('/chat/e2ee/pending')
    for (const p of data ?? []) {
      if (!identity || !c.verifyIdentity(p.key)) continue
      const same = (m?: ChatMember) => m?.key?.kemPub === p.key.kemPub && m.key.signPub === p.key.signPub
      const find = (x: Conv) => x.members.find((m) => m.userId === p.key.userId)
      let cv = await conv(p.conversationId)
      // Der Schlüssel ist meist gerade erst entstanden: Stand einmal auffrischen.
      if (!same(find(cv))) cv = await conv(p.conversationId, true)
      const chatKey = cv.trusted.has(p.epoch) ? cv.keys.get(p.epoch) : undefined
      // Nur an Personen, die der Chat als Mitglied mit genau diesem Schlüssel
      // zeigt: sonst könnte der Server sich den Chat-Schlüssel schicken lassen.
      if (!chatKey || !same(find(cv))) continue
      // Alte Generationen nie an einen Schlüssel, der einen anderen abgelöst hat.
      const pin = await store.loadPin(me, p.key.userId)
      if (pin && (pin.known.length > 1 || pin.fingerprint !== c.fingerprint(p.key))) continue
      try {
        await checkMembers(p.conversationId, cv.members)
        const target = { convId: p.conversationId, epoch: p.epoch, userId: p.key.userId, keyId: p.key.keyId, signerKeyId: ownKeyId }
        const wrap = await c.wrapChatKey(chatKey, p.key.kemPub, target, identity)
        await api.post(`/chat/conversations/${p.conversationId}/epochs/${p.epoch}/shares`, {
          userId: p.key.userId,
          keyId: p.key.keyId,
          ...wrap,
        })
      } catch {
        // Ein anderes Mitglied war schneller, oder die Person ist gesperrt.
      }
    }
  } catch {
    // Beim nächsten Anlass erneut.
  }
}

// ── Lesen ───────────────────────────────────────────────────────────────────

// confirmed: Chat-Schlüssel und Absender stammen von bekannten Schlüsseln.
type Opened = { ok: true; payload: Payload; senderId: number; confirmed: boolean } | { ok: false; reason: string }

async function openEnvelope(convId: number, raw: string): Promise<Opened> {
  if (state.status !== 'ready') return { ok: false, reason: 'Verschlüsselte Nachricht' }
  try {
    const env = c.parseEnvelope(raw)
    let cv = await conv(convId)
    if (!cv.keys.has(env.e) && env.e > cv.epoch) cv = await conv(convId, true)
    const key = cv.keys.get(env.e)
    if (!key) return { ok: false, reason: UNREADABLE }
    if (!cv.signers.has(env.k)) cv = await conv(convId, true)
    const sender = cv.signers.get(env.k)
    if (!sender) return { ok: false, reason: TAMPERED }
    const payload = (await c.decryptMessage(env, key, convId, sender)) as Payload
    const confirmed = cv.trusted.has(env.e) && (await trusts(convId, cv, sender))
    return { ok: true, payload, senderId: sender.userId, confirmed }
  } catch {
    return { ok: false, reason: TAMPERED }
  }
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
  unconfirmed?: boolean
  plain?: boolean
  isSystem?: boolean
  deletedAt?: string | null
  replyToSenderName?: string | null
}

export async function decryptMessages<T>(convId: number, msgs: T[]): Promise<T[]> {
  const list = msgs as unknown as RawMessage[]
  if (state.status === 'off') return msgs
  const out: RawMessage[] = []
  for (const raw of list) out.push(await decryptOne(convId, raw))
  // Klartext nach der ersten verschlüsselten Nachricht kennzeichnen: der Server
  // könnte ihn unter fremdem Namen eingefügt haben.
  const rec = await store.loadConv(me, convId)
  const first = Math.min(rec?.firstEnc ?? Infinity, ...out.filter((m) => m.encState === 'ok').map((m) => m.id))
  if (first < (rec?.firstEnc ?? Infinity)) await store.saveConv(me, convId, { ...(rec ?? { maxEpoch: 0, members: [] }), firstEnc: first })
  for (const m of out) m.plain = m.id > first && !m.enc && !m.isSystem && !m.deletedAt
  return out as unknown as T[]
}

async function decryptOne(convId: number, raw: RawMessage): Promise<RawMessage> {
  const m = { ...raw }
  // Ein gelöschtes Original meldet der Server mit diesem festen Text.
  let quoted: string | undefined = m.replyToBody === '[Nachricht gelöscht]' ? '' : undefined
  if (m.replyToEnc) {
    const q = await openEnvelope(convId, m.replyToEnc)
    m.replyToBody = q.ok ? q.payload.text || 'Bild' : q.reason
    // Unlesbares Zitat (etwa von vor dem Beitritt) ist kein Widerspruch.
    quoted = q.ok ? q.payload.id : ''
    if (q.ok) m.replyToSenderName = (await conv(convId)).members.find((x) => x.userId === q.senderId)?.name ?? m.replyToSenderName
  }
  if (!m.enc) return m
  const o = await openEnvelope(convId, m.enc)
  const failed = (reason: string): RawMessage => ({ ...m, preview: reason, truncated: false, media: [], encState: 'failed' })
  if (!o.ok) return failed(o.reason)
  const p = o.payload
  // Der angezeigte Absender muss der Unterzeichner sein, und dieselbe Nachricht
  // darf nicht unter einer zweiten ID wieder auftauchen.
  const seenKey = `${convId}:${o.senderId}:${p.id}`
  const known = seenIds.get(seenKey)
  if (o.senderId !== m.senderId || (known !== undefined && known !== m.id)) return failed(TAMPERED)
  seenIds.set(seenKey, m.id)
  payloads.set(m.id, p)
  // Der Server darf weder den Bezug noch den Text eines Zitats austauschen.
  const swapped = m.replyToBody !== null && quoted !== '' && quoted !== p.q
  if ((p.r ?? null) !== (m.replyToId ?? null) || swapped) {
    m.replyToId = null
    m.replyToBody = null
  }
  m.preview = p.text
  m.truncated = false
  m.encState = 'ok'
  m.unconfirmed = !o.confirmed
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

export async function decryptConversations<T>(list: T[]): Promise<T[]> {
  return Promise.all(
    list.map(async (item) => {
      const cv = item as unknown as { id: number; type?: string; members?: { userId: number }[]; lastMessage: { body: string; enc?: string } | null }
      const partner = cv.type === 'direct' ? cv.members?.find((m) => m.userId !== me)?.userId : undefined
      if (me !== 0 && partner !== undefined) directs.set(cv.id, partner)
      if (cv.members) shown.set(cv.id, new Set(cv.members.map((m) => m.userId)))
      if (!cv.lastMessage?.enc) return item
      const o = await openEnvelope(cv.id, cv.lastMessage.enc)
      const body = o.ok && o.confirmed ? o.payload.text || 'Bild' : 'Verschlüsselte Nachricht'
      return { ...item, lastMessage: { ...cv.lastMessage, body } }
    }),
  )
}

// ── Suche auf dem Gerät ─────────────────────────────────────────────────────

const SEARCH_PAGES = 10 // je 200 Nachrichten

export interface LocalHit {
  kind: 'message'
  id: number
  conversationId: number
  conversationName: string
  senderName: string
  snippet: string
  sentAt: string
}

export async function searchLocal(q: string, nameOf: (convId: number) => string): Promise<LocalHit[]> {
  if (state.status !== 'ready') return []
  const needle = q.toLowerCase()
  const hits: LocalHit[] = []
  let before: number | undefined
  for (let page = 0; page < SEARCH_PAGES; page++) {
    const { data } = await api.get<{ id: number; conversationId: number; senderId: number; senderName: string; enc: string; sentAt: string }[]>(
      '/chat/search/encrypted',
      { params: before ? { before } : {} },
    )
    if (!Array.isArray(data) || data.length === 0) break
    for (const it of data) {
      const o = await openEnvelope(it.conversationId, it.enc)
      if (!o.ok || o.senderId !== it.senderId) continue
      const at = o.payload.text.toLowerCase().indexOf(needle)
      if (at < 0) continue
      const from = Math.max(0, at - 60)
      const text = o.payload.text
      hits.push({
        kind: 'message',
        id: it.id,
        conversationId: it.conversationId,
        conversationName: nameOf(it.conversationId),
        senderName: it.senderName,
        snippet: (from > 0 ? '…' : '') + text.slice(from, from + 140) + (from + 140 < text.length ? '…' : ''),
        sentAt: it.sentAt,
      })
    }
    before = data[data.length - 1].id
    if (data.length < 200) break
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
  fingerprint: string
}

export async function memberSecurity(convId: number): Promise<MemberSecurity[]> {
  const cv = await conv(convId, true)
  if (!identity) return []
  // Die Liste ist angesehen: der Hinweis auf neue Mitglieder hat seinen Zweck erfüllt.
  const rec = await store.loadConv(me, convId)
  if (rec?.added?.length) await store.saveConv(me, convId, { ...rec, added: [] })
  newMembers.delete(convId)
  const own: c.PublicIdentity = {
    keyId: ownKeyId,
    userId: me,
    kemPub: c.toB64(identity.kemPub),
    signPub: c.toB64(identity.signPub),
    selfSig: '',
  }
  const out: MemberSecurity[] = []
  for (const m of cv.members) {
    if (m.userId === me) continue
    const valid = m.key !== null && m.key.userId === m.userId && c.verifyIdentity(m.key)
    const pin = await store.loadPin(me, m.userId)
    const same = valid && pin?.fingerprint === c.fingerprint(m.key!)
    out.push({
      userId: m.userId,
      name: m.name,
      hasKey: valid,
      verified: same && pin!.verified,
      changed: valid && pin !== undefined && (!same || pin.changed === true),
      fingerprint: valid ? c.fingerprint(m.key!) : '',
      safetyNumber: valid ? c.safetyNumber(own, m.key!) : '',
    })
    if (same && pin?.changed) await store.savePin(me, m.userId, { ...pin, changed: false })
  }
  return out.sort((a, b) => a.name.localeCompare(b.name, 'de'))
}

// Bestätigt genau den Schlüssel, dessen Nummer angezeigt wurde. Neu laden und
// dann bestätigen gäbe dem Server Gelegenheit, ihn dazwischen auszutauschen.
export async function setVerified(m: MemberSecurity, verified: boolean): Promise<void> {
  const pin = await store.loadPin(me, m.userId)
  const known = [...new Set([...(pin?.known ?? []), m.fingerprint])]
  await store.savePin(me, m.userId, { fingerprint: m.fingerprint, verified, known })
  convs.clear()
}

// Inhalt des QR-Codes: beide Nutzer-IDs und die Sicherheitsnummer. Beide Geräte
// zeigen denselben Code. Er enthält nichts Geheimes.
const QR_PREFIX = 'TEAMWERK-CHAT:1:'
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

// Wie viele Mitglieder sind mit ihrem aktuellen Schlüssel geprüft? Ohne
// Nebenwirkung: Hinweise auf Wechsel und neue Mitglieder bleiben stehen.
export async function verifiedCount(convId: number, reload = false): Promise<{ verified: number; total: number }> {
  const others = (await conv(convId, reload)).members.filter((m) => m.userId !== me)
  let verified = 0
  for (const m of others) {
    if (!m.key || m.key.userId !== m.userId || !c.verifyIdentity(m.key)) continue
    const pin = await store.loadPin(me, m.userId)
    if (pin?.verified && pin.fingerprint === c.fingerprint(m.key)) verified++
  }
  return { verified, total: others.length }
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

// ── Meldungen ───────────────────────────────────────────────────────────────

export interface ReportSource {
  id: number
  senderId: number
  senderName: string
  sentAt: string
  preview: string
  enc?: string
}
interface ReportItem {
  id: number
  conv: number
  senderId: number
  name: string
  at: string
  text: string
  enc: string | null
  mk: string | null
}
interface ReportBody {
  note: string
  items: ReportItem[]
}

// reportMessage verschlüsselt die Nachricht (letztes Element) samt Kontext für
// die zuständigen Personen. Weitergegeben werden nur die Schlüssel genau dieser
// Nachrichten.
export type ReportRecipient = c.PublicIdentity & { name: string }
export async function reportRecipients(messageId: number): Promise<ReportRecipient[]> {
  return (await api.get<ReportRecipient[]>(`/chat/messages/${messageId}/report-recipients`)).data
}
export async function reportMessage(convId: number, sources: ReportSource[], note: string, recipients: ReportRecipient[]): Promise<void> {
  if (!identity) throw new NotReadyError('Bitte zuerst die Verschlüsselung auf diesem Gerät einrichten.')
  const target = sources[sources.length - 1]
  const cv = await conv(convId)
  const items = sources.map((s): ReportItem => {
    const env = s.enc ? c.parseEnvelope(s.enc) : null
    const chatKey = env && cv.keys.get(env.e)
    return {
      id: s.id,
      conv: convId,
      senderId: s.senderId,
      name: s.senderName,
      at: s.sentAt,
      text: s.preview,
      enc: s.enc ?? null,
      mk: env && chatKey ? c.toB64(c.messageKey(chatKey, convId, env)) : null,
    }
  })
  const key = c.randomBytes(32)
  const sealed = await c.sealReport({ note, items } satisfies ReportBody, key, target.id)
  const wraps = []
  for (const r of recipients) {
    if (r.userId === target.senderId || r.userId === me || !c.verifyIdentity(r)) throw new NotReadyError('Ungültiger Schlüssel einer zuständigen Person')
    if (!(await acceptKey(convId, r.name, r))) throw new VerifiedKeyChangedError([r.name])
    const t = { convId: target.id, epoch: 0, userId: r.userId, keyId: r.keyId, signerKeyId: ownKeyId }
    wraps.push({ userId: r.userId, keyId: r.keyId, ...(await c.wrapChatKey(key, r.kemPub, t, identity, 'report')) })
  }
  await api.post(`/chat/messages/${target.id}/report`, { sealed, recipients: wraps })
}

export interface RawReport {
  id: number
  messageId: number
  conversationId: number // 0 = Nachricht existiert nicht mehr
  reporterId: number
  reporterName: string
  reportedUserId: number
  reportedName: string
  sealed: string
  keyId: number
  wrapped: string
  signerKeyId: number
  sig: string
  createdAt: string
  closedAt: string | null
  signer: c.PublicIdentity
  reportedKeys: c.PublicIdentity[]
}
export interface OpenedReport {
  note: string
  // proven: Unterschrift der gemeldeten Person geprüft. Sonst ist der Text nur
  // die Angabe der meldenden Person.
  // pinned: ihr Schlüssel ist diesem Gerät auch aus eigenen Chats bekannt.
  items: { id: number; name: string; at: string; text: string; proven: boolean; pinned: boolean; images: number }[]
}

export async function openReport(r: RawReport): Promise<OpenedReport> {
  if (!identity || r.keyId !== ownKeyId || r.signer.userId !== r.reporterId || !c.verifyIdentity(r.signer)) throw new NotReadyError(UNREADABLE)
  const t = { convId: r.messageId, epoch: 0, userId: me, keyId: r.keyId, signerKeyId: r.signerKeyId }
  const key = await c.unwrapChatKey(r.wrapped, r.sig, t, identity, r.signer, 'report')
  const body = (await c.openReport(r.sealed, key, r.messageId)) as ReportBody
  const signerPin = await store.loadPin(me, r.reporterId)
  if (signerPin && !signerPin.known.includes(c.fingerprint(r.signer))) throw new NotReadyError(TAMPERED)
  const pin = await store.loadPin(me, r.reportedUserId)
  const items = []
  for (const it of body.items) {
    let text = it.text
    let proven = false
    let images = 0
    // Nur aus dem Chat der gemeldeten Nachricht: sonst ließe sich ein echter Satz
    // aus einem anderen Gespräch unterschieben.
    const sameChat = r.conversationId === 0 || it.conv === r.conversationId
    if (it.enc && it.mk && sameChat && it.senderId === r.reportedUserId) {
      try {
        const env = c.parseEnvelope(it.enc)
        const sender = r.reportedKeys.find((k) => k.keyId === env.k && k.userId === r.reportedUserId && c.verifyIdentity(k) && (!pin || pin.known.includes(c.fingerprint(k))))
        if (sender) {
          const p = (await c.decryptWithMessageKey(env, c.fromB64(it.mk), it.conv, sender)) as Payload
          text = p.text
          images = p.m?.length ?? 0
          proven = true
        }
      } catch {
        // Nicht nachweisbar: Text bleibt als Angabe stehen.
      }
    }
    // Den Namen gibt die meldende Person an; bei Nachweis zählt der echte.
    items.push({ id: it.id, name: proven ? r.reportedName : it.name, at: it.at, text, proven, pinned: proven && pin !== undefined, images })
  }
  return { note: body.note, items }
}
