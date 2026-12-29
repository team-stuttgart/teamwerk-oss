// Lokaler Speicher der Chat-Verschlüsselung (IndexedDB, je Nutzer-ID getrennt):
// Schlüssel und Sitzungen des Geräts sowie der entschlüsselte Verlauf. Beides
// gibt es nur hier. Der Schutz des Geräts (Sperrcode, Festplatten-
// verschlüsselung) ist deshalb auch der Schutz des Verlaufs, wie bei anderen
// Messengern.

export interface Stored {
  u: number // Konto, dem dieser Eintrag gehört
  k: string // messageKey()
  conv: number
  sender: number
  id: number // Nachrichten-ID am Server, 0 = noch unbekannt
  f: string // Prüfwert der Fassung
  raw: string // Inhalt (JSON), genau so, wie er versendet wurde
  at: string
  // Nur beim Absender-Gerät: an wen die Nachricht ging und wer noch kein Gerät hatte.
  to?: number[]
  missing?: number[]
}
export const messageKey = (conv: number, sender: number, cid: string) => `${conv}:${sender}:${cid}`

export type Row = [name: string, value: Uint8Array | null]
export interface Batch {
  signal?: Row[]
  resetSignal?: boolean
  kv?: Record<string, unknown>
  messages?: Stored[]
  dropMessages?: string[]
}

export interface Backend {
  commit(user: number, b: Batch): Promise<void>
  signalRows(user: number): Promise<[string, Uint8Array][]>
  kv(user: number, key: string): Promise<unknown>
  message(user: number, k: string): Promise<Stored | undefined>
  byServerId(user: number, id: number): Promise<Stored[]>
  messages(user: number): Promise<Stored[]>
  wipe(user: number): Promise<void>
}

// ── IndexedDB ───────────────────────────────────────────────────────────────

const DB_NAME = 'teamwerk-chat'
const ALL = ['signal', 'kv', 'messages']
const ofUser = (user: number) => IDBKeyRange.bound([user], [user, []])

let conn: Promise<IDBDatabase> | null = null
function db(): Promise<IDBDatabase> {
  conn ??= new Promise<IDBDatabase>((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => {
      req.result.createObjectStore('signal')
      req.result.createObjectStore('kv')
      req.result.createObjectStore('messages', { keyPath: ['u', 'k'] }).createIndex('id', ['u', 'id'])
    }
    req.onsuccess = () => {
      const d = req.result
      const forget = () => { conn = null }
      d.onclose = forget
      d.onversionchange = () => { d.close(); forget() }
      resolve(d)
    }
    req.onerror = () => reject(req.error)
    req.onblocked = () => reject(new Error('blocked'))
  }).catch((e) => {
    conn = null
    throw e
  })
  return conn
}

async function tx<T>(mode: IDBTransactionMode, op: (t: IDBTransaction) => IDBRequest<T> | void): Promise<T | undefined> {
  const once = async () => {
    const d = await db()
    return new Promise<T | undefined>((resolve, reject) => {
      const t = d.transaction(ALL, mode, mode === 'readwrite' ? { durability: 'strict' } : undefined)
      const req = op(t)
      t.oncomplete = () => resolve(req ? req.result : undefined)
      t.onerror = t.onabort = () => reject(t.error ?? new Error('aborted'))
    })
  }
  try {
    return await once()
  } catch (e) {
    // Safari trennt die Verbindung, wenn die App im Hintergrund lag.
    if (!(e instanceof DOMException) || (e.name !== 'InvalidStateError' && e.name !== 'UnknownError')) throw e
    conn = null
    return once()
  }
}

const idb: Backend = {
  async commit(user, b) {
    await tx('readwrite', (t) => {
      const signal = t.objectStore('signal')
      if (b.resetSignal) signal.delete(ofUser(user))
      for (const [name, value] of b.signal ?? []) {
        if (value) signal.put(value, [user, name])
        else signal.delete([user, name])
      }
      const kv = t.objectStore('kv')
      for (const [k, v] of Object.entries(b.kv ?? {})) kv.put(v, [user, k])
      const messages = t.objectStore('messages')
      for (const k of b.dropMessages ?? []) messages.delete([user, k])
      for (const m of b.messages ?? []) messages.put(m)
    })
  },
  async signalRows(user) {
    const rows: [string, Uint8Array][] = []
    await tx('readonly', (t) => {
      const req = t.objectStore('signal').openCursor(ofUser(user))
      req.onsuccess = () => {
        const cur = req.result
        if (!cur) return
        rows.push([(cur.key as [number, string])[1], cur.value as Uint8Array])
        cur.continue()
      }
    })
    return rows
  },
  kv: (user, key) => tx('readonly', (t) => t.objectStore('kv').get([user, key])),
  message: (user, k) => tx<Stored>('readonly', (t) => t.objectStore('messages').get([user, k])),
  byServerId: async (user, id) => (await tx<Stored[]>('readonly', (t) => t.objectStore('messages').index('id').getAll([user, id]))) ?? [],
  messages: async (user) => (await tx<Stored[]>('readonly', (t) => t.objectStore('messages').getAll(ofUser(user)))) ?? [],
  async wipe(user) {
    await tx('readwrite', (t) => { for (const s of ALL) t.objectStore(s).delete(ofUser(user)) })
  },
}

// ── Arbeitsspeicher (nur Tests) ─────────────────────────────────────────────

export function memoryBackend(): Backend {
  const signal = new Map<string, Uint8Array>()
  const kv = new Map<string, unknown>()
  const msgs = new Map<string, Stored>()
  const drop = (m: Map<string, unknown>, user: number) => {
    for (const k of [...m.keys()]) if (k.startsWith(`${user}|`)) m.delete(k)
  }
  const mine = (user: number) => [...msgs.values()].filter((m) => m.u === user)
  return {
    async commit(user, b) {
      if (b.resetSignal) drop(signal, user)
      for (const [n, v] of b.signal ?? []) {
        if (v) signal.set(`${user}|${n}`, v)
        else signal.delete(`${user}|${n}`)
      }
      for (const [k, v] of Object.entries(b.kv ?? {})) kv.set(`${user}|${k}`, structuredClone(v))
      for (const k of b.dropMessages ?? []) msgs.delete(`${user}|${k}`)
      for (const m of b.messages ?? []) msgs.set(`${user}|${m.k}`, structuredClone(m))
    },
    async signalRows(user) {
      return [...signal].filter(([k]) => k.startsWith(`${user}|`)).map(([k, v]) => [k.slice(`${user}|`.length), v])
    },
    kv: async (user, key) => kv.get(`${user}|${key}`),
    message: async (user, k) => msgs.get(`${user}|${k}`),
    byServerId: async (user, id) => mine(user).filter((m) => m.id === id),
    messages: async (user) => mine(user),
    async wipe(user) {
      drop(signal, user)
      drop(kv, user)
      drop(msgs, user)
    },
  }
}

let backend: Backend = idb
export function setBackend(b: Backend) {
  backend = b
}
export const commit = (user: number, b: Batch) => backend.commit(user, b)
export const signalRows = (user: number) => backend.signalRows(user)
export const kv = async <T>(user: number, key: string) => (await backend.kv(user, key)) as T | undefined
export const message = (user: number, k: string) => backend.message(user, k)
export const byServerId = (user: number, id: number) => backend.byServerId(user, id)
export const messages = (user: number) => backend.messages(user)
export const wipe = (user: number) => backend.wipe(user)
