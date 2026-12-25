import { ReactNode, useEffect, useId, useRef, useState } from 'react'
import { AlertTriangle, Copy, Lock, ShieldCheck, X } from 'lucide-react'
import { useChatE2ee } from '../hooks/useChatE2ee'
import {
  acceptDowngrade,
  memberSecurity,
  encryptionMessage,
  prepareIdentity,
  prepareNewCode,
  setVerified,
  unlock,
  type MemberSecurity,
} from '../lib/chatE2ee/session'
import { errorMessage } from '../lib/errors'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, INPUT, LABEL, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE } from '../lib/typography'
import { useDialogA11y } from '../lib/useDialogA11y'
import { useEscapeKey } from '../lib/useEscapeKey'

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

/** Sicherheitsnummern der Mitglieder eines Chats. */
export function ChatSecurityModal({ convId, onClose }: { convId: number; onClose: () => void }) {
  const [members, setMembers] = useState<MemberSecurity[] | null>(null)
  const [renew, setRenew] = useState(false)
  const [error, setError] = useState('')
  useEffect(() => {
    let alive = true
    memberSecurity(convId)
      .then((m) => { if (alive) setMembers(m) })
      .catch((e) => { if (alive) setError(errorMessage(e, 'Schlüssel konnten nicht geladen werden')) })
    return () => { alive = false }
  }, [convId])
  const toggle = async (m: MemberSecurity) => {
    await setVerified(m, !m.verified)
    setMembers(await memberSecurity(convId))
  }
  if (renew) return <SetupDialog kind="renew" onClose={() => setRenew(false)} />
  return (
    <Dialog title="Verschlüsselung" onClose={onClose}>
      <p className="text-sm text-brand-text">
        Neue Nachrichten in diesem Chat sind Ende-zu-Ende-verschlüsselt. Vergleiche die Sicherheitsnummer persönlich
        oder am Telefon: Ist sie auf beiden Geräten gleich, liest niemand dazwischen mit.
      </p>
      <ErrorBox text={error} />
      <ul className="space-y-3">
        {members?.map((m) => (
          <li key={m.userId} className="p-3 border border-brand-border-subtle rounded-lg space-y-2">
            <div className="flex items-center gap-2 text-sm font-medium text-brand-text">
              {m.verified && <ShieldCheck className="w-4 h-4 text-brand-text" aria-label="Geprüft" />}
              {m.name}
            </div>
            {m.changed && <ErrorBox text="Der Schlüssel dieser Person hat sich geändert. Bitte neu vergleichen." />}
            {m.hasKey ? (
              <>
                <p className="font-mono text-sm text-brand-text-muted" data-testid={`safety-${m.userId}`}>{m.safetyNumber}</p>
                <button type="button" className={BTN_SMALL} onClick={() => void toggle(m)}>
                  {m.verified ? 'Prüfung aufheben' : 'Als geprüft markieren'}
                </button>
              </>
            ) : (
              <p className="text-sm text-brand-text-muted">Hat noch keinen Schlüssel. Neue Nachrichten werden nachgereicht.</p>
            )}
          </li>
        ))}
      </ul>
      <div className="pt-4 border-t border-brand-border-subtle space-y-2">
        <p className="text-sm text-brand-text">
          Wiederherstellungscode verlegt? Auf diesem Gerät kannst du einen neuen erstellen, ohne Nachrichten zu verlieren.
        </p>
        <button type="button" className={BTN_SMALL} onClick={() => setRenew(true)}>Neuen Wiederherstellungscode erstellen</button>
      </div>
    </Dialog>
  )
}
