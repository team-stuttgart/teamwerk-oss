import { describe, expect, it } from 'vitest'
import * as c from '../crypto'

const pub = (id: c.Identity, userId: number, keyId: number): c.PublicIdentity => ({
  keyId,
  userId,
  kemPub: c.toB64(id.kemPub),
  signPub: c.toB64(id.signPub),
  selfSig: c.selfSignature(id, userId),
})
const max = c.newIdentity()
const erika = c.newIdentity()
const maxPub = pub(max, 1, 11)
const erikaPub = pub(erika, 2, 22)

describe('chatE2ee/crypto', () => {
  it('verwendet X-Wing: Schlüssel und Umschlag haben die Größen von X25519 + ML-KEM-768', async () => {
    expect(max.kemPub).toHaveLength(1184 + 32)
    const t = { convId: 5, epoch: 1, userId: 2, keyId: 22, signerKeyId: 11 }
    const w = await c.wrapChatKey(c.randomBytes(32), erikaPub.kemPub, t, max)
    expect(c.fromB64(w.wrapped)).toHaveLength(1088 + 32 + 12 + 48)
  })

  it('leitet aus demselben Geheimnis dieselben Schlüssel ab', () => {
    expect(c.identityFromSecret(max.secret).kemPub).toEqual(max.kemPub)
    expect(c.identityFromSecret(max.secret).signPub).toEqual(max.signPub)
  })

  it('erkennt einen untergeschobenen Verschlüsselungsschlüssel', () => {
    expect(c.verifyIdentity(maxPub)).toBe(true)
    expect(c.verifyIdentity({ ...maxPub, kemPub: erikaPub.kemPub })).toBe(false)
    expect(c.verifyIdentity({ ...maxPub, userId: 3 })).toBe(false)
  })

  it('öffnet einen Chat-Schlüssel nur für Empfänger, Chat und Generation', async () => {
    const key = c.randomBytes(32)
    const t = { convId: 5, epoch: 1, userId: 2, keyId: 22, signerKeyId: 11 }
    const w = await c.wrapChatKey(key, erikaPub.kemPub, t, max)
    expect(await c.unwrapChatKey(w.wrapped, w.sig, t, erika, maxPub)).toEqual(key)
    await expect(c.unwrapChatKey(w.wrapped, w.sig, t, max, maxPub)).rejects.toThrow()
    await expect(c.unwrapChatKey(w.wrapped, w.sig, { ...t, convId: 6 }, erika, maxPub)).rejects.toThrow()
    await expect(c.unwrapChatKey(w.wrapped, w.sig, { ...t, epoch: 2 }, erika, maxPub)).rejects.toThrow()
    await expect(c.unwrapChatKey(w.wrapped, w.sig, t, erika, { ...erikaPub, keyId: 11 })).rejects.toThrow()
  })

  it('verschlüsselt Nachrichten und erkennt jede Veränderung', async () => {
    const key = c.randomBytes(32)
    const env = c.parseEnvelope(await c.encryptMessage({ text: 'Grüße 👍' }, key, 5, 1, 11, max))
    expect(JSON.stringify(env)).not.toContain('Grüße')
    expect(await c.decryptMessage(env, key, 5, maxPub)).toEqual({ text: 'Grüße 👍' })
    await expect(c.decryptMessage(env, c.randomBytes(32), 5, maxPub)).rejects.toThrow()
    await expect(c.decryptMessage(env, key, 6, maxPub)).rejects.toThrow()
    await expect(c.decryptMessage({ ...env, e: 2 }, key, 5, maxPub)).rejects.toThrow()
    await expect(c.decryptMessage(env, key, 5, { ...erikaPub, keyId: 11 })).rejects.toThrow()
    const ct = c.fromB64(env.ct)
    ct[0] ^= 1
    await expect(c.decryptMessage({ ...env, ct: c.toB64(ct) }, key, 5, maxPub)).rejects.toThrow()
  })

  it('verrät kurze Antworten nicht über die Länge', async () => {
    const key = c.randomBytes(32)
    const len = async (text: string) => c.parseEnvelope(await c.encryptMessage({ text }, key, 1, 1, 11, max)).ct.length
    expect(await len('ja')).toBe(await len('nein'))
  })

  it('stellt den Konto-Schlüssel nur mit dem Code und nur für dieselbe Person wieder her', async () => {
    const code = c.newRecoveryCode()
    expect(code).toMatch(/^([0-9A-HJKMNP-TV-Z]{4}-){7}[0-9A-HJKMNP-TV-Z]{4}$/)
    const backup = await c.makeBackup(max, code, 1)
    expect((await c.openBackup(backup, ` ${code.toLowerCase().replace(/-/g, ' ')} `, 1)).secret).toEqual(max.secret)
    await expect(c.openBackup(backup, c.newRecoveryCode(), 1)).rejects.toThrow()
    await expect(c.openBackup(backup, code, 2)).rejects.toThrow()
    await expect(c.openBackup(backup, 'zu kurz', 1)).rejects.toThrow()
  })

  it('Sicherheitsnummer ist auf beiden Seiten gleich und hängt am Schlüssel', () => {
    const n = c.safetyNumber(maxPub, erikaPub)
    expect(n).toMatch(/^(\d{5} ){11}\d{5}$/)
    expect(c.safetyNumber(erikaPub, maxPub)).toBe(n)
    expect(c.safetyNumber(maxPub, pub(c.newIdentity(), 2, 23))).not.toBe(n)
  })

  it('verschlüsselt Bilder mit eigenem Schlüssel', async () => {
    const data = c.randomBytes(5000)
    const { blob, key } = await c.encryptFile(data)
    expect(new TextDecoder().decode(blob.subarray(0, 4))).toBe('TWE1')
    expect(await c.decryptFile(blob, key)).toEqual(data)
    await expect(c.decryptFile(blob, c.toB64(c.randomBytes(32)))).rejects.toThrow()
  })
})
