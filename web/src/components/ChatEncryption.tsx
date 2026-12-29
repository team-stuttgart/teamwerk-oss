import { lazy, ReactNode, Suspense, useEffect, useEffectEvent, useId, useRef, useState } from 'react'
import { AlertTriangle, ChevronLeft, ChevronRight, Lock, ScanLine, ShieldCheck, Smartphone, X } from 'lucide-react'
import { useChatE2ee } from '../hooks/useChatE2ee'
import {
  acceptDowngrade,
  compareScan,
  confirmDevice,
  encryptionMessage,
  joinHistory,
  memberSecurity,
  offerHistory,
  ownDevices,
  qrText,
  rejoin,
  removeDevice,
  setVerified,
  type MemberSecurity,
  type OwnDevice,
  type ScanResult,
} from '../lib/chatE2ee/session'
import { errorMessage } from '../lib/errors'
import { relativeTime } from '../lib/relativeTime'
import { BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, BTN_SMALL_DANGER, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE, SUBSECTION_TITLE } from '../lib/typography'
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

/** Hinweise über den Chats: neues eigenes Gerät, abgemeldetes Gerät, Verschlüsselung aus. */
export function ChatEncryptionBanner() {
  const { status, mode, downgraded, newDevices } = useChatE2ee()
  const [removed, setRemoved] = useState(false)
  const [error, setError] = useState('')
  const act = (fn: () => Promise<void>) => {
    setError('')
    fn().catch((e) => setError(errorMessage(e, 'Das hat nicht geklappt. Bitte noch einmal versuchen.')))
  }
  const box = 'mb-4 p-3 rounded-lg text-sm flex flex-wrap items-center gap-3 border'
  const info = `${box} bg-brand-info/10 border-brand-info/30 text-brand-text`
  const danger = `${box} bg-brand-danger-light border-brand-danger/30 text-brand-danger`
  return (
    <>
      {downgraded && (
        <div className={danger}>
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">
            Der Server meldet, dass die Verschlüsselung abgeschaltet ist. Neue Nachrichten wären für ihn lesbar.
          </span>
          <button type="button" className={BTN_SMALL} onClick={acceptDowngrade}>Trotzdem schreiben</button>
        </div>
      )}
      {status === 'removed' && (
        <div className={info}>
          <Lock className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">Dieses Gerät ist für verschlüsselte Chats abgemeldet.</span>
          <button type="button" className={BTN_SMALL} onClick={() => act(rejoin)}>Wieder anmelden</button>
        </div>
      )}
      {status === 'unavailable' && mode === 'on' && (
        <div className={info}>
          <Lock className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">
            Verschlüsselte Nachrichten sind in dieser Ansicht nicht verfügbar. Im privaten Modus oder ohne Speicherplatz kann der Browser sie nicht aufbewahren.
          </span>
        </div>
      )}
      {newDevices.map((d) => (
        <div key={d.id} className={info}>
          <Smartphone className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">Neues Gerät in deinem Konto: {d.label}. Warst du das?</span>
          <button type="button" className={BTN_SMALL} onClick={() => act(() => confirmDevice(d.id))}>Ja, das war ich</button>
          <button type="button" className={BTN_SMALL_DANGER} onClick={() => act(async () => { await removeDevice(d.id); setRemoved(true) })}>
            Nein, abmelden
          </button>
        </div>
      ))}
      {removed && (
        <div className={danger}>
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span className="flex-1 min-w-48">Das Gerät ist abgemeldet. Ändere jetzt dein Passwort: Jemand kennt es vermutlich.</span>
          <button type="button" className={BTN_SMALL} onClick={() => setRemoved(false)}>Verstanden</button>
        </div>
      )}
      {error && <div className="mb-4"><ErrorBox text={error} /></div>}
    </>
  )
}

/** Steht für alle Nachrichten, die nur auf den bisherigen Geräten liegen. */
export function EncryptionGap({ onTransfer }: { onTransfer: () => void }) {
  return (
    <div className="self-center my-1 max-w-sm text-center text-xs text-brand-text-muted space-y-2">
      <p>Frühere Nachrichten sind auf deinen bisherigen Geräten. Hier siehst du alles ab jetzt.</p>
      <button type="button" className={BTN_SMALL} onClick={onTransfer}>Nachrichten übertragen</button>
    </div>
  )
}

/** Schloss im Chat-Kopf. Bewusst ohne Aufforderung: Zu tun ist nichts. */
export function ChatSecurityButton({ onClick }: { onClick: () => void }) {
  return (
    <button type="button" onClick={onClick} className="shrink-0 text-brand-text-muted hover:text-brand-text" aria-label="Ende-zu-Ende-verschlüsselt: Details">
      <Lock className="w-3.5 h-3.5" />
    </button>
  )
}

/** Verlauf zwischen zwei eigenen Geräten abgleichen: eines zeigt den Code, das andere scannt ihn. */
export function ChatTransferModal({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const [code, setCode] = useState('')
  const [phase, setPhase] = useState<'show' | 'scan' | 'busy' | 'done'>('show')
  const [count, setCount] = useState(0)
  const [error, setError] = useState('')
  const finished = useEffectEvent((n: number) => {
    setCount(n)
    setPhase('done')
    onDone()
  })
  const failed = useEffectEvent((e: unknown) => {
    setError(encryptionMessage(e) ?? errorMessage(e, 'Die Übertragung ist fehlgeschlagen'))
    setPhase('scan')
  })
  useEffect(() => {
    if (phase !== 'show') return
    let alive = true
    const t = offerHistory()
    // eslint-disable-next-line react-hooks/set-state-in-effect -- Code gehört zur laufenden Übertragung
    setCode(t.code)
    t.done.then((n) => { if (alive) finished(n) }, (e) => { if (alive) failed(e) })
    return () => {
      alive = false
      t.cancel()
    }
  }, [phase])
  const scanned = async (text: string) => {
    setPhase('busy')
    try {
      const n = await joinHistory(text)
      setCount(n)
      setPhase('done')
      onDone()
    } catch (e) {
      setError(encryptionMessage(e) ?? errorMessage(e, 'Die Übertragung ist fehlgeschlagen'))
      setPhase('scan')
    }
  }
  return (
    <Dialog title="Nachrichten übertragen" onClose={onClose}>
      <ErrorBox text={error} />
      {phase === 'show' && (
        <>
          <ol className="text-sm text-brand-text list-decimal pl-5 space-y-1">
            <li>Öffne diese App auf deinem anderen Gerät.</li>
            <li>Tippe dort in einem Chat auf das Schloss und dann auf „Nachrichten übertragen".</li>
            <li>Scanne mit einem der beiden Geräte den Code des anderen.</li>
          </ol>
          <Suspense fallback={<div className="mx-auto w-full max-w-56 aspect-square" />}>
            {code && <ChatQrCode text={code} label="QR-Code zum Übertragen der Nachrichten" />}
          </Suspense>
          <p className="text-xs text-brand-text-muted">Zeige den Code niemandem: Er gibt deine Nachrichten frei.</p>
          <button type="button" className={`${BTN_PRIMARY} w-full inline-flex items-center justify-center gap-2`} onClick={() => { setError(''); setPhase('scan') }}>
            <ScanLine className="w-4 h-4" />
            Code scannen
          </button>
        </>
      )}
      {phase === 'scan' && (
        <div className="space-y-3">
          <p className="text-sm text-brand-text">Halte die Kamera auf den Code deines anderen Geräts.</p>
          <Suspense fallback={<p className="text-sm text-brand-text-muted">Kamera wird geöffnet…</p>}>
            <ChatQrScanner onResult={(text) => { setError(''); void scanned(text) }} />
          </Suspense>
          <button type="button" className={BTN_SECONDARY} onClick={() => { setError(''); setPhase('show') }}>Code zeigen</button>
        </div>
      )}
      {phase === 'busy' && <p role="status" className="text-sm text-brand-text">Nachrichten werden übertragen… Lass beide Geräte geöffnet.</p>}
      {phase === 'done' && (
        <>
          <p role="status" className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            {count === 0 ? 'Fertig. Auf diesem Gerät war schon alles vorhanden.' : `Fertig. ${count} ${count === 1 ? 'Nachricht' : 'Nachrichten'} übernommen.`}
          </p>
          <div className="flex justify-end">
            <button type="button" className={BTN_PRIMARY} onClick={onClose}>Schließen</button>
          </div>
        </>
      )}
    </Dialog>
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
    return <p className="text-sm text-brand-text-muted">{m.name} hat die App seit der Umstellung noch nicht geöffnet. Neue Nachrichten werden nachgereicht.</p>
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
      {m.changed && !m.verified && <p className="text-sm text-brand-text">{m.name} nutzt ein neues Gerät. Für die Prüfung bitte noch einmal vergleichen.</p>}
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

function MyDevices({ onTransfer }: { onTransfer: () => void }) {
  const { deviceId } = useChatE2ee()
  const [devices, setDevices] = useState<OwnDevice[] | null>(null)
  const [asking, setAsking] = useState<number | null>(null)
  const [error, setError] = useState('')
  useEffect(() => {
    let alive = true
    ownDevices()
      .then((d) => { if (alive) setDevices(d) })
      .catch((e) => { if (alive) setError(errorMessage(e, 'Deine Geräte konnten nicht geladen werden')) })
    return () => { alive = false }
  }, [])
  const remove = async (id: number) => {
    try {
      await removeDevice(id)
      setDevices((d) => d?.filter((x) => x.id !== id) ?? null)
      setAsking(null)
    } catch (e) {
      setError(errorMessage(e, 'Das Gerät konnte nicht abgemeldet werden'))
    }
  }
  return (
    <section className="space-y-2">
      <h3 className={SUBSECTION_TITLE}>Deine Geräte</h3>
      <ErrorBox text={error} />
      <ul className="border border-brand-border-subtle rounded-lg divide-y divide-brand-border-subtle">
        {devices?.map((d) => (
          <li key={d.id} className="px-3 py-2.5 space-y-2">
            <div className="flex items-center gap-2 text-sm text-brand-text">
              <span className="flex-1 min-w-0">
                {d.label}
                <span className="block text-xs text-brand-text-muted">
                  {d.id === deviceId ? 'Dieses Gerät' : `Zuletzt benutzt ${relativeTime(d.lastSeenAt)}`}
                </span>
              </span>
              {asking !== d.id && <button type="button" className={BTN_SMALL} aria-label={`${d.label} abmelden`} onClick={() => setAsking(d.id)}>Abmelden</button>}
            </div>
            {asking === d.id && (
              <div className="space-y-2">
                <p className="text-sm text-brand-text">Die Nachrichten werden von diesem Gerät gelöscht. Auf deinen anderen Geräten bleiben sie.</p>
                <div className="flex gap-2">
                  <button type="button" className={BTN_SMALL_DANGER} onClick={() => void remove(d.id)}>Löschen und abmelden</button>
                  <button type="button" className={BTN_SMALL} onClick={() => setAsking(null)}>Abbrechen</button>
                </div>
              </div>
            )}
          </li>
        ))}
      </ul>
      <button type="button" className={BTN_SMALL} onClick={onTransfer}>Nachrichten übertragen</button>
    </section>
  )
}

function VerifyMembers({ convId, onBack }: { convId: number; onBack: () => void }) {
  const [members, setMembers] = useState<MemberSecurity[] | null>(null)
  const [chosen, setChosen] = useState<number | null>(null)
  const [error, setError] = useState('')
  useEffect(() => {
    let alive = true
    memberSecurity(convId)
      .then((m) => { if (alive) setMembers(m) })
      .catch((e) => { if (alive) setError(encryptionMessage(e) ?? errorMessage(e, 'Die Geräte konnten nicht geladen werden')) })
    return () => { alive = false }
  }, [convId])
  const mark = async (m: MemberSecurity, verified: boolean) => {
    await setVerified(m, verified)
    setMembers(await memberSecurity(convId))
  }
  const single = members?.length === 1
  const person = single ? members[0] : members?.find((m) => m.userId === chosen)
  return (
    <>
      <button
        type="button"
        className="inline-flex items-center gap-1 text-sm text-brand-text-muted hover:text-brand-text"
        onClick={() => { if (person && !single) setChosen(null); else onBack() }}
      >
        <ChevronLeft className="w-4 h-4" />
        {person && !single ? 'Alle Mitglieder' : 'Zurück'}
      </button>
      <p className="text-sm text-brand-text">
        {person ? `Scanne den Code von ${person.name}. Stimmt er überein, liest niemand dazwischen mit.` : 'Tippe auf eine Person, um sie zu prüfen.'}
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
                {m.verified && (
                  <span className="shrink-0 inline-flex items-center gap-1 text-xs text-brand-text-muted">
                    <ShieldCheck className="w-4 h-4" /> Geprüft
                  </span>
                )}
                <ChevronRight className="w-4 h-4 shrink-0 text-brand-text-subtle" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}

/** Was hinter dem Schloss steckt: Erklärung, eigene Geräte und, wer mag, die Prüfung einer Person. */
export function ChatSecurityModal({ convId, onClose, onTransfer }: { convId: number; onClose: () => void; onTransfer: () => void }) {
  const [verify, setVerify] = useState(false)
  return (
    <Dialog title="Verschlüsselung" onClose={onClose}>
      {verify ? (
        <VerifyMembers convId={convId} onBack={() => setVerify(false)} />
      ) : (
        <>
          <p className="text-sm text-brand-text">
            Nachrichten in diesem Chat sind Ende-zu-Ende-verschlüsselt. Nur die Geräte der Beteiligten können sie lesen, nicht der Verein und nicht der Server. Du musst dafür nichts tun.
          </p>
          <MyDevices onTransfer={onTransfer} />
          <div className="pt-4 border-t border-brand-border-subtle space-y-2">
            <p className="text-sm text-brand-text">Für besonders Vertrauliches kannst du zusätzlich prüfen, ob wirklich niemand dazwischen sitzt.</p>
            <button type="button" className={BTN_SMALL} onClick={() => setVerify(true)}>Person prüfen (optional)</button>
          </div>
        </>
      )}
    </Dialog>
  )
}
