// Der Server gilt hier als Angreifer: er antwortet mit untergeschobenen
// Schlüsseln, Personen und Inhalten. Das Gerät darf ihm nichts davon glauben.
import { beforeEach, describe, expect, it, vi } from 'vitest'

const get = vi.fn()
const post = vi.fn()
const put = vi.fn()
vi.mock('../../api', () => ({ api: { get: (...a: unknown[]) => get(...a), post: (...a: unknown[]) => post(...a), put: (...a: unknown[]) => put(...a) } }))
vi.mock('../../instance', () => ({ loadInstance: async () => ({ chat_e2ee: 'on' }) }))

import * as c from '../crypto'
import * as s from '../session'
import * as store from '../store'

const CONV = 5
const pub = (id: c.Identity, userId: number, keyId: number): c.PublicIdentity => ({
  keyId,
  userId,
  kemPub: c.toB64(id.kemPub),
  signPub: c.toB64(id.signPub),
  selfSig: c.selfSignature(id, userId),
})

let ME = 100
let max: c.Identity, erika: c.Identity, evil: c.Identity
let maxPub: c.PublicIdentity, erikaPub: c.PublicIdentity, evilPub: c.PublicIdentity
let ERIKA = 0
let keys: Record<string, unknown>
let pending: unknown[]
let created: { epoch: number; members: { userId: number; keyId: number | null; wrapped: string; sig: string }[] }[]
let shares: unknown[]

async function wrapFor(chatKey: Uint8Array, epoch: number, signer: c.Identity, signerKeyId: number) {
  const t = { convId: CONV, epoch, userId: ME, keyId: maxPub.keyId, signerKeyId }
  return { epoch, keyId: maxPub.keyId, signerKeyId, ...(await c.wrapChatKey(chatKey, maxPub.kemPub, t, signer)) }
}
const members = (...extra: { userId: number; name: string; key: c.PublicIdentity | null }[]) => [
  { userId: ME, name: 'Max', key: maxPub },
  { userId: ERIKA, name: 'Erika', key: erikaPub },
  ...extra,
]
const send = (text = 'geheim') => {
  let sent = ''
  return s.sendEncrypted(CONV, s.newPayload({ t: 'text', text, r: null }), async (enc) => { sent = enc }).then(() => c.parseEnvelope(sent))
}
const raw = (over: object) => ({
  id: 1, senderId: ERIKA, preview: 'Verschlüsselte Nachricht', truncated: false, replyToId: null, replyToBody: null, poll: null, media: [], ...over,
})
const payload = (over: object = {}) => ({ id: c.toB64(c.randomBytes(16)), t: 'text', text: 'Hallo', r: null, ...over })

beforeEach(async () => {
  // Eigene Nutzer-IDs je Test: der Speicher überlebt sonst den Testfall.
  ME += 10
  ERIKA = ME + 1
  max = c.newIdentity(); erika = c.newIdentity(); evil = c.newIdentity()
  maxPub = pub(max, ME, 11); erikaPub = pub(erika, ERIKA, 22); evilPub = pub(evil, ERIKA, 66)
  created = []; shares = []; pending = []
  get.mockImplementation(async (url: string) => {
    if (url === '/chat/e2ee/me') return { data: { mode: 'on', impersonated: false, identity: maxPub, backup: 'x' } }
    if (url === '/chat/e2ee/pending') return { data: pending }
    if (url.endsWith('/keys')) return { data: keys }
    throw new Error(url)
  })
  post.mockImplementation(async (url: string, body: never) => {
    if (url.endsWith('/epochs')) created.push(body)
    if (url.endsWith('/shares')) shares.push(body)
    return { data: {} }
  })
  s.stop()
  await store.saveSecret(ME, max.secret)
  await s.start(ME)
  await s.sharePending()
  expect(s.getState().status).toBe('ready')
})

describe('chatE2ee/session gegen einen bösartigen Server', () => {
  it('nutzt einen echten Chat-Schlüssel eines Mitglieds ohne Neuverteilung', async () => {
    const key = c.randomBytes(32)
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(key, 1, erika, 22)], signers: [maxPub, erikaPub] }
    const env = await send()
    expect(created).toHaveLength(0)
    expect(await c.decryptMessage(env, key, CONV, maxPub)).toMatchObject({ text: 'geheim' })
  })

  it('verschlüsselt nie mit einem Chat-Schlüssel, den ein falsches „Mitglied" unterschrieben hat', async () => {
    const known = c.randomBytes(32) // kennt der Server
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(known, 1, evil, 66)], signers: [maxPub, erikaPub, evilPub] }
    const env = await send()
    expect(created).toHaveLength(1)
    expect(env.e).toBe(2)
    await expect(c.decryptMessage(env, known, CONV, maxPub)).rejects.toThrow()
  })

  it('verschlüsselt nicht mit einem zurückgedrehten Stand', async () => {
    const old = await wrapFor(c.randomBytes(32), 1, erika, 22)
    keys = { epoch: 3, stale: false, members: members(), wraps: [old, await wrapFor(c.randomBytes(32), 3, erika, 22)], signers: [maxPub, erikaPub] }
    expect((await send()).e).toBe(3)
    s.invalidate(CONV)
    keys = { epoch: 1, stale: false, members: members(), wraps: [old], signers: [maxPub, erikaPub] }
    await send()
    expect(created).toHaveLength(1)
  })

  it('verweigert eine dritte Person im Einzelchat', async () => {
    await s.decryptConversations([{ id: CONV, type: 'direct', members: [{ userId: ME }, { userId: ERIKA }], lastMessage: null }])
    keys = { epoch: 0, stale: true, members: members({ userId: ME + 5, name: 'Erika', key: pub(evil, ME + 5, 66) }), wraps: [], signers: [] }
    await expect(send()).rejects.toThrow('weitere Personen')
    expect(created).toHaveLength(0)
  })

  it('reicht Chat-Schlüssel nur an Mitglieder nach', async () => {
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(c.randomBytes(32), 1, erika, 22)], signers: [maxPub, erikaPub] }
    s.invalidate(CONV)
    pending = [
      { conversationId: CONV, epoch: 1, key: pub(evil, ME + 5, 66) }, // kein Mitglied
      { conversationId: CONV, epoch: 1, key: evilPub }, // Mitglied, fremder Schlüssel
      { conversationId: CONV, epoch: 1, key: erikaPub },
    ]
    await s.sharePending()
    expect(shares).toEqual([expect.objectContaining({ userId: ERIKA, keyId: 22 })])
  })

  it('reicht den Schlüssel auch nach, wenn die Mitgliederliste noch aus dem Zwischenspeicher kommt', async () => {
    const wraps = [await wrapFor(c.randomBytes(32), 1, max, 11)]
    keys = { epoch: 1, stale: false, members: [members()[0], { userId: ERIKA, name: 'Erika', key: null }], wraps, signers: [maxPub] }
    await send()
    keys = { epoch: 1, stale: false, members: members(), wraps, signers: [maxPub, erikaPub] }
    pending = [{ conversationId: CONV, epoch: 1, key: erikaPub }]
    await s.sharePending()
    expect(shares).toHaveLength(1)
  })

  it('kennzeichnet Nachrichten mit untergeschobenem Schlüssel', async () => {
    const real = c.randomBytes(32), fake = c.randomBytes(32)
    keys = {
      epoch: 2, stale: false, members: members(), signers: [maxPub, erikaPub, evilPub],
      wraps: [await wrapFor(real, 1, erika, 22), await wrapFor(fake, 2, evil, 66)],
    }
    s.invalidate(CONV)
    const [ok, forged] = await s.decryptMessages(CONV, [
      raw({ id: 1, enc: await c.encryptMessage(payload(), real, CONV, 1, 22, erika) }),
      raw({ id: 2, enc: await c.encryptMessage(payload({ text: 'gefälscht' }), fake, CONV, 2, 66, evil) }),
    ]) as { unconfirmed?: boolean; preview: string }[]
    expect(ok).toMatchObject({ preview: 'Hallo', unconfirmed: false })
    expect(forged.unconfirmed).toBe(true)
  })

  it('kennzeichnet Klartext nach Beginn der Verschlüsselung, auch in einem späteren Abruf', async () => {
    const key = c.randomBytes(32)
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(key, 1, erika, 22)], signers: [maxPub, erikaPub] }
    s.invalidate(CONV)
    const enc = await c.encryptMessage(payload(), key, CONV, 1, 22, erika)
    const flags = async (...m: object[]) => (await s.decryptMessages(CONV, m) as { plain?: boolean }[]).map((x) => x.plain)
    expect(await flags(raw({ id: 1 }), raw({ id: 2, enc }))).toEqual([false, false])
    expect(await flags(raw({ id: 3 }), raw({ id: 4, isSystem: true }))).toEqual([true, false])
  })

  it('nennt Mitleser, die in der angezeigten Liste fehlen, und wechselt den Schlüssel nach einem Austritt selbst', async () => {
    const third = { userId: ME + 5, name: 'Moritz', key: pub(evil, ME + 5, 66) }
    await s.decryptConversations([{ id: CONV, type: 'group', members: [{ userId: ME }, { userId: ERIKA }], lastMessage: null }])
    keys = { epoch: 0, stale: true, members: members(third), wraps: [], signers: [] }
    const first = await send()
    expect(s.newMemberNames(CONV)).toEqual(['Moritz'])
    keys = { epoch: first.e, stale: false, members: members(), wraps: [await wrapFor(c.randomBytes(32), first.e, erika, 22)], signers: [maxPub, erikaPub] }
    s.invalidate(CONV)
    await send()
    expect(created).toHaveLength(2)
  })

  it('gibt alte Schlüssel nicht an einen Schlüssel, der einen anderen abgelöst hat', async () => {
    await store.savePin(ME, ERIKA, { fingerprint: 'alt', verified: false, known: ['alt'] })
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(c.randomBytes(32), 1, max, 11)], signers: [maxPub, erikaPub] }
    s.invalidate(CONV)
    pending = [{ conversationId: CONV, epoch: 1, key: erikaPub }]
    await s.sharePending()
    expect(shares).toHaveLength(0)
  })

  it('verschlüsselt eine Meldung nie für die gemeldete Person', async () => {
    const source = { id: 1, senderId: ERIKA, senderName: 'Erika', sentAt: '', preview: 'x' }
    await expect(s.reportMessage(CONV, [source], '', [{ ...erikaPub, name: 'Vorstand' }])).rejects.toThrow('Ungültiger Schlüssel')
  })

  it('verwirft angehängte Klartextbilder und ausgetauschte Zitate', async () => {
    const key = c.randomBytes(32)
    keys = { epoch: 1, stale: false, members: members(), wraps: [await wrapFor(key, 1, erika, 22)], signers: [maxPub, erikaPub] }
    s.invalidate(CONV)
    const seal = (p: object) => c.encryptMessage(p, key, CONV, 1, 22, erika)
    const quoted = payload({ text: 'Original' })
    const other = await seal(payload({ text: 'Anderes' }))
    const reply = await seal(payload({ r: 1, q: quoted.id }))
    const [img, good, swapped, plain] = await s.decryptMessages(CONV, [
      raw({ id: 3, enc: await seal(payload()), media: [{ id: 9, url: '/media/9' }] }),
      raw({ id: 4, enc: reply, replyToId: 1, replyToBody: 'x', replyToEnc: await seal(quoted) }),
    ].concat([
      raw({ id: 5, enc: await seal(payload({ r: 1, q: quoted.id })), replyToId: 1, replyToBody: 'x', replyToEnc: other }),
      raw({ id: 6, enc: await seal(payload({ r: 1, q: quoted.id })), replyToId: 1, replyToBody: 'erfunden' }),
    ])) as { media: unknown[]; replyToBody: string | null }[]
    expect(img.media).toEqual([])
    expect(good.replyToBody).toBe('Original')
    expect(swapped.replyToBody).toBeNull()
    expect(plain.replyToBody).toBeNull()
  })

  it('erneuert den Wiederherstellungscode: derselbe Schlüssel, der alte Code gilt nicht mehr', async () => {
    const old = c.newRecoveryCode()
    let backup = await c.makeBackup(max, old, ME)
    put.mockImplementation(async (_url: string, body: { backup: string }) => { backup = body.backup })
    const next = s.prepareNewCode()
    expect(put).not.toHaveBeenCalled() // erst nach Bestätigung
    await next.commit()
    expect((await c.openBackup(backup, next.code, ME)).secret).toEqual(max.secret)
    await expect(c.openBackup(backup, old, ME)).rejects.toThrow()
    expect(JSON.stringify(put.mock.calls)).not.toContain(next.code)
  })

  it('bestätigt genau den angezeigten Schlüssel, nicht einen danach ausgetauschten', async () => {
    keys = { epoch: 0, stale: true, members: members(), wraps: [], signers: [] }
    const [shown] = await s.memberSecurity(CONV)
    keys = { epoch: 0, stale: true, members: [members()[0], { userId: ERIKA, name: 'Erika', key: evilPub }], wraps: [], signers: [] }
    await s.setVerified(shown, true)
    await expect(send()).rejects.toThrow('Neuer Schlüssel bei Erika')
    expect(created).toHaveLength(0)
  })

  it('erkennt am QR-Code einen untergeschobenen Schlüssel', async () => {
    keys = { epoch: 0, stale: true, members: members(), wraps: [], signers: [] }
    const [real] = await s.memberSecurity(CONV)
    // Erikas Gerät rechnet mit den echten Schlüsseln beider Seiten.
    const erikasCode = `TEAMWERK-CHAT:1:${ME}:${ERIKA}:${c.safetyNumber(erikaPub, maxPub).replace(/ /g, '')}`
    expect(s.qrText(real)).toBe(erikasCode)
    expect(s.compareScan(real, erikasCode)).toBe('match')
    const swapped = { ...real, safetyNumber: c.safetyNumber(maxPub, evilPub) }
    expect(s.compareScan(swapped, erikasCode)).toBe('mismatch')
    expect(s.compareScan(real, s.qrText({ ...real, userId: ERIKA + 1 }))).toBe('other')
    expect(s.compareScan(real, 'https://example.org')).toBe('foreign')
    expect(s.compareScan({ ...real, hasKey: false, safetyNumber: '' }, `TEAMWERK-CHAT:1:${ME}:${ERIKA}:`)).toBe('foreign')
  })

  it('zählt nur Personen als geprüft, deren aktueller Schlüssel geprüft ist', async () => {
    keys = { epoch: 0, stale: true, members: members({ userId: ERIKA + 1, name: 'Uwe', key: null }), wraps: [], signers: [] }
    expect(await s.verifiedCount(CONV)).toEqual({ verified: 0, total: 2 })
    const shown = (await s.memberSecurity(CONV)).find((m) => m.userId === ERIKA)!
    await s.setVerified(shown, true)
    expect(await s.verifiedCount(CONV)).toEqual({ verified: 1, total: 2 })
    keys = { epoch: 0, stale: true, members: [members()[0], { userId: ERIKA, name: 'Erika', key: evilPub }], wraps: [], signers: [] }
    expect(await s.verifiedCount(CONV, true)).toEqual({ verified: 0, total: 1 })
    await expect(send()).rejects.toThrow('Neuer Schlüssel bei Erika') // Zählen bestätigt nichts
  })
})
