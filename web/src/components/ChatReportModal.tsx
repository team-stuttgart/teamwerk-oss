import { useEffect, useId, useRef, useState } from 'react'
import { X } from 'lucide-react'
import { encryptionMessage, reportMessage, reportRecipients, type ReportRecipient, type ReportSource } from '../lib/chatE2ee/session'
import { errorMessage } from '../lib/errors'
import { BTN_DANGER, BTN_SECONDARY, INPUT, LABEL, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE } from '../lib/typography'
import { useDialogA11y } from '../lib/useDialogA11y'
import { useEscapeKey } from '../lib/useEscapeKey'

const CONTEXT = 5

/** Meldet eine Nachricht Ende-zu-Ende-verschlüsselt an die für Kinderschutz zuständigen Personen. */
export default function ChatReportModal({ convId, message, before, onClose, onDone }: {
  convId: number
  message: ReportSource
  before: ReportSource[]
  onClose: () => void
  onDone: () => void
}) {
  const titleId = useId()
  const noteId = useId()
  const ref = useRef<HTMLDivElement>(null)
  useEscapeKey(onClose)
  useDialogA11y(ref, true)
  const [note, setNote] = useState('')
  const [withContext, setWithContext] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [recipients, setRecipients] = useState<ReportRecipient[] | null>(null)
  useEffect(() => {
    let alive = true
    reportRecipients(message.id)
      .then((r) => { if (alive) setRecipients(r) })
      .catch((e) => { if (alive) setError(errorMessage(e, 'Die zuständigen Personen konnten nicht geladen werden')) })
    return () => { alive = false }
  }, [message.id])

  const submit = async () => {
    if (!recipients) return
    setBusy(true)
    setError('')
    try {
      await reportMessage(convId, [...(withContext ? before.slice(-CONTEXT) : []), message], note.trim(), recipients)
      onDone()
    } catch (e) {
      setError(encryptionMessage(e) ?? errorMessage(e, 'Die Meldung konnte nicht gesendet werden'))
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 bg-brand-ink/40 flex items-center justify-center p-4">
      <div ref={ref} role="dialog" aria-modal="true" aria-labelledby={titleId} className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto space-y-4`}>
        <div className="flex items-center justify-between">
          <h2 id={titleId} className={MODAL_TITLE}>Nachricht melden</h2>
          <button type="button" onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text">
            <X className="w-5 h-5" />
          </button>
        </div>
        <p className="text-sm text-brand-text">
          Die Meldung geht verschlüsselt an die Personen, die im Verein für Kinderschutz zuständig sind. {message.senderName} erfährt davon nichts.
        </p>
        {recipients && <p className="text-sm text-brand-text">Geht an: {recipients.map((r) => r.name).join(', ')}</p>}
        <blockquote className="p-3 bg-brand-surface-card border border-brand-border-subtle rounded-lg text-sm text-brand-text break-words">{message.preview || 'Bild'}</blockquote>
        {before.length > 0 && (
          <label className="flex items-start gap-2 text-sm text-brand-text">
            <input type="checkbox" className="mt-0.5" checked={withContext} onChange={(e) => setWithContext(e.target.checked)} />
            Bis zu {CONTEXT} Nachrichten davor mitsenden
          </label>
        )}
        <div>
          <label htmlFor={noteId} className={LABEL}>Was ist passiert? (optional)</label>
          <textarea id={noteId} className={INPUT} rows={3} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
        </div>
        {error && <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>}
        <div className="flex gap-2 justify-end">
          <button type="button" className={BTN_SECONDARY} onClick={onClose}>Abbrechen</button>
          <button type="button" className={BTN_DANGER} disabled={busy || !recipients} onClick={() => void submit()}>Melden</button>
        </div>
      </div>
    </div>
  )
}
