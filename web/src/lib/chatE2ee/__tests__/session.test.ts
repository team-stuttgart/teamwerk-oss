/* eslint-disable @typescript-eslint/no-explicit-any -- nachgebaute Server-Antworten */
// Mehrere Geräte gegen einen nachgebauten Server, mit der echten Signal-
// Bibliothek. Der Server gilt auch als Angreifer: Tests verändern, was er
// liefert, und prüfen, dass kein Gerät es glaubt.
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Backend } from '../store'

type Session = typeof import('../session')
interface Res { data: unknown }
interface Row { id: number; device: number; messageId: number; reportId: number; userId: number; deviceId: number; kind: number; body: string }
interface Msg { id: number; conv: number; sender: number; enc: string | null; replyToId: number | null; deletedAt: string | null }

const reject = (status: number, error: string) => Object.assign(new Error(error), { isAxiosError: true, response: { status, data: { error } } })

class Server {
  seq = 0
  mode = 'on'
  devices: { id: number; userId: number; state: string; body: any; preKeys: any[] }[] = []
  convs = new Map<number, { type: 'direct' | 'group'; members: number[] }>()
  msgs: Msg[] = []
  queue: Row[] = []
  resends: { messageId: number; userId: number; deviceId: number }[] = []
  franks: { messageId: number; userId: number; frank: string }[] = []
  transfers = new Map<string, { device: number; data: ArrayBuffer }>()
  reports: any[] = []
  listeners: ((event: string, to: number[]) => void)[] = []
  // Eingriff eines bösartigen Servers in eine Antwort.
  tamper: (url: string, data: any) => any = (_u, d) => d

  active = (userId: number) => this.devices.filter((d) => d.userId === userId && d.state === 'active')
  emit(event: string, to: number[]) { this.listeners.forEach((l) => l(event, to)) }
  peers = (ids: number[]) => ids.map((userId) => ({ userId, name: `Person ${userId}`, devices: this.active(userId).map((d) => ({ id: d.id, identity: d.body.identity })) }))

  private store(convId: number, sender: number, raw: string, existing?: Msg, replyToId: number | null = null): number {
    const o = JSON.parse(raw)
    const cv = this.convs.get(convId)!
    const all = cv.members.flatMap((u) => this.active(u)).filter((d) => d.id !== o.d).map((d) => d.id)
    const missing = cv.members.filter((u) => this.active(u).length === 0)
    const same = (a: number[], b: number[]) => a.length === b.length && a.every((x) => b.includes(x))
    if (!same(o.devices, all) || !same(o.missing, missing)) throw reject(409, 'devices_stale')
    const enc = JSON.stringify({ v: 2, c: o.c, d: o.d, f: o.f, g: o.g })
    const m = existing ?? { id: ++this.seq, conv: convId, sender, enc, replyToId, deletedAt: null }
    m.enc = enc
    if (!existing) this.msgs.push(m)
    this.franks.push({ messageId: m.id, userId: sender, frank: o.f })
    for (const e of o.env) this.queue.push({ id: ++this.seq, device: e.d, messageId: m.id, reportId: 0, userId: sender, deviceId: o.d, kind: e.k, body: e.b })
    if (o.g) for (const d of o.devices) this.queue.push({ id: ++this.seq, device: d, messageId: m.id, reportId: 0, userId: sender, deviceId: o.d, kind: 7, body: '' })
    for (const userId of o.missing) this.resends.push({ messageId: m.id, userId, deviceId: 0 })
    return m.id
  }
  remove(msgId: number) {
    const m = this.msgs.find((x) => x.id === msgId)!
    m.enc = null
    m.deletedAt = 'jetzt'
    for (const d of this.convs.get(m.conv)!.members.flatMap(this.active)) {
      this.queue.push({ id: ++this.seq, device: d.id, messageId: msgId, reportId: 0, userId: m.sender, deviceId: 0, kind: 0, body: '' })
    }
  }
  api(user: number) {
    const call = async (method: string, url: string, body?: any, cfg?: any): Promise<Res> => {
      const data = this.handle(user, method, url, body, cfg?.params ?? {})
      return { data: this.tamper(`${method} ${url}`, structuredClone(data)) }
    }
    return {
      get: (u: string, cfg?: any) => call('GET', u, undefined, cfg),
      delete: (u: string, cfg?: any) => call('DELETE', u, undefined, cfg),
      post: (u: string, b?: any, cfg?: any) => call('POST', u, b, cfg),
      put: async (u: string, b?: any, cfg?: any) => call('PUT', u, b instanceof Blob ? await b.arrayBuffer() : b, cfg),
    }
  }
  private handle(user: number, method: string, url: string, body: any, params: any): unknown {
    const [, , , a, b] = url.split('/')
    const is = (m: string, re: RegExp) => method === m && re.test(url)
    if (is('GET', /e2ee\/me$/)) {
      const d = this.devices.find((x) => x.id === params.device && x.userId === user)
      return { mode: this.mode, impersonated: false, state: d?.state ?? 'unknown', preKeys: d?.preKeys.length ?? 0, devices: this.active(user).map((x) => ({ id: x.id, label: x.body.label, identity: x.body.identity, createdAt: '', lastSeenAt: '' })) }
    }
    if (is('POST', /e2ee\/devices$/)) {
      const id = ++this.seq
      this.devices.push({ id, userId: user, state: 'active', body, preKeys: [...body.preKeys] })
      this.emit(`chat:keys-changed:${user}`, [...new Set([...this.convs.values()].filter((x) => x.members.includes(user)).flatMap((x) => x.members)), user])
      return { id }
    }
    if (is('PUT', /devices\/\d+\/keys$/)) {
      const d = this.devices.find((x) => x.id === Number(b))!
      d.preKeys.push(...body.preKeys)
      if (body.signed) Object.assign(d.body, { signed: body.signed, kyber: body.kyber })
      return null
    }
    if (is('DELETE', /devices\/\d+$/)) {
      this.devices.find((d) => d.id === Number(b))!.state = 'removed'
      this.queue = this.queue.filter((q) => q.device !== Number(b))
      return null
    }
    if (is('POST', /bundles$/)) {
      return body.devices.map((id: number) => {
        const d = this.devices.find((x) => x.id === id)!
        return { id, userId: d.userId, registration: d.body.registration, identity: d.body.identity, signed: d.body.signed, kyber: d.body.kyber, preKey: d.preKeys.shift() ?? null }
      })
    }
    if (is('GET', /queue$/)) return this.queue.filter((q) => q.device === params.device).slice(0, 200).map((q) => {
      const m = this.msgs.find((x) => x.id === q.messageId)
      return { ...q, conversationId: m?.conv ?? 0, enc: m?.enc ?? '', sentAt: '2026-01-01 10:00:00' }
    })
    if (is('POST', /queue\/ack$/)) { this.queue = this.queue.filter((q) => q.device !== body.device || q.id > body.upTo); return null }
    if (is('GET', /resends$/)) {
      return this.resends.filter((x) => {
        const m = this.msgs.find((y) => y.id === x.messageId)!
        return m.sender === user && m.enc && JSON.parse(m.enc).d === params.device && this.active(x.userId).some((d) => !x.deviceId || d.id === x.deviceId)
      }).map((x) => ({ ...x, conversationId: this.msgs.find((y) => y.id === x.messageId)!.conv }))
    }
    if (is('POST', /resend-request$/)) {
      this.resends.push({ messageId: Number(a), userId: user, deviceId: body.device })
      this.emit('chat:resend', [this.msgs.find((m) => m.id === Number(a))!.sender])
      return null
    }
    if (is('POST', /envelopes$/)) {
      this.resends = this.resends.filter((x) => !(x.messageId === Number(a) && x.userId === body.userId && x.deviceId === body.deviceId))
      for (const e of body.env) this.queue.push({ id: ++this.seq, device: e.d, messageId: Number(a), reportId: 0, userId: user, deviceId: body.device, kind: e.k, body: e.b })
      return null
    }
    if (is('GET', /conversations\/\d+\/devices$/)) { const cv = this.convs.get(Number(a))!; return { type: cv.type, members: this.peers(cv.members) } }
    if (is('POST', /conversations\/\d+\/messages$/)) return { id: this.store(Number(a), user, body.enc, undefined, body.replyToId ?? null) }
    if (is('PUT', /messages\/\d+$/)) { const m = this.msgs.find((x) => x.id === Number(a))!; this.store(m.conv, user, body.enc, m); return null }
    if (is('PUT', /transfers\//)) { this.transfers.set(`${user}/${b}/${params.device}`, { device: params.device, data: body }); this.emit('chat:transfer', [user]); return null }
    if (is('GET', /transfers\//)) {
      const hit = [...this.transfers].find(([k, t]) => k.startsWith(`${user}/${b}/`) && t.device !== params.device)
      if (!hit) throw reject(404, 'not_found')
      this.transfers.delete(hit[0])
      return hit[1].data
    }
    if (is('POST', /messages\/\d+\/report$/)) {
      const id = ++this.seq
      const m = this.msgs.find((x) => x.id === Number(a))!
      this.reports.push({ id, messageId: m.id, reporterId: user, reporterName: 'Erika', reportedUserId: m.sender, reportedName: 'Max', sealed: body.sealed, franks: this.franks, createdAt: '', closedAt: null })
      for (const e of body.env) this.queue.push({ id: ++this.seq, device: e.d, messageId: 0, reportId: id, userId: user, deviceId: body.device, kind: e.k, body: e.b })
      return null
    }
    throw new Error(`${method} ${url}`)
  }
}

const wasm = readFileSync(path.resolve(process.cwd(), 'src/lib/chatE2ee/signal/signal_bg.wasm'))
let server: Server
const open: Session[] = []

class Phone {
  s!: Session
  // Der lokale Speicher überlebt einen Neustart der App.
  constructor(readonly user: number, private backend?: Backend) {}
  async start(): Promise<Phone> {
    vi.resetModules()
    vi.doMock('../../api', () => ({ api: server.api(this.user) }))
    vi.doMock('../../instance', () => ({ loadInstance: async () => ({ chat_e2ee: 'on' }) }))
    vi.doMock('../signal/load', async () => {
      const { initSync } = await import('../signal/signal')
      return { loadSignal: async () => initSync({ module: wasm }) }
    })
    const store = await import('../store')
    this.backend ??= store.memoryBackend()
    store.setBackend(this.backend)
    this.s = await import('../session')
    open.push(this.s)
    server.listeners.push((e, to) => { if (to.includes(this.user)) void this.s.onChatEvent(e) })
    await this.s.start(this.user)
    await this.s.sync()
    return this
  }
  restart = () => new Phone(this.user, this.backend).start()
  id = () => this.s.getState().deviceId
  async send(conv: number, text: string, r: number | null = null): Promise<number> {
    const res = await this.s.sendEncrypted(conv, this.s.newPayload({ t: 'text', text, r }), (enc) => server.api(this.user).post(`/chat/conversations/${conv}/messages`, { enc, replyToId: r }))
    return (res.data as { id: number }).id
  }
  async edit(msgId: number, text: string) {
    const conv = server.msgs.find((m) => m.id === msgId)!.conv
    await this.s.sendEncrypted(conv, { ...this.s.payloadOf(msgId)!, text }, (enc) => server.api(this.user).put(`/chat/messages/${msgId}`, { enc }))
  }
  async read(conv: number, over: (m: any) => any = (m) => m) {
    const raw = server.msgs.filter((m) => m.conv === conv).map((m) => {
      const q = server.msgs.find((x) => x.id === m.replyToId)
      return over({ id: m.id, senderId: m.sender, preview: 'Verschlüsselte Nachricht', truncated: false, replyToId: m.replyToId, replyToBody: q ? 'x' : null, replyToEnc: q?.enc ?? undefined, poll: null, media: [], enc: m.enc ?? undefined, deletedAt: m.deletedAt })
    })
    return (await this.s.decryptMessages(conv, raw)) as any[]
  }
  texts = async (conv: number) => (await this.read(conv)).map((m) => (m.encState === 'ok' ? m.preview : m.deletedAt ? 'gelöscht' : m.encGap ? 'fehlt' : 'kaputt'))
}
const MAX = 1, ERIKA = 2, UTE = 3
const DIRECT = 10, GROUP = 20
const settle = () => new Promise((r) => setTimeout(r, 30))

beforeEach(() => {
  server = new Server()
  server.seq = 100
  server.convs.set(DIRECT, { type: 'direct', members: [MAX, ERIKA] })
  server.convs.set(GROUP, { type: 'group', members: [MAX, ERIKA, UTE] })
})
afterEach(() => { open.splice(0).forEach((s) => s.stop()) })

describe('Alltag ohne Zutun der Person', () => {
  it('Einzelchat hin und her, auch nach einem Neustart; der Server sieht keinen Text', async () => {
    let max = await new Phone(MAX).start()
    const erika = await new Phone(ERIKA).start()
    expect(max.s.getState().status).toBe('ready')
    const id = await max.send(DIRECT, 'Geheimnis')
    expect(await erika.texts(DIRECT)).toEqual(['Geheimnis'])
    await erika.send(DIRECT, 'Antwort', id)
    const [, reply] = await max.read(DIRECT)
    expect([reply.preview, reply.replyToBody]).toEqual(['Antwort', 'Geheimnis'])
    max = await max.restart()
    await erika.send(DIRECT, 'Noch eine')
    expect(await max.texts(DIRECT)).toEqual(['Geheimnis', 'Antwort', 'Noch eine'])
    expect(server.devices).toHaveLength(2)
    expect(JSON.stringify([server.msgs, server.queue, server.devices])).not.toMatch(/Geheimnis|Antwort|Noch eine/)
  })

  it('Gruppe mit mehreren Geräten je Person', async () => {
    const phones = [await new Phone(MAX).start(), await new Phone(MAX).start(), await new Phone(ERIKA).start(), await new Phone(UTE).start()]
    await phones[0].send(GROUP, 'eins')
    await phones[2].send(GROUP, 'zwei')
    await phones[1].send(GROUP, 'drei')
    await phones[0].send(GROUP, 'vier')
    for (const p of phones) expect(await p.texts(GROUP)).toEqual(['eins', 'zwei', 'drei', 'vier'])
  })

  it('bearbeiten und löschen erreichen jedes Gerät, auch die Suche', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    await erika.s.decryptConversations([{ id: DIRECT, type: 'direct', members: [{ id: MAX, name: 'Max' }, { id: ERIKA, name: 'Erika' }], lastMessage: null }])
    const id = await max.send(DIRECT, 'alt')
    expect(await erika.texts(DIRECT)).toEqual(['alt'])
    await max.read(DIRECT)
    await max.edit(id, 'neu')
    expect(await erika.texts(DIRECT)).toEqual(['neu'])
    expect(await max.texts(DIRECT)).toEqual(['neu'])
    expect(await erika.s.searchLocal('NEU', () => 'Chat')).toMatchObject([{ id, senderName: 'Person 1' }])
    server.remove(id)
    await erika.s.sync()
    expect(await erika.s.searchLocal('neu', () => 'Chat')).toEqual([])
    expect(await erika.texts(DIRECT)).toEqual(['gelöscht'])
  })

  it('wer die App erst später öffnet, bekommt die Nachrichten nachgereicht', async () => {
    const max = await new Phone(MAX).start()
    await max.send(DIRECT, 'schon da')
    await max.send(GROUP, 'auch da')
    const erika = await new Phone(ERIKA).start()
    await vi.waitFor(async () => {
      await erika.s.sync()
      expect([...(await erika.texts(DIRECT)), ...(await erika.texts(GROUP))]).toEqual(['schon da', 'auch da'])
    })
  })

  it('ein neues Gerät sieht alles ab jetzt; Älteres kommt erst mit dem QR-Code', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    await erika.send(DIRECT, 'früher')
    expect(await max.texts(DIRECT)).toEqual(['früher'])
    const neu = await new Phone(MAX).start()
    await settle()
    await erika.send(DIRECT, 'jetzt')
    expect(await neu.texts(DIRECT)).toEqual(['fehlt', 'jetzt'])
    // Beide Seiten erfahren davon, niemand muss etwas bestätigen.
    expect(max.s.getState().newDevices).toHaveLength(1)
    await erika.read(DIRECT)
    expect(erika.s.deviceNotice(DIRECT)).toEqual({ name: 'Person 1', verified: false })

    const offer = max.s.offerHistory()
    expect(await neu.s.joinHistory(offer.code)).toBe(1)
    await offer.done
    expect(await neu.texts(DIRECT)).toEqual(['früher', 'jetzt'])
    await expect(erika.s.joinHistory(offer.code)).rejects.toThrow('anderen Konto')
    await expect(neu.s.joinHistory('TEAMWERK-CHAT:2:1:2:3')).rejects.toThrow('kein Code')
  })

  it('nach langer Pause meldet sich das Gerät still neu an und behält seinen Verlauf', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    await erika.send(DIRECT, 'vorher')
    expect(await max.texts(DIRECT)).toEqual(['vorher'])
    const old = max.id()
    server.devices.find((d) => d.id === old)!.state = 'expired'
    await erika.s.onChatEvent(`chat:keys-changed:${MAX}`)
    await erika.send(DIRECT, 'während der Pause')
    const back = await max.restart()
    expect(back.id()).not.toBe(old)
    await vi.waitFor(async () => {
      await back.s.sync()
      expect(await back.texts(DIRECT)).toEqual(['vorher', 'während der Pause'])
    })
  })

  it('füllt Vorschlüssel nach, wechselt sie wöchentlich und liest weiter', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    const d = server.devices.find((x) => x.id === max.id())!
    d.preKeys.length = 3
    const old = { signed: d.body.signed, kyber: d.body.kyber }
    vi.useFakeTimers({ toFake: ['Date'], now: Date.now() + 8 * 86_400_000 })
    try {
      const back = await max.restart()
      await vi.waitFor(() => expect(d.preKeys).toHaveLength(53))
      expect(new Set(d.preKeys.map((k) => k.id)).size).toBe(53)
      expect([d.body.signed.id, d.body.kyber.id]).toEqual([2, 2])
      const next = { signed: d.body.signed, kyber: d.body.kyber }
      // Ein Gerät hat das alte Paket noch vor dem Wechsel geholt, eines das neue.
      Object.assign(d.body, old)
      await erika.send(DIRECT, 'altes Paket')
      Object.assign(d.body, next)
      const erika2 = await new Phone(ERIKA).start()
      await erika2.send(DIRECT, 'neues Paket')
      expect(await back.texts(DIRECT)).toEqual(['altes Paket', 'neues Paket'])
    } finally {
      vi.useRealTimers()
    }
  })

  it('ein Aussetzer beim Start heilt ohne Neuladen', async () => {
    let fail = true
    server.tamper = (url, data) => {
      if (fail && url.endsWith('/me')) throw new Error('Netz weg')
      return data
    }
    const max = await new Phone(MAX).start()
    expect(max.s.getState().status).toBe('unavailable')
    await expect(max.s.shouldEncrypt()).rejects.toThrow()
    fail = false
    await vi.waitFor(() => expect(max.s.getState().status).toBe('ready'), { timeout: 4500 })
  })

  it('verlorene Umschläge heilen von selbst', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start(), ute = await new Phone(UTE).start()
    await max.send(GROUP, 'eins')
    // Der Umschlag mit dem Gruppenschlüssel geht für Erika kaputt.
    const q = server.queue.find((x) => x.device === erika.id() && x.kind === 3)!
    q.body = q.body.slice(0, 40) + (q.body[40] === 'A' ? 'B' : 'A') + q.body.slice(41)
    expect(await ute.texts(GROUP)).toEqual(['eins'])
    await erika.s.sync()
    await vi.waitFor(async () => {
      await erika.s.sync()
      expect(await erika.texts(GROUP)).toEqual(['eins'])
    })
    await max.send(GROUP, 'zwei')
    expect(await erika.texts(GROUP)).toEqual(['eins', 'zwei'])
  })
})

describe('Schutz', () => {
  it('abgemeldete Geräte und Ausgetretene lesen nichts Neues', async () => {
    const max = await new Phone(MAX).start(), max2 = await new Phone(MAX).start(), ute = await new Phone(UTE).start(), erika = await new Phone(ERIKA).start()
    await settle()
    await erika.send(GROUP, 'alle')
    expect(await ute.texts(GROUP)).toEqual(['alle'])
    await max.s.removeDevice(max2.id())
    server.convs.get(GROUP)!.members = [MAX, ERIKA]
    const id = await erika.send(GROUP, 'ohne Ute')
    expect(server.queue.filter((q) => q.messageId === id).every((q) => q.device === max.id())).toBe(true)
    expect(await max.texts(GROUP)).toEqual(['alle', 'ohne Ute'])
    // Selbst wenn der Server Ute den Gruppeninhalt gibt, fehlt der neue Schlüssel.
    server.queue.push({ id: ++server.seq, device: ute.id(), messageId: id, reportId: 0, userId: ERIKA, deviceId: erika.id(), kind: 7, body: '' })
    expect((await ute.texts(GROUP))[1]).toBe('kaputt')
    // Das abgemeldete Gerät löscht seinen Verlauf und meldet sich nicht von selbst an.
    const after = await max2.restart()
    expect(after.s.getState().status).toBe('removed')
    expect(await after.s.searchLocal('alle', () => 'x')).toEqual([])
    await expect(after.s.shouldEncrypt()).rejects.toThrow('abgemeldet')
    await after.s.rejoin()
    expect(after.s.getState().status).toBe('ready')
  })

  it('der Server kann den Schlüssel eines bekannten Geräts nicht austauschen', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start(), evil = await new Phone(99).start()
    await max.send(DIRECT, 'eins')
    const foreign = server.devices.find((d) => d.id === evil.id())!.body.identity
    server.tamper = (url, data) => {
      if (url.endsWith(`${DIRECT}/devices`)) data.members[1].devices[0].identity = foreign
      return data
    }
    max.s.stop()
    const again = await max.restart()
    await expect(again.send(DIRECT, 'zwei')).rejects.toThrow('anderen Schlüssel')
    expect(erika.id()).toBeGreaterThan(0)
  })

  it('widersprüchliche Schlüsselpakete und fremde Personen im Einzelchat stoppen das Senden', async () => {
    const max = await new Phone(MAX).start()
    await new Phone(ERIKA).start()
    const evil = await new Phone(99).start()
    server.tamper = (url, data) => {
      if (url.endsWith('/bundles')) data[0].identity = server.devices.find((d) => d.id === evil.id())!.body.identity
      return data
    }
    await expect(max.send(DIRECT, 'x')).rejects.toThrow('widersprüchliche Schlüssel')
    server.tamper = (_u, d) => d
    server.convs.get(DIRECT)!.members.push(99)
    await max.s.onChatEvent('chat:keys-changed:99')
    await expect(max.send(DIRECT, 'x')).rejects.toThrow('weitere Personen')
    expect(server.msgs).toHaveLength(0)
  })

  it('Nachrichten lassen sich nicht verschieben, verdoppeln oder umschreiben', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    await new Phone(UTE).start()
    const id = await max.send(DIRECT, 'Ja')
    const frage = await max.send(DIRECT, 'Andere Frage')
    await erika.send(DIRECT, 'Antwort', id)
    await erika.read(DIRECT)
    const show = async (over: (m: any) => any) => (await erika.read(DIRECT, over))[0]
    expect((await show((m) => (m.id === id ? { ...m, senderId: ERIKA } : m))).encState).toBe('failed') // anderer Absender
    expect((await show((m) => (m.id === id ? { ...m, id: 999 } : m))).encState).toBe('failed') // andere Nummer
    expect((await show((m) => (m.id === id ? { ...m, enc: JSON.stringify({ ...JSON.parse(m.enc), f: 'x' }) } : m))).encState).toBe('failed')
    const swapped = (await erika.read(DIRECT, (m) => (m.replyToId ? { ...m, replyToId: frage } : m)))[2]
    expect(swapped.replyToId).toBeNull()
    // Unterlegt der Server im anderen Chat denselben Umschlag, passt der Chat nicht.
    server.msgs.push({ ...server.msgs[0], id: 5000, conv: GROUP })
    expect(await erika.texts(GROUP)).toEqual(['fehlt'])
  })

  it('ein untergeschobenes Gerät bekommt keine alten Nachrichten nachgereicht', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    const id = await max.send(DIRECT, 'nur für Erikas Gerät')
    expect(await erika.texts(DIRECT)).toEqual(['nur für Erikas Gerät'])
    const ghost = await new Phone(ERIKA).start()
    await settle()
    server.resends.push({ messageId: id, userId: ERIKA, deviceId: ghost.id() }, { messageId: id, userId: ERIKA, deviceId: 0 })
    await max.s.onChatEvent('chat:resend')
    expect(server.queue.filter((q) => q.device === ghost.id())).toEqual([])
    expect(await ghost.texts(DIRECT)).toEqual(['fehlt'])
  })

  it('Prüfung ist freiwillig, gleich auf beiden Seiten und endet mit einem neuen Gerät', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start()
    await max.send(DIRECT, 'geht ohne Prüfung')
    const [a] = await max.s.memberSecurity(DIRECT)
    const [b] = await erika.s.memberSecurity(DIRECT)
    expect(a.safetyNumber).toBe(b.safetyNumber)
    expect(max.s.compareScan(a, erika.s.qrText(b))).toBe('match')
    expect(max.s.compareScan(a, erika.s.qrText({ ...b, safetyNumber: '1' }))).toBe('mismatch')
    expect(max.s.compareScan(a, 'https://example.org')).toBe('foreign')
    await max.s.setVerified(a, true)
    expect((await max.s.memberSecurity(DIRECT))[0].verified).toBe(true)
    await new Phone(ERIKA).start()
    await settle()
    await max.send(DIRECT, 'geht weiter')
    expect(max.s.deviceNotice(DIRECT)).toEqual({ name: 'Person 2', verified: true })
    expect((await max.s.memberSecurity(DIRECT))[0]).toMatchObject({ verified: false, changed: true })
  })

  it('schreibt nie Klartext, wenn der Server die Verschlüsselung plötzlich abschaltet', async () => {
    const max = await new Phone(MAX).start()
    server.mode = ''
    const again = await max.restart()
    expect(again.s.getState().downgraded).toBe(true)
    await expect(again.s.shouldEncrypt()).rejects.toThrow()
    again.s.acceptDowngrade()
    expect(await again.s.shouldEncrypt()).toBe(false)
    localStorage.clear()
  })

  it('Meldung: Echtheit wird belegt, Erfundenes nicht', async () => {
    const max = await new Phone(MAX).start(), erika = await new Phone(ERIKA).start(), ute = await new Phone(UTE).start()
    const id = await max.send(DIRECT, 'böse')
    const [m] = await erika.read(DIRECT)
    const source = { id, senderId: MAX, senderName: 'Max', sentAt: '', preview: 'erfunden' }
    await erika.s.reportMessage(DIRECT, [{ ...source, id: 4711 }, source], 'Hinweis', server.peers([UTE]))
    expect(m.preview).toBe('böse')
    await ute.s.sync()
    const opened = await ute.s.openReport(server.reports[0])
    expect(opened.note).toBe('Hinweis')
    expect(opened.items).toMatchObject([{ text: 'erfunden', proven: false }, { text: 'böse', proven: true, name: 'Max' }])
    await expect(max.s.openReport(server.reports[0])).rejects.toThrow()
    await expect(erika.s.reportMessage(DIRECT, [source], '', server.peers([MAX]))).rejects.toThrow('falschen Empfänger')
  })
})
