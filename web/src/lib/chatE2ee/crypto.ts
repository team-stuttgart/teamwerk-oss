// Kleine Krypto-Helfer rund um das Signal-Protokoll (Change
// chat-signal-protokoll). Nachrichten verschlüsselt libsignal (signal/); hier
// steht nur, was Signal ebenfalls daneben löst: Bilder, Prüfwerte für Meldungen,
// Sicherheitsnummer und die Übertragung des Verlaufs.
import { hkdf } from '@noble/hashes/hkdf.js'
import { sha256, sha512 } from '@noble/hashes/sha2.js'

const enc = new TextEncoder()
const dec = new TextDecoder()
const V = 'teamwerk-chat/v2/'
const IV_LEN = 12

export function toB64(b: Uint8Array): string {
  let s = ''
  for (let i = 0; i < b.length; i += 0x8000) s += String.fromCharCode(...b.subarray(i, i + 0x8000))
  return btoa(s)
}
export function fromB64(s: string): Uint8Array {
  return Uint8Array.from(atob(s), (c) => c.charCodeAt(0))
}
export function randomBytes(n: number): Uint8Array {
  return crypto.getRandomValues(new Uint8Array(n))
}
function concat(...parts: Uint8Array[]): Uint8Array {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0))
  let o = 0
  for (const p of parts) {
    out.set(p, o)
    o += p.length
  }
  return out
}

// noble und WebCrypto sind sich über den Puffer-Typ uneins (SharedArrayBuffer);
// zur Laufzeit sind es immer normale Uint8Arrays.
const buf = (b: Uint8Array) => b as unknown as BufferSource

async function seal(key: Uint8Array, data: Uint8Array, aad: Uint8Array): Promise<Uint8Array> {
  const iv = randomBytes(IV_LEN)
  const k = await crypto.subtle.importKey('raw', buf(key), 'AES-GCM', false, ['encrypt'])
  return concat(iv, new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: buf(iv), additionalData: buf(aad) }, k, buf(data))))
}
async function open(key: Uint8Array, data: Uint8Array, aad: Uint8Array): Promise<Uint8Array> {
  const k = await crypto.subtle.importKey('raw', buf(key), 'AES-GCM', false, ['decrypt'])
  const iv = data.subarray(0, IV_LEN)
  return new Uint8Array(await crypto.subtle.decrypt({ name: 'AES-GCM', iv: buf(iv), additionalData: buf(aad) }, k, buf(data.subarray(IV_LEN))))
}

// ── Nachrichten ─────────────────────────────────────────────────────────────

// Auf 64er-Schritte auffüllen: die genaue Länge verrät sonst kurze Antworten wie
// „ja" und „nein". Leerzeichen am Ende stören JSON nicht.
export function pad(text: string): Uint8Array {
  const plain = enc.encode(text)
  const out = new Uint8Array(Math.ceil((plain.length + 1) / 64) * 64).fill(0x20)
  out.set(plain)
  return out
}
export const unpad = (b: Uint8Array): string => dec.decode(b).trimEnd()

// Prüfwert einer Fassung. Der Zufallswert im Inhalt verhindert, dass der Server
// den Text durch Probieren errät.
export const frank = (raw: string): string => toB64(sha256(enc.encode(raw)))

// ── Sicherheitsnummer ───────────────────────────────────────────────────────

export interface Party {
  userId: number
  identities: string[]
}
// Über alle Geräte beider Personen, auf beiden Seiten gleich: 12 × 5 Ziffern.
export function safetyNumber(a: Party, b: Party): string {
  const text = [a, b]
    .sort((x, y) => x.userId - y.userId)
    .map((p) => `${p.userId}:${[...p.identities].sort().join(',')}`)
    .join('|')
  const h = sha512(enc.encode(`${V}safety|${text}`))
  const groups: string[] = []
  for (let i = 0; i < 12; i++) {
    let n = 0
    for (let j = 0; j < 5; j++) n = n * 256 + h[i * 5 + j]
    groups.push(String(n % 100000).padStart(5, '0'))
  }
  return groups.join(' ')
}

// ── Daten unter einem Einmal-Schlüssel (Meldung, Verlauf) ───────────────────

export async function sealJson(data: unknown, key: Uint8Array, label: string): Promise<Uint8Array> {
  return seal(key, enc.encode(JSON.stringify(data)), enc.encode(V + label))
}
export async function openJson(sealed: Uint8Array, key: Uint8Array, label: string): Promise<unknown> {
  return JSON.parse(dec.decode(await open(key, sealed, enc.encode(V + label))))
}

// Aus dem Geheimnis des QR-Codes: Kennung für den Server und Schlüssel. Die
// Kennung verrät den Schlüssel nicht.
export function transferKeys(secret: Uint8Array): { id: string; key: Uint8Array } {
  const id = hkdf(sha256, secret, undefined, enc.encode(`${V}transfer-id`), 32)
  return {
    id: Array.from(id, (b) => b.toString(16).padStart(2, '0')).join(''),
    key: hkdf(sha256, secret, undefined, enc.encode(`${V}transfer-key`), 32),
  }
}

// ── Bilder ──────────────────────────────────────────────────────────────────

const MAGIC = enc.encode('TWE1') // prüft der Upload (internal/media)

export async function encryptFile(data: Uint8Array): Promise<{ blob: Uint8Array; key: string }> {
  const key = randomBytes(32)
  return { blob: concat(MAGIC, await seal(key, data, MAGIC)), key: toB64(key) }
}
export async function decryptFile(blob: Uint8Array, key: string): Promise<Uint8Array> {
  return open(fromB64(key), blob.subarray(MAGIC.length), MAGIC)
}
