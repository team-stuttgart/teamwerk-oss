import { describe, expect, it } from 'vitest'
import * as c from '../crypto'

describe('chatE2ee/crypto', () => {
  it('füllt auf 64er-Schritte auf und stellt den Text wieder her', () => {
    expect(c.pad('{"a":"ja"}')).toHaveLength(64)
    expect(c.pad('{"a":"nein"}')).toHaveLength(64)
    expect(c.unpad(c.pad('{"a":"Grüße "}'))).toBe('{"a":"Grüße "}')
  })
  it('Sicherheitsnummer ist auf beiden Seiten gleich und hängt an jedem Gerät', () => {
    const a = { userId: 1, identities: ['x', 'y'] }
    const b = { userId: 2, identities: ['z'] }
    const n = c.safetyNumber(a, b)
    expect(n).toMatch(/^(\d{5} ){11}\d{5}$/)
    expect(c.safetyNumber(b, { userId: 1, identities: ['y', 'x'] })).toBe(n)
    expect(c.safetyNumber(a, { userId: 2, identities: ['z', 'fremd'] })).not.toBe(n)
  })
  it('Bilder und Daten: falscher Schlüssel oder Zusammenhang schlägt fehl', async () => {
    const { blob, key } = await c.encryptFile(new Uint8Array([1, 2, 3]))
    expect(new TextDecoder().decode(blob.subarray(0, 4))).toBe('TWE1')
    expect([...(await c.decryptFile(blob, key))]).toEqual([1, 2, 3])
    await expect(c.decryptFile(blob, c.toB64(c.randomBytes(32)))).rejects.toThrow()
    const k = c.randomBytes(32)
    const sealed = await c.sealJson({ a: 1 }, k, 'report|1')
    expect(await c.openJson(sealed, k, 'report|1')).toEqual({ a: 1 })
    await expect(c.openJson(sealed, k, 'report|2')).rejects.toThrow()
  })
  it('die Kennung einer Übertragung verrät den Schlüssel nicht', () => {
    const t = c.transferKeys(c.randomBytes(32))
    expect(t.id).toMatch(/^[0-9a-f]{64}$/)
    expect(t.id).not.toBe(Array.from(t.key, (b) => b.toString(16).padStart(2, '0')).join(''))
  })
})
