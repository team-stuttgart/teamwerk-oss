// Krypto-Kern der Chat-Verschlüsselung (Change chat-ende-zu-ende). Reine
// Funktionen ohne Netz und Speicher.
//
// Bausteine: X-Wing (X25519 + ML-KEM-768, hybrid post-quantum) verpackt je
// Mitglied den Chat-Schlüssel, AES-256-GCM verschlüsselt Nachrichten und Bilder,
// Ed25519 signiert. Jede Signatur und jedes GCM-Tag bindet ihren Kontext (Chat,
// Generation, Absender, Empfänger): der Server kann nichts in einen anderen
// Zusammenhang verschieben, ohne dass es auffällt.
import { ed25519 } from '@noble/curves/ed25519.js'
import { hkdf } from '@noble/hashes/hkdf.js'
import { sha256, sha512 } from '@noble/hashes/sha2.js'
import { ml_kem768_x25519 as xwing } from '@noble/post-quantum/hybrid.js'

const enc = new TextEncoder()
const dec = new TextDecoder()
const V = 'teamwerk-chat/v1/'
const KEM_CT_LEN = 1120
const IV_LEN = 12

export interface PublicIdentity {
  keyId: number
  userId: number
  kemPub: string
  signPub: string
  selfSig: string
}

export interface Identity {
  secret: Uint8Array
  kemSecret: Uint8Array
  kemPub: Uint8Array
  signSecret: Uint8Array
  signPub: Uint8Array
}

export interface Envelope {
  v: 1
  e: number
  k: number
  iv: string
  ct: string
  s: string
}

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
const context = (label: string, ...ids: number[]) => enc.encode(`${V}${label}|${ids.join('|')}|`)

// noble und WebCrypto sind sich über den Puffer-Typ uneins (SharedArrayBuffer);
// zur Laufzeit sind es immer normale Uint8Arrays.
const buf = (b: Uint8Array) => b as unknown as BufferSource

async function aes(key: Uint8Array, use: KeyUsage): Promise<CryptoKey> {
  return crypto.subtle.importKey('raw', buf(key), 'AES-GCM', false, [use])
}
async function seal(key: Uint8Array, iv: Uint8Array, data: Uint8Array, aad: Uint8Array): Promise<Uint8Array> {
  const k = await aes(key, 'encrypt')
  return new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: buf(iv), additionalData: buf(aad) }, k, buf(data)))
}
async function open(key: Uint8Array, iv: Uint8Array, data: Uint8Array, aad: Uint8Array): Promise<Uint8Array> {
  const k = await aes(key, 'decrypt')
  return new Uint8Array(await crypto.subtle.decrypt({ name: 'AES-GCM', iv: buf(iv), additionalData: buf(aad) }, k, buf(data)))
}

// ── Konto-Schlüssel ─────────────────────────────────────────────────────────

export function identityFromSecret(secret: Uint8Array): Identity {
  const kem = xwing.keygen(hkdf(sha256, secret, undefined, enc.encode(`${V}kem`), 32))
  const signSecret = hkdf(sha256, secret, undefined, enc.encode(`${V}sign`), 32)
  return {
    secret,
    kemSecret: kem.secretKey,
    kemPub: kem.publicKey,
    signSecret,
    signPub: ed25519.getPublicKey(signSecret),
  }
}
export function newIdentity(): Identity {
  return identityFromSecret(randomBytes(32))
}

export function selfSignature(id: Identity, userId: number): string {
  return toB64(ed25519.sign(concat(context('identity', userId), id.kemPub), id.signSecret))
}
export function verifyIdentity(p: PublicIdentity): boolean {
  try {
    return ed25519.verify(fromB64(p.selfSig), concat(context('identity', p.userId), fromB64(p.kemPub)), fromB64(p.signPub))
  } catch {
    return false
  }
}
export function fingerprint(p: Pick<PublicIdentity, 'kemPub' | 'signPub'>): string {
  return toB64(sha256(concat(fromB64(p.signPub), fromB64(p.kemPub))))
}

// Sicherheitsnummer zweier Personen: auf beiden Geräten gleich, 12 × 5 Ziffern.
export function safetyNumber(a: PublicIdentity, b: PublicIdentity): string {
  const [x, y] = a.userId < b.userId ? [a, b] : [b, a]
  const h = sha512(
    concat(context('safety', x.userId, y.userId), fromB64(x.signPub), fromB64(x.kemPub), fromB64(y.signPub), fromB64(y.kemPub)),
  )
  const groups: string[] = []
  for (let i = 0; i < 12; i++) {
    let n = 0
    for (let j = 0; j < 5; j++) n = n * 256 + h[i * 5 + j]
    groups.push(String(n % 100000).padStart(5, '0'))
  }
  return groups.join(' ')
}

// ── Wiederherstellungscode ──────────────────────────────────────────────────

const B32 = '0123456789ABCDEFGHJKMNPQRSTVWXYZ' // Crockford: ohne I, L, O, U
const CODE_BYTES = 20 // 160 Bit: zufällig, daher kein langsames KDF nötig

export function newRecoveryCode(): string {
  const chars = Array.from(randomBytes(32), (b) => B32[b & 31]).join('')
  return chars.match(/.{4}/g)!.join('-')
}
function codeKey(code: string): Uint8Array {
  const clean = code.toUpperCase().replace(/[\s-]/g, '').replace(/O/g, '0').replace(/[IL]/g, '1')
  if (clean.length !== (CODE_BYTES * 8) / 5 || [...clean].some((c) => !B32.includes(c))) throw new Error('invalid code')
  return hkdf(sha256, enc.encode(clean), undefined, enc.encode(`${V}backup`), 32)
}
export async function makeBackup(id: Identity, code: string, userId: number): Promise<string> {
  const iv = randomBytes(IV_LEN)
  return toB64(concat(iv, await seal(codeKey(code), iv, id.secret, context('backup', userId))))
}
// Beweist dem Server, dass die neue Sicherung vom Besitzer des Schlüssels kommt.
export function signBackup(id: Identity, userId: number, keyId: number, backup: string): string {
  return toB64(ed25519.sign(concat(context('backup-update', userId, keyId), enc.encode(backup)), id.signSecret))
}
export async function openBackup(backup: string, code: string, userId: number): Promise<Identity> {
  const raw = fromB64(backup)
  return identityFromSecret(await open(codeKey(code), raw.subarray(0, IV_LEN), raw.subarray(IV_LEN), context('backup', userId)))
}

// ── Chat-Schlüssel je Mitglied ──────────────────────────────────────────────

export interface WrapTarget {
  convId: number
  epoch: number
  userId: number
  keyId: number
  signerKeyId: number
}
// Meldungen nutzen dieselbe Verpackung mit eigenem Etikett: convId ist dann die
// Nachricht, epoch 0. Ein Umschlag ist so nie als der andere verwendbar.
export type WrapKind = 'wrap' | 'report'
const wrapContext = (t: WrapTarget, kind: WrapKind) =>
  context(kind, t.convId, t.epoch, t.userId, t.keyId, t.signerKeyId)

export async function wrapChatKey(
  chatKey: Uint8Array,
  recipientKemPub: string,
  t: WrapTarget,
  signer: Identity,
  kind: WrapKind = 'wrap',
): Promise<{ wrapped: string; sig: string }> {
  const ctx = wrapContext(t, kind)
  const pub = fromB64(recipientKemPub)
  const { cipherText, sharedSecret } = xwing.encapsulate(pub)
  const key = hkdf(sha256, sharedSecret, sha256(pub), ctx, 32)
  const iv = randomBytes(IV_LEN)
  const wrapped = concat(cipherText, iv, await seal(key, iv, chatKey, ctx))
  return { wrapped: toB64(wrapped), sig: toB64(ed25519.sign(concat(ctx, wrapped), signer.signSecret)) }
}

export async function unwrapChatKey(
  wrapped: string,
  sig: string,
  t: WrapTarget,
  me: Identity,
  signer: PublicIdentity,
  kind: WrapKind = 'wrap',
): Promise<Uint8Array> {
  const ctx = wrapContext(t, kind)
  const raw = fromB64(wrapped)
  if (signer.keyId !== t.signerKeyId || !ed25519.verify(fromB64(sig), concat(ctx, raw), fromB64(signer.signPub))) {
    throw new Error('invalid wrap signature')
  }
  const shared = xwing.decapsulate(raw.subarray(0, KEM_CT_LEN), me.kemSecret)
  const key = hkdf(sha256, shared, sha256(me.kemPub), ctx, 32)
  const body = raw.subarray(KEM_CT_LEN)
  return open(key, body.subarray(0, IV_LEN), body.subarray(IV_LEN), ctx)
}

// ── Nachrichten ─────────────────────────────────────────────────────────────

// Jede Nachricht hat einen eigenen, aus dem Chat-Schlüssel abgeleiteten
// Schlüssel. Eine Meldung gibt nur diesen weiter: die zuständige Person kann
// genau die gemeldete Nachricht prüfen, nicht den ganzen Chat lesen.
export function messageKey(chatKey: Uint8Array, convId: number, env: Pick<Envelope, 'e' | 'k' | 'iv'>): Uint8Array {
  return hkdf(sha256, chatKey, fromB64(env.iv), context('message-key', convId, env.e, env.k), 32)
}

export async function encryptMessage(
  payload: unknown,
  chatKey: Uint8Array,
  convId: number,
  epoch: number,
  senderKeyId: number,
  sender: Identity,
): Promise<string> {
  const ctx = context('message', convId, epoch, senderKeyId)
  const iv = randomBytes(IV_LEN)
  // Auf 64er-Schritte auffüllen: die genaue Textlänge verrät sonst kurze
  // Antworten wie „ja" und „nein". Leerzeichen am Ende stören JSON nicht.
  const plain = enc.encode(JSON.stringify(payload))
  const padded = new Uint8Array(Math.ceil((plain.length + 1) / 64) * 64).fill(0x20)
  padded.set(plain)
  const key = messageKey(chatKey, convId, { e: epoch, k: senderKeyId, iv: toB64(iv) })
  const ct = await seal(key, iv, padded, ctx)
  const env: Envelope = {
    v: 1,
    e: epoch,
    k: senderKeyId,
    iv: toB64(iv),
    ct: toB64(ct),
    s: toB64(ed25519.sign(concat(ctx, iv, ct), sender.signSecret)),
  }
  return JSON.stringify(env)
}

export function parseEnvelope(raw: string): Envelope {
  const e = JSON.parse(raw) as Envelope
  if (e.v !== 1 || !Number.isInteger(e.e) || !Number.isInteger(e.k)) throw new Error('unknown envelope')
  return e
}

export async function decryptMessage(env: Envelope, chatKey: Uint8Array, convId: number, sender: PublicIdentity): Promise<unknown> {
  return decryptWithMessageKey(env, messageKey(chatKey, convId, env), convId, sender)
}
export async function decryptWithMessageKey(env: Envelope, key: Uint8Array, convId: number, sender: PublicIdentity): Promise<unknown> {
  const ctx = context('message', convId, env.e, env.k)
  const iv = fromB64(env.iv)
  const ct = fromB64(env.ct)
  if (sender.keyId !== env.k || !ed25519.verify(fromB64(env.s), concat(ctx, iv, ct), fromB64(sender.signPub))) {
    throw new Error('invalid message signature')
  }
  return JSON.parse(dec.decode(await open(key, iv, ct, ctx)))
}

// ── Meldungen ───────────────────────────────────────────────────────────────

export async function sealReport(data: unknown, key: Uint8Array, messageId: number): Promise<string> {
  const iv = randomBytes(IV_LEN)
  return toB64(concat(iv, await seal(key, iv, enc.encode(JSON.stringify(data)), context('report-body', messageId))))
}
export async function openReport(sealed: string, key: Uint8Array, messageId: number): Promise<unknown> {
  const raw = fromB64(sealed)
  return JSON.parse(dec.decode(await open(key, raw.subarray(0, IV_LEN), raw.subarray(IV_LEN), context('report-body', messageId))))
}

// ── Bilder ──────────────────────────────────────────────────────────────────

const MAGIC = enc.encode('TWE1') // prüft der Upload (internal/media)

export async function encryptFile(data: Uint8Array): Promise<{ blob: Uint8Array; key: string }> {
  const key = randomBytes(32)
  const iv = randomBytes(IV_LEN)
  return { blob: concat(MAGIC, iv, await seal(key, iv, data, MAGIC)), key: toB64(key) }
}
export async function decryptFile(blob: Uint8Array, key: string): Promise<Uint8Array> {
  const start = MAGIC.length
  return open(fromB64(key), blob.subarray(start, start + IV_LEN), blob.subarray(start + IV_LEN), MAGIC)
}
