import { FormEvent, useEffect, useId, useRef, useState } from 'react'
import { ShieldCheck, X } from 'lucide-react'
import { useEscapeKey } from '../lib/useEscapeKey'
import { useDialogA11y } from '../lib/useDialogA11y'
import { MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE } from '../lib/typography'
import { errorMessage } from '../lib/errors'
import { Button, Field, Input } from './ui'

/** Lesbare Dauer der Admin-Rolle: „12 Stunden“, „90 Minuten“. */
// eslint-disable-next-line react-refresh/only-export-components -- kleiner Helfer neben dem Dialog; betrifft nur Dev-HMR
export function durationLabel(minutes: number): string {
  if (minutes % 60 === 0) {
    const h = minutes / 60
    return h === 1 ? '1 Stunde' : `${h} Stunden`
  }
  return `${minutes} Minuten`
}

interface Props {
  isOpen: boolean
  minutes: number
  onClose: () => void
  onSubmit: (password: string) => Promise<void>
}

/**
 * Passwortabfrage zum Annehmen der Admin-Rolle (Change admin-rolle-auf-zeit).
 * Die Rolle gilt danach `minutes` lang und nur auf diesem Gerät.
 */
export default function AdminRoleDialog({ isOpen, minutes, onClose, onSubmit }: Props) {
  const titleId = useId()
  const pwId = useId()
  const dialogRef = useRef<HTMLDivElement>(null)
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  useEscapeKey(isOpen && !busy ? onClose : null)
  useDialogA11y(dialogRef, isOpen)

  useEffect(() => {
    if (!isOpen) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- Formular beim Schließen leeren
      setPassword('')
      setError('')
    }
  }, [isOpen])

  if (!isOpen) return null

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!password) return
    setBusy(true)
    setError('')
    try {
      await onSubmit(password)
    } catch (err) {
      setError(errorMessage(err, 'Die Admin-Rolle konnte nicht angenommen werden'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center">
      <div className="fixed inset-0 bg-brand-ink/40" onClick={busy ? undefined : onClose} />
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={`relative ${MODAL} max-w-md mx-4 w-full p-6`}
      >
        <div className="flex items-center justify-between mb-4">
          <h2 id={titleId} className={`${MODAL_TITLE} flex items-center gap-2`}>
            <ShieldCheck className="w-5 h-5" />
            Admin-Rolle annehmen
          </h2>
          <button onClick={onClose} disabled={busy} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={submit} className="space-y-4">
          <p className="text-sm text-brand-text-muted">
            Du erhältst Vollzugriff für <strong className="text-brand-text">{durationLabel(minutes)}</strong>, nur auf diesem Gerät.
            Danach bist du automatisch wieder als Standard-Nutzer angemeldet.
          </p>
          <Field id={pwId} label="Passwort">
            <Input
              id={pwId}
              type="password"
              autoComplete="current-password"
              autoFocus
              value={password}
              onChange={e => setPassword(e.target.value)}
            />
          </Field>
          <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            Annehmen und Verlassen stehen im Aktivitätsprotokoll.
          </div>
          {error && (
            <div role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
              {error}
            </div>
          )}
          <div className="flex gap-2 justify-end">
            <Button variant="secondary" onClick={onClose} disabled={busy}>Abbrechen</Button>
            <Button type="submit" disabled={busy || !password}>
              {busy ? 'Prüft…' : 'Admin-Rolle annehmen'}
            </Button>
          </div>
        </form>
      </div>
    </div>
  )
}
