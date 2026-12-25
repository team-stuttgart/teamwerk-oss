// Lokaler Speicher der Chat-Verschlüsselung (IndexedDB, je Nutzer-ID getrennt).
//
// Das Konto-Geheimnis liegt mit einem nicht exportierbaren AES-Schlüssel
// verschlüsselt: die Browser-Datenbank allein genügt dann nicht. Gegen ein
// Skript in der laufenden Seite hilft das nicht. Ohne IndexedDB (privater Modus)
// bleibt alles im Arbeitsspeicher; nach dem Neuladen hilft der
// Wiederherstellungscode.
import { fromB64, toB64, randomBytes } from './crypto'

const DB_NAME = 'teamwerk-chat-keys'
const STORE = 'kv'

export interface Pin {
  fingerprint: string
  verified: boolean
  // Alle bisher bestätigten Schlüssel der Person, für ältere Nachrichten.
  known: string[]
  // Wechsel, den die Person an diesem Gerät noch nicht angesehen hat.
  changed?: boolean
}
// Was dieses Gerät über einen Chat weiß, unabhängig von der Server-Antwort.
export interface ConvRecord {
  maxEpoch: number
  members: number[] // laut Server beim letzten Senden
  epochMembers?: number[] // für wen maxEpoch galt
  added?: string[] // neu Dazugekommene, noch nicht angesehen
  firstEnc?: number // älteste verschlüsselte Nachricht
  direct?: number // Gegenüber im Einzelchat
}
interface StoredSecret {
  key: CryptoKey
  iv: string
  ct: string
}

const memory = new Map<string, unknown>()

function openDB(): Promise<IDBDatabase | null> {
  return new Promise((resolve) => {
    try {
      if (typeof indexedDB === 'undefined' || indexedDB === null) return resolve(null)
      const req = indexedDB.open(DB_NAME, 1)
      req.onupgradeneeded = () => req.result.createObjectStore(STORE)
      req.onsuccess = () => resolve(req.result)
      req.onerror = () => resolve(null)
      req.onblocked = () => resolve(null)
    } catch {
      resolve(null)
    }
  })
}

async function run<T>(mode: IDBTransactionMode, op: (s: IDBObjectStore) => IDBRequest): Promise<T | undefined> {
  const db = await openDB()
  if (!db) return undefined
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE, mode)
      const req = op(tx.objectStore(STORE))
      tx.oncomplete = () => {
        db.close()
        resolve(req.result as T)
      }
      tx.onerror = tx.onabort = () => {
        db.close()
        resolve(undefined)
      }
    } catch {
      db.close()
      resolve(undefined)
    }
  })
}

async function get<T>(key: string): Promise<T | undefined> {
  return (await run<T>('readonly', (s) => s.get(key))) ?? (memory.get(key) as T | undefined)
}
async function set(key: string, value: unknown): Promise<void> {
  memory.set(key, value)
  await run('readwrite', (s) => s.put(value, key))
}

export async function saveSecret(userId: number, secret: Uint8Array): Promise<void> {
  const key = await crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt'])
  const iv = randomBytes(12)
  const ct = await crypto.subtle.encrypt({ name: 'AES-GCM', iv: iv as unknown as BufferSource }, key, secret as unknown as BufferSource)
  await set(`secret:${userId}`, { key, iv: toB64(iv), ct: toB64(new Uint8Array(ct)) } satisfies StoredSecret)
  // Bitte um dauerhaften Speicher; ob der Browser zusagt, ist seine Sache.
  void navigator.storage?.persist?.().catch(() => false)
}
export async function loadSecret(userId: number): Promise<Uint8Array | null> {
  const s = await get<StoredSecret>(`secret:${userId}`)
  if (!s) return null
  try {
    const iv = fromB64(s.iv) as unknown as BufferSource
    return new Uint8Array(await crypto.subtle.decrypt({ name: 'AES-GCM', iv }, s.key, fromB64(s.ct) as unknown as BufferSource))
  } catch {
    return null
  }
}

export const loadPin = (me: number, other: number) => get<Pin>(`pin:${me}:${other}`)
export const savePin = (me: number, other: number, pin: Pin) => set(`pin:${me}:${other}`, pin)

export const loadConv = (me: number, conv: number) => get<ConvRecord>(`conv:${me}:${conv}`)
export const saveConv = (me: number, conv: number, r: ConvRecord) => set(`conv:${me}:${conv}`, r)
