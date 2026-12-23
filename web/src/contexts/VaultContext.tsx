import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react'
import { api } from '../lib/api'
import {
  deriveKEK,
  decryptPrivateKey,
  keypairMatches,
  rewrapPrivateKeyForRotation,
  verifyVaultPassphrase,
} from '../lib/crypto'
import * as vaultKeyStore from '../lib/vaultKeyStore'
import { useOptionalAuth } from './AuthContext'

// Zero-Knowledge-Tresor (Modell B): hält den entschlüsselten privaten Gruppen-Schlüssel
// (RSA-OAEP) flüchtig im Browser, um Mitglieds-DEKs zu entwrappen (Lesen). Das Schreiben
// braucht den Tresor nicht — dafür genügt der öffentliche Schlüssel (siehe groupPublicKey()).
// Die Passphrase verlässt den Browser nie; nach 30 Minuten Inaktivität (und beim
// Tab-Schließen) wird der Schlüssel verworfen.
//
// Der Schlüssel liegt als NICHT-EXPORTIERBARES CryptoKey-Objekt in IndexedDB
// (`lib/vaultKeyStore`), nicht mehr als PKCS8-Base64 in `sessionStorage`: ein XSS kann ihn
// so zwar benutzen, solange die Seite offen ist, aber nicht exfiltrieren. `sessionStorage`
// trägt nur noch den Ablauf-Zeitstempel — und genau der hält die alte Semantik aufrecht:
// IndexedDB überlebt anders als `sessionStorage` das Schließen des Tabs, ein frischer Tab
// findet aber keinen gültigen Zeitstempel und verwirft den Schlüssel (fail-closed).

const LEGACY_SESSION_KEY = 'vk' // Altformat: pkcs8(GroupPriv) base64 — wird beim Mount entsorgt
const DEADLINE_KEY = 'vk_until' // Ablauf-Zeitstempel (ms) — kein Schlüsselmaterial
const INACTIVITY_MS = 30 * 60 * 1000
// Der Zeitstempel wird bei jeder Interaktion neu gesetzt (mousemove feuert ~60×/s); ein
// Schreibvorgang lohnt erst, wenn er den gespeicherten Wert spürbar verschiebt.
const DEADLINE_SLACK_MS = 10_000

interface EncryptionConfig {
  configured: boolean
  group_public_key: string
  group_private_key_enc: string
  vorstand_kdf_salt: string
  vorstand_key_check: string
}

export interface RotationPayload {
  groupPrivateKeyEnc: string
  vorstandKdfSalt: string
  vorstandKeyCheck: string
}

interface VaultContextValue {
  isUnlocked: boolean
  privateKey: CryptoKey | null
  unlock: (passphrase: string) => Promise<boolean>
  // Rotation braucht die PKCS8-Bytes und damit einen exportierbaren Schlüssel — den
  // gecachten gibt es bewusst nicht. Deshalb die aktuelle Passphrase erneut eingeben;
  // sie entschlüsselt den Privatschlüssel einmalig und exportierbar, nur für diesen Aufruf.
  rotate: (currentPassphrase: string, newPassphrase: string) => Promise<RotationPayload | null>
  lock: () => void
  // true, wenn der öffentliche Schlüssel des Servers nicht zum entsperrten
  // privaten passt (Tresor-Seite warnt; Schreiben ginge an einen fremden Schlüssel).
  publicKeyMismatch: boolean
}

const VaultContext = createContext<VaultContextValue>({
  isUnlocked: false,
  privateKey: null,
  unlock: async () => false,
  rotate: async () => null,
  lock: () => {},
  publicKeyMismatch: false,
})

// Context-Datei exportiert bewusst Provider + Hook zusammen (idiomatisches
// Muster); der Hook aus einer eigenen Datei würde alle Importeure umhängen.
// eslint-disable-next-line react-refresh/only-export-components
export function useVault() {
  return useContext(VaultContext)
}

function readDeadline(): number | null {
  const raw = sessionStorage.getItem(DEADLINE_KEY)
  if (!raw) return null
  const value = Number(raw)
  return Number.isFinite(value) ? value : null
}

export function VaultProvider({ children }: { children: React.ReactNode }) {
  const [privateKey, setPrivateKey] = useState<CryptoKey | null>(null)
  const [publicKeyMismatch, setPublicKeyMismatch] = useState(false)
  const inactivityTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  // Exakte Ablaufzeit (Uhrzeit). Der Timer allein genügt nicht: im Ruhezustand und in
  // eingefrorenen Hintergrund-Tabs steht er still.
  const deadlineRef = useRef<number | null>(null)
  // Spiegel des Schlüssel-Zustands für Event-Handler: der Klick auf „Sperren" läuft
  // nach lock() weiter zum window-Listener (resetInactivityTimer, Bubbling) — der darf
  // die gerade gelöschte Frist nicht neu setzen. React-State wäre in diesem Tick noch
  // der alte Wert, der Ref ist es nicht.
  const hasKeyRef = useRef(false)

  const lock = useCallback(() => {
    hasKeyRef.current = false
    deadlineRef.current = null
    sessionStorage.removeItem(DEADLINE_KEY)
    void vaultKeyStore.clear()
    setPrivateKey(null)
    if (inactivityTimer.current) clearTimeout(inactivityTimer.current)
  }, [])

  // Sperrt, wenn die Frist nach Uhrzeit schon vorbei ist; true = gesperrt.
  const lockIfExpired = useCallback((): boolean => {
    if (deadlineRef.current === null || Date.now() < deadlineRef.current) return false
    lock()
    return true
  }, [lock])

  const resetInactivityTimer = useCallback(() => {
    if (!hasKeyRef.current) return
    // Erste Interaktion nach dem Aufwachen: sperren, nicht die Frist verlängern.
    if (lockIfExpired()) return
    if (inactivityTimer.current) clearTimeout(inactivityTimer.current)
    const deadline = Date.now() + INACTIVITY_MS
    deadlineRef.current = deadline
    const stored = readDeadline()
    if (stored === null || deadline - stored > DEADLINE_SLACK_MS) {
      sessionStorage.setItem(DEADLINE_KEY, String(deadline))
    }
    inactivityTimer.current = setTimeout(lock, INACTIVITY_MS)
  }, [lock, lockIfExpired])

  // Abmelden oder Identitätswechsel (anderer Login, Impersonation) sperrt den
  // Tresor. Der Provider bleibt über Logout und Login hinweg gemountet; ohne
  // diese Sperre übernähme der nächste Nutzer im selben Tab einen entsperrten
  // Tresor samt Schlüssel in IndexedDB.
  const auth = useOptionalAuth()
  const authLoading = auth?.loading ?? true
  const authUserId = auth?.user?.id ?? null
  const lastUserId = useRef<number | null | undefined>(undefined)
  useEffect(() => {
    if (authLoading) return
    const id = authUserId
    if (id === null || (lastUserId.current !== undefined && lastUserId.current !== id)) {
      lock()
    }
    lastUserId.current = id
  }, [authUserId, authLoading, lock])

  // Schlüssel beim Mount aus IndexedDB wiederherstellen (Navigation/Reload) — aber nur,
  // solange der Zeitstempel dieser Sitzung noch gilt. Fehlt er (neuer Tab) oder ist er
  // abgelaufen, wird der Schlüssel verworfen statt wiederbelebt.
  useEffect(() => {
    let cancelled = false
    sessionStorage.removeItem(LEGACY_SESSION_KEY) // Altformat (exportierbares PKCS8) entsorgen
    const deadline = readDeadline()
    if (deadline === null || Date.now() >= deadline) {
      sessionStorage.removeItem(DEADLINE_KEY)
      void vaultKeyStore.clear()
      return
    }
    vaultKeyStore
      .get()
      .then(key => {
        if (cancelled || !key) return
        hasKeyRef.current = true
        setPrivateKey(key)
        resetInactivityTimer()
      })
      .catch(() => lock())
    return () => {
      cancelled = true
    }
  }, [lock, resetInactivityTimer])

  // Inaktivitäts-Timer bei Interaktion zurücksetzen, solange der Tresor offen ist.
  useEffect(() => {
    if (!privateKey) return
    const events = ['mousemove', 'keydown', 'click', 'touchstart']
    events.forEach(e => window.addEventListener(e, resetInactivityTimer, { passive: true }))
    // Aufwachen/Zurückkehren sperrt sofort, ohne auf eine Interaktion zu warten.
    document.addEventListener('visibilitychange', lockIfExpired)
    window.addEventListener('focus', lockIfExpired)
    window.addEventListener('pageshow', lockIfExpired)
    return () => {
      events.forEach(e => window.removeEventListener(e, resetInactivityTimer))
      document.removeEventListener('visibilitychange', lockIfExpired)
      window.removeEventListener('focus', lockIfExpired)
      window.removeEventListener('pageshow', lockIfExpired)
    }
  }, [privateKey, resetInactivityTimer, lockIfExpired])

  const unlock = useCallback(
    async (passphrase: string): Promise<boolean> => {
      try {
        const { data } = await api.get<EncryptionConfig>('/admin/encryption-config')
        if (!data.configured) return false
        const ok = await verifyVaultPassphrase(passphrase, data.vorstand_kdf_salt, data.vorstand_key_check)
        if (!ok) return false
        const kek = await deriveKEK(passphrase, data.vorstand_kdf_salt)
        // extractable=false (Default): der gecachte Schlüssel ist nicht auslesbar.
        const priv = await decryptPrivateKey(data.group_private_key_enc, kek)
        setPublicKeyMismatch(!(await keypairMatches(data.group_public_key, priv)))
        // Ohne IndexedDB (Private Mode) ein No-op: der Schlüssel lebt dann nur im
        // React-State, ein Reload sperrt den Tresor. Kein Sicherheitsverlust.
        await vaultKeyStore.put(priv)
        hasKeyRef.current = true
        deadlineRef.current = null // neue Frist, auch wenn die alte schon abgelaufen ist
        setPrivateKey(priv)
        resetInactivityTimer()
        return true
      } catch {
        return false
      }
    },
    [resetInactivityTimer],
  )

  const rotate = useCallback(
    async (currentPassphrase: string, newPassphrase: string): Promise<RotationPayload | null> => {
      try {
        const { data } = await api.get<EncryptionConfig>('/admin/encryption-config')
        if (!data.configured) return null
        const ok = await verifyVaultPassphrase(
          currentPassphrase,
          data.vorstand_kdf_salt,
          data.vorstand_key_check,
        )
        if (!ok) return null
        const kek = await deriveKEK(currentPassphrase, data.vorstand_kdf_salt)
        // Nur hier exportierbar: `rewrapPrivateKeyForRotation` schreibt die PKCS8-Bytes
        // unter der neuen Passphrase neu heraus. Der Schlüssel bleibt lokal und wird nach
        // dem Aufruf verworfen — gecacht wird weiterhin nur die nicht-exportierbare Variante.
        const priv = await decryptPrivateKey(data.group_private_key_enc, kek, { extractable: true })
        return await rewrapPrivateKeyForRotation(priv, newPassphrase)
      } catch {
        return null
      }
    },
    [],
  )

  return (
    <VaultContext.Provider value={{ isUnlocked: !!privateKey, privateKey, unlock, rotate, lock, publicKeyMismatch }}>
      {children}
    </VaultContext.Provider>
  )
}
