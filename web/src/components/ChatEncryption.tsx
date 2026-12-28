import { lazy, ReactNode, Suspense, useCallback, useEffect, useId, useRef, useState } from 'react'
import { AlertTriangle, ChevronLeft, ChevronRight, Copy, Lock, ScanLine, ShieldCheck, X } from 'lucide-react'
import { useChatEvents } from '../hooks/useChatEvents'
import { useChatE2ee } from '../hooks/useChatE2ee'
import {
  acceptDowngrade,
  compareScan,
  memberSecurity,
  encryptionMessage,
  prepareIdentity,
  prepareNewCode,
  qrText,
  setVerified,
  unlock,
  verifiedCount,
  type MemberSecurity,
  type ScanResult,
} from '../lib/chatE2ee/session'
import { errorMessage } from '../lib/errors'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, INPUT, LABEL, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE } from '../lib/typography'
import { useDialogA11y } from '../lib/useDialogA11y'
import { useEscapeKey } from '../lib/useEscapeKey'

// Eigene Chunks: die QR-Bibliothek lädt erst, wenn jemand wirklich prüft.
const ChatQrCode = lazy(() => import('./ChatQrCode'))
const ChatQrScanner = lazy(() => import('./ChatQrScanner'))

function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const titleId = useId()
  const ref = useRef<HTMLDivElement>(null)
  useEscapeKey(onClose)
  useDialogA11y(ref, true)
  return (
    <div className="fixed inset-0 z-50 bg-brand-ink/40 flex items-center justify-center p-4">
      <div
        ref={ref}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto space-y-4`}
      >
        <div className="flex items-center justify-between">
          <h2 id={titleId} className={MODAL_TITLE}>{title}</h2>
          <button type="button" onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text">
            <X className="w-5 h-5" />
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}

function ErrorBox({ text }: { text: string }) {
  if (!text) return null
  return (
    <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
      {text}
    </p>
  )
}

const SETUP_TEXT = {
  setup: { title: 'Verschlüsselung einrichten', action: 'Einrichten' },
  replace: { title: 'Neuen Schlüssel anlegen', action: 'Schlüssel ersetzen' },
  renew: { title: 'Neuer Wiederherstellungscode', action: 'Code übernehmen' },
}

// Zeigt einen Wiederherstellungscode; erst nach Bestätigung wird er wirksam.
function SetupDialog({ kind, onClose }: { kind: keyof typeof SETUP_TEXT; onClose: () => void }) {
  const replace = kind === 'replace'
  const [draft] = useState(() => {
    if (kind === 'renew') return prepareNewCode()
    const d = prepareIdentity()
    return { code: d.code, commit: () => d.commit(replace) }
  })
  const [noted, setNoted] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const save = async () => {
    setBusy(true)
    setError('')
    try {
      await draft.commit()
      onClose()
    } catch (e) {
      setError(encryptionMessage(e) ?? errorMessage(e, 'Das Speichern ist fehlgeschlagen'))
      setBusy(false)
    }
  }
  return (
    <Dialog title={SETUP_TEXT[kind].title} onClose={onClose}>
      {replace && (
        <ErrorBox text="Deine bisherigen verschlüsselten Nachrichten kannst du danach nicht mehr lesen. Deine Kontakte sehen, dass sich dein Schlüssel geändert hat." />
      )}
      {kind === 'renew' && (
        <p className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
          Der neue Code ersetzt den bisherigen. Deine Nachrichten und angemeldeten Geräte bleiben, wie sie sind.
        </p>
      )}
      <p className="text-sm text-brand-text">
        Das ist dein Wiederherstellungscode. Du brauchst ihn auf jedem neuen Gerät. Bewahre ihn sicher auf,
        zum Beispiel in einem Passwortmanager. Weder der Verein noch der Server kennt ihn.
      </p>
      <p data-testid="recovery-code" className="p-3 bg-brand-surface-card border border-brand-border-subtle rounded-lg font-mono text-sm text-brand-text break-words select-all">
        {draft.code}
      </p>
      <button type="button" className={`${BTN_SMALL} inline-flex items-center gap-1`} onClick={() => void navigator.clipboard?.writeText(draft.code).catch(() => {})}>
        <Copy className="w-4 h-4" /> Code kopieren
      </button>
      <label className="flex items-start gap-2 text-sm text-brand-text">
        <input type="checkbox" className="mt-0.5" checked={noted} onChange={(e) => setNoted(e.target.checked)} />
        Ich habe den Code gespeichert.
      </label>
      <ErrorBox text={error} />
      <div className="flex gap-2 justify-end">
        <button type="button" className={BTN_SECONDARY} onClick={onClose}>Abbrechen</button>
        <button type="button" className={replace ? BTN_DANGER : BTN_PRIMARY} disabled={!noted || busy} onClick={() => void save()}>
          {SETUP_TEXT[kind].action}
        </button>
      </div>
    </Dialog>
  )
}

function UnlockDialog({ onClose, onLost }: { onClose: () => void; onLost: () => void }) {
  const id = useId()
  const [code, setCode] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const submit = async () => {
    setBusy(true)
    setError('')
    try {
      await unlock(code)
      onClose()
    } catch {
      setError('Der Code stimmt nicht. Bitte prüfe deine Eingabe.')
      setBusy(false)
    }
  }
  return (
    <Dialog title="Nachrichten entsperren" onClose={onClose}>
      <form className="space-y-4" onSubmit={(e) => { e.preventDefault(); void submit() }}>
        <div>
          <label htmlFor={id} className={LABEL}>Wiederherstellungscode</label>
          <input id={id} className={INPUT} value={code} onChange={(e) => setCode(e.target.value)} autoComplete="off" autoCapitalize="characters" spellCheck={false} />
        </div>
        <ErrorBox text={error} />
        <div className="flex gap-2 justify-end">
          <button type="button" className={BTN_SECONDARY} onClick={onLost}>Code verloren</button>
          <button type="submit" className={BTN_PRIMARY} disabled={!code.trim() || busy}>Entsperren</button>
        </div>
      </form>
    </Dialog>
  )
}

/** Hinweis über den Chats, solange dieses Gerät nicht verschlüsselt lesen und schreiben kann. */
export function ChatEncryptionBanner() {
  const { status, downgraded } = useChatE2ee()
  const [dialog, setDialog] = useState<'setup' | 'replace' | 'unlock' | null>(null)
  const close = () => setDialog(null)
  return (
    <>
      {downgraded && (
        <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger flex flex-wrap items-center gap-3">
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">
            Der Server meldet, dass die Verschlüsselung abgeschaltet ist. Neue Nachrichten wären für ihn lesbar.
          </span>
          <button type="button" className={BTN_SMALL} onClick={acceptDowngrade}>Trotzdem schreiben</button>
        </div>
      )}
      {(status === 'setup' || status === 'locked') && (
        <div className="mb-4 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text flex flex-wrap items-center gap-3">
          <Lock className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">
            {status === 'setup'
              ? 'Richte die Ende-zu-Ende-Verschlüsselung ein, um verschlüsselte Nachrichten zu lesen und zu schreiben.'
              : 'Auf diesem Gerät fehlt dein Schlüssel. Gib deinen Wiederherstellungscode ein.'}
          </span>
          <button type="button" className={BTN_SMALL} onClick={() => setDialog(status === 'setup' ? 'setup' : 'unlock')}>
            {status === 'setup' ? 'Verschlüsselung einrichten' : 'Code eingeben'}
          </button>
        </div>
      )}
      {dialog === 'unlock' && <UnlockDialog onClose={close} onLost={() => setDialog('replace')} />}
      {(dialog === 'setup' || dialog === 'replace') && <SetupDialog kind={dialog} onClose={close} />}
    </>
  )
}

/** Schloss im Chat-Kopf: zeigt, ob die Mitglieder geprüft sind, und öffnet die Prüfung. */
export function ChatSecurityButton({ convId, isGroup, open, onClick }: { convId: number; isGroup: boolean; open: boolean; onClick: () => void }) {
  const [count, setCount] = useState<{ verified: number; total: number } | null>(null)
  const latest = useRef(0)
  const refresh = useCallback((reload: boolean) => {
    const run = ++latest.current
    verifiedCount(convId, reload)
      .then((n) => { if (run === latest.current) setCount(n) })
      // Unbekannt ist nicht geprüft: lieber keine Aussage als eine veraltete.
      .catch(() => { if (run === latest.current) setCount(null) })
  }, [convId])
  // `open` als Auslöser: nach dem Schließen der Prüfung neu zählen.
  useEffect(() => refresh(false), [refresh, open])
  useChatEvents((event) => {
    if (event === `chat:epoch:${convId}` || event.startsWith('chat:keys-changed')) refresh(true)
  })
  const all = count !== null && count.total > 0 && count.verified === count.total
  const label = count === null
    ? ''
    : all ? 'Geprüft' : isGroup && count.verified > 0 ? `${count.verified} von ${count.total} geprüft` : 'Nicht geprüft'
  const Icon = all ? ShieldCheck : Lock
  return (
    <button
      type="button"
      onClick={onClick}
      className="text-xs text-brand-text-muted hover:text-brand-text shrink-0 inline-flex items-center gap-1"
      aria-label={`${label ? `${label}. ` : ''}Ende-zu-Ende-verschlüsselt: Sicherheitsnummern anzeigen`}
    >
      <Icon className="w-3.5 h-3.5" />
      {label}
    </button>
  )
}

const SCAN_TEXT: Record<Exclude<ScanResult, 'match'>, (name: string) => string> = {
  mismatch: () =>
    'Die Codes stimmen nicht überein. Schreibt nichts Vertrauliches in diesen Chat. Öffnet beide den Chat neu und scannt noch einmal. Bleibt es dabei, liest möglicherweise jemand mit: Meldet es dem Verein.',
  other: (name) => `Dieser Code gehört zu einem anderen Chat-Partner. ${name} muss auf dem eigenen Gerät die Prüfung mit dir öffnen.`,
  foreign: () => 'Das ist kein Sicherheitscode aus dem Chat.',
}

// Eine Person prüfen: QR-Code zeigen, den des Gegenübers scannen oder Ziffern vergleichen.
function VerifyPerson({ member: m, onVerified }: { member: MemberSecurity; onVerified: (v: boolean) => Promise<void> }) {
  const [scanning, setScanning] = useState(false)
  const [result, setResult] = useState<ScanResult | null>(null)
  const [error, setError] = useState('')
  const mark = async (v: boolean) => {
    setError('')
    try {
      await onVerified(v)
    } catch (e) {
      setError(errorMessage(e, 'Prüfung konnte nicht gespeichert werden'))
    }
  }
  const scanned = async (text: string) => {
    const r = compareScan(m, text)
    setScanning(false)
    if (r === 'match') await mark(true)
    setResult(r)
  }
  if (!m.hasKey) {
    return <p className="text-sm text-brand-text-muted">{m.name} hat noch keinen Schlüssel. Neue Nachrichten werden nachgereicht.</p>
  }
  if (scanning) {
    return (
      <div className="space-y-3">
        <p className="text-sm text-brand-text">Halte die Kamera auf den Code, den {m.name} im gemeinsamen Chat unter dem Schloss sieht.</p>
        <Suspense fallback={<p className="text-sm text-brand-text-muted">Kamera wird geöffnet…</p>}>
          <ChatQrScanner onResult={(text) => void scanned(text)} />
        </Suspense>
        <button type="button" className={BTN_SECONDARY} onClick={() => setScanning(false)}>Abbrechen</button>
      </div>
    )
  }
  return (
    <div className="space-y-4">
      {/* Bei abweichenden Codes steht hier nichts: ein früheres „Geprüft" widerspräche der Warnung. */}
      {result !== 'mismatch' && (
        <p className="flex items-center gap-2 text-sm font-medium text-brand-text">
          {m.verified ? <ShieldCheck className="w-4 h-4" /> : <Lock className="w-4 h-4" />}
          {m.name}: {m.verified ? 'Geprüft' : 'Nicht geprüft'}
        </p>
      )}
      {m.changed && !m.verified && <ErrorBox text="Der Schlüssel dieser Person hat sich geändert. Bitte neu vergleichen." />}
      {result === 'match' && m.verified && (
        <p role="status" className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
          Die Codes stimmen überein. {m.name} ist auf diesem Gerät geprüft. Lass {m.name} jetzt auch deinen Code scannen.
        </p>
      )}
      {result && result !== 'match' && <ErrorBox text={SCAN_TEXT[result](m.name)} />}
      <ErrorBox text={error} />
      <Suspense fallback={<div className="mx-auto w-full max-w-56 aspect-square" />}>
        <ChatQrCode text={qrText(m)} />
      </Suspense>
      <button
        type="button"
        className={`${BTN_PRIMARY} w-full inline-flex items-center justify-center gap-2`}
        onClick={() => { setResult(null); setScanning(true) }}
      >
        <ScanLine className="w-4 h-4" />
        Code scannen
      </button>
      <div className="space-y-2">
        <p className="text-sm text-brand-text">Nicht am selben Ort? Lest euch die Ziffern am Telefon vor. Sie müssen auf beiden Geräten gleich sein.</p>
        <p className="grid grid-cols-4 gap-x-3 gap-y-1 text-center font-mono text-sm text-brand-text" data-testid={`safety-${m.userId}`}>
          {m.safetyNumber.split(' ').map((g, i) => <span key={i}>{g}</span>)}
        </p>
        <button type="button" className={BTN_SMALL} onClick={() => { setResult(null); void mark(!m.verified) }}>
          {m.verified ? 'Prüfung aufheben' : 'Als geprüft markieren'}
        </button>
      </div>
    </div>
  )
}

/** Prüfung der Mitglieder eines Chats; im Einzelchat direkt, in Gruppen über eine Liste. */
export function ChatSecurityModal({ convId, onClose }: { convId: number; onClose: () => void }) {
  const [members, setMembers] = useState<MemberSecurity[] | null>(null)
  const [chosen, setChosen] = useState<number | null>(null)
  const [renew, setRenew] = useState(false)
  const [error, setError] = useState('')
  useEffect(() => {
    let alive = true
    memberSecurity(convId)
      .then((m) => { if (alive) setMembers(m) })
      .catch((e) => { if (alive) setError(errorMessage(e, 'Schlüssel konnten nicht geladen werden')) })
    return () => { alive = false }
  }, [convId])
  const mark = async (m: MemberSecurity, verified: boolean) => {
    await setVerified(m, verified)
    setMembers(await memberSecurity(convId))
  }
  if (renew) return <SetupDialog kind="renew" onClose={() => setRenew(false)} />
  const single = members?.length === 1
  const person = single ? members[0] : members?.find((m) => m.userId === chosen)
  return (
    <Dialog title="Verschlüsselung" onClose={onClose}>
      {!single && person && (
        <button type="button" className="inline-flex items-center gap-1 text-sm text-brand-text-muted hover:text-brand-text" onClick={() => setChosen(null)}>
          <ChevronLeft className="w-4 h-4" />
          Alle Mitglieder
        </button>
      )}
      <p className="text-sm text-brand-text">
        Neue Nachrichten in diesem Chat sind Ende-zu-Ende-verschlüsselt.{' '}
        {person ? `Scanne den Code von ${person.name}: Stimmt er überein, liest niemand dazwischen mit.` : 'Tippe auf eine Person, um sie zu prüfen.'}
      </p>
      <ErrorBox text={error} />
      {person && <VerifyPerson key={person.userId} member={person} onVerified={(v) => mark(person, v)} />}
      {!person && members && (
        <ul className="border border-brand-border-subtle rounded-lg divide-y divide-brand-border-subtle">
          {members.map((m) => (
            <li key={m.userId}>
              <button
                type="button"
                onClick={() => setChosen(m.userId)}
                className="w-full flex items-center gap-2 px-3 py-2.5 text-left text-sm text-brand-text hover:bg-brand-table-select"
              >
                <span className="flex-1 min-w-0 truncate">{m.name}</span>
                <span className={`shrink-0 inline-flex items-center gap-1 text-xs ${m.changed && !m.verified ? 'text-brand-danger' : 'text-brand-text-muted'}`}>
                  {m.verified && <ShieldCheck className="w-4 h-4" />}
                  {m.verified ? 'Geprüft' : !m.hasKey ? 'Kein Schlüssel' : m.changed ? 'Neuer Schlüssel' : 'Nicht geprüft'}
                </span>
                <ChevronRight className="w-4 h-4 shrink-0 text-brand-text-subtle" />
              </button>
            </li>
          ))}
        </ul>
      )}
      {(single || !person) && (
        <div className="pt-4 border-t border-brand-border-subtle space-y-2">
          <p className="text-sm text-brand-text">
            Wiederherstellungscode verlegt? Auf diesem Gerät kannst du einen neuen erstellen, ohne Nachrichten zu verlieren.
          </p>
          <button type="button" className={BTN_SMALL} onClick={() => setRenew(true)}>Neuen Wiederherstellungscode erstellen</button>
        </div>
      )}
    </Dialog>
  )
}
