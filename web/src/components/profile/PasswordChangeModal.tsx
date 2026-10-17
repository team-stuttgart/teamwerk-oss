import { useId, useRef, useState, FormEvent } from 'react'
import { api } from '../../lib/api'
import { X } from 'lucide-react'
import { BTN_PRIMARY, BTN_SECONDARY, LABEL, MODAL } from '../../lib/buttonStyles'
import { useEscapeKey } from '../../lib/useEscapeKey'
import { useDialogA11y } from '../../lib/useDialogA11y'
import { errorStatus, passwordPolicyMessage } from '../../lib/errors'
import PasswordInput from '../forms/PasswordInput'
import PasswordGuide from '../forms/PasswordGuide'
import { MODAL_TITLE } from '../../lib/typography'

interface Props {
  onClose: () => void
  logout: () => void
  // Pflicht-Passwortwechsel (Rotation, Modus „force“): nicht schließbar,
  // statt „Abbrechen“ nur „Abmelden“; comment ist die Begründung der Rotation.
  forced?: { comment?: string }
}

export default function PasswordChangeModal({ onClose, logout, forced }: Props) {
  const titleId = useId()
  const dialogRef = useRef<HTMLDivElement>(null)
  const close = forced ? () => {} : onClose
  useEscapeKey(close)
  useDialogA11y(dialogRef, true)
  const [pwCurrent, setPwCurrent] = useState('')
  const [pwNew, setPwNew] = useState('')
  const [pwConfirm, setPwConfirm] = useState('')
  const [error, setError] = useState('')
  const [success, setSuccess] = useState(false)
  const [saving, setSaving] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')

    if (pwNew !== pwConfirm) {
      setError('Die Passwörter stimmen nicht überein.')
      return
    }

    setSaving(true)
    try {
      await api.post('/profile/password', { current_password: pwCurrent, new_password: pwNew })
      setSuccess(true)
      setTimeout(() => logout(), 2500)
    } catch (err) {
      const status = errorStatus(err)
      setError(status === 403 ? 'Aktuelles Passwort nicht korrekt.' : passwordPolicyMessage(err) ?? 'Fehler beim Speichern.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center">
      {/* Backdrop */}
      <div className="fixed inset-0 bg-brand-ink/40" onClick={close}></div>

      {/* Modal */}
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={`relative ${MODAL} max-w-md w-full mx-4 max-h-[90vh] overflow-y-auto`}
      >
        <div className="flex items-center justify-between px-6 py-4 border-b border-brand-border-subtle">
          <h2 id={titleId} className={MODAL_TITLE}>{forced ? 'Neues Passwort erforderlich' : 'Passwort ändern'}</h2>
          {!forced && (
            <button type="button" onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
              <X className="w-5 h-5" />
            </button>
          )}
        </div>

        {success ? (
          <div className="p-6 text-center">
            <p className="text-brand-success font-medium">Passwort geändert. Du wirst ausgeloggt…</p>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="p-6 space-y-4">
            {forced && (
              <p className="text-sm text-brand-text">Bitte ändere jetzt dein Passwort, um weiterzumachen. Den Grund findest du unten unter „Warum und wie?“.</p>
            )}
            {error && <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>}

            <div>
              <label className={LABEL}>Aktuelles Passwort</label>
              <PasswordInput
                value={pwCurrent}
                onChange={setPwCurrent}
                autoComplete="current-password"
                autoFocus
                required
              />
            </div>

            <div>
              <label className={LABEL}>Neues Passwort</label>
              <PasswordInput
                value={pwNew}
                onChange={setPwNew}
                autoComplete="new-password"
                required
                minLength={12}
              />
            </div>

            <div>
              <label className={LABEL}>Wiederholen</label>
              <PasswordInput
                value={pwConfirm}
                onChange={setPwConfirm}
                autoComplete="new-password"
                required
              />
            </div>

            <PasswordGuide password={pwNew} reason={forced?.comment} />

            <div className="flex gap-2 justify-end pt-2">
              <button
                type="button"
                onClick={forced ? logout : onClose}
                className={BTN_SECONDARY}
              >
                {forced ? 'Abmelden' : 'Abbrechen'}
              </button>
              <button
                type="submit"
                disabled={saving}
                className={BTN_PRIMARY}
              >
                {saving ? 'Speichern…' : 'Passwort ändern'}
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
