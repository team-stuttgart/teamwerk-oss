import { useState, FormEvent } from 'react'
import { X, AlertTriangle } from 'lucide-react'
import { api } from '../lib/api'
import { errorMessage } from '../lib/errors'
import { useEscapeKey } from '../lib/useEscapeKey'
import { ANONYMIZATION_LABEL, ANONYMIZATION_RANK as RANK, type Anonymization } from '../lib/accountClosing'
import { BTN_DANGER, BTN_SECONDARY, INPUT, LABEL, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE, SUBSECTION_TITLE } from '../lib/typography'

const LEVELS: { value: Anonymization; title: string; text: string }[] = [
  {
    value: 'none',
    title: 'Nur schließen',
    text: 'Das Konto kann sich nicht mehr anmelden. Alle Daten bleiben erhalten.',
  },
  {
    value: 'pseudonym',
    title: 'Schließen und pseudonymisieren',
    text: 'Kontaktdaten, E-Mail, Foto und Passwort werden gelöscht, Chat-Texte und -Bilder entfernt. Der Name wird zu „Ehemaliges Mitglied #XXXX“. Die Zuordnung zum Mitglied bleibt.',
  },
  {
    value: 'anonym',
    title: 'Schließen und anonymisieren',
    text: 'Wie pseudonymisieren, zusätzlich heißt das Konto nur „Ehemaliges Mitglied“. Die Verknüpfung zum Mitglied und zu Kindern wird getrennt.',
  },
]

interface Props {
  user: { id: number; first_name: string; last_name: string; anonymization?: Anonymization }
  /** close: offenes Konto schließen. reduce: Daten eines geschlossenen Kontos weiter reduzieren. */
  mode: 'close' | 'reduce'
  onClose: () => void
  onDone: () => void
}

export default function CloseAccountModal({ user, mode, onClose, onDone }: Props) {
  const current = user.anonymization ?? 'none'
  const options = LEVELS.filter(l => mode === 'close' || RANK[l.value] > RANK[current])
  const [level, setLevel] = useState<Anonymization>(options[0]?.value ?? 'none')
  const [typed, setTyped] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  useEscapeKey(onClose)

  const fullName = `${user.first_name} ${user.last_name}`.trim()
  const matches = typed.trim() === fullName
  const title = mode === 'close' ? 'Konto schließen' : 'Daten reduzieren'

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!matches || busy) return
    setBusy(true)
    setError('')
    try {
      if (mode === 'close') {
        await api.post(`/users/${user.id}/close`, { anonymization: level })
      } else {
        await api.post(`/users/${user.id}/anonymize`, { anonymization: level })
      }
      onDone()
    } catch (err) {
      setError(errorMessage(err, 'Das Konto konnte nicht geändert werden.'))
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
      <div role="dialog" aria-modal="true" aria-label={title} className={`${MODAL} w-full max-w-lg max-h-full overflow-y-auto`}>
        <div className="flex items-center justify-between px-6 py-4 border-b border-brand-border-subtle">
          <h2 className={MODAL_TITLE}>{title}</h2>
          <button onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={submit} className="px-6 py-5 space-y-4">
          <p className="text-sm text-brand-text">
            Konto <span className="font-medium">{fullName}</span>
            {mode === 'close'
              ? ' wird endgültig geschlossen. Das lässt sich nicht rückgängig machen; wer zurückkommt, bekommt ein neues Konto.'
              : ` ist ${ANONYMIZATION_LABEL[current]}. Die Daten lassen sich nur weiter reduzieren, nie zurückholen.`}
          </p>
          <fieldset className="space-y-2">
            <legend className={`${SUBSECTION_TITLE} mb-1`}>Was mit den Daten passiert</legend>
            {options.map(o => (
              <label
                key={o.value}
                className={`flex gap-3 p-3 rounded-lg border cursor-pointer ${level === o.value ? 'border-brand-accent bg-brand-surface-card' : 'border-brand-border-subtle'}`}
              >
                <input
                  type="radio"
                  name="anonymization"
                  value={o.value}
                  checked={level === o.value}
                  onChange={() => setLevel(o.value)}
                  className="mt-1 accent-brand-accent"
                />
                <span>
                  <span className="block text-sm font-medium text-brand-text">{o.title}</span>
                  <span className="block text-xs text-brand-text-muted mt-0.5">{o.text}</span>
                </span>
              </label>
            ))}
          </fieldset>
          {level !== 'none' && (
            <p className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger flex gap-2">
              <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5" />
              <span>Die entfernten Daten sind danach weg. Server-Backups enthalten sie noch bis zu ihrer Rotation.</span>
            </p>
          )}
          <div>
            <label htmlFor="close-confirm-name" className={LABEL}>
              Zur Bestätigung den Namen eintippen: <span className="font-medium">{fullName}</span>
            </label>
            <input
              id="close-confirm-name"
              value={typed}
              onChange={e => setTyped(e.target.value)}
              className={INPUT}
              autoComplete="off"
              autoFocus
            />
          </div>
          {error && (
            <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>
          )}
          <div className="flex gap-2">
            <button type="submit" disabled={!matches || busy} className={`${BTN_DANGER} flex-1 disabled:opacity-50`}>
              {busy ? 'Wird ausgeführt…' : mode === 'close' ? 'Konto schließen' : 'Daten reduzieren'}
            </button>
            <button type="button" onClick={onClose} className={`${BTN_SECONDARY} flex-1`}>
              Abbrechen
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
