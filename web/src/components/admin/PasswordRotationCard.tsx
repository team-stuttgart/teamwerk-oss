import { useEffect, useState } from 'react'
import { KeyRound } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, CARD, INPUT, LABEL } from '../../lib/buttonStyles'
import { SECTION_TITLE } from '../../lib/typography'

type RotationMode = 'warn' | 'lock'

interface RotationStatus {
  max_age_days: number
  warn_days: number
  history: number
  last: {
    created_at: string
    mode: RotationMode
    due_at: string
    comment: string
    triggered_by_name: string
    pending_users: number
  } | null
}

// Folgen je Modus, im Bestätigungsschritt genannt.
const MODE_CONSEQUENCE: Record<RotationMode, (warnDays: number) => string> = {
  warn: warnDays => `Alle sehen ab sofort einen Hinweis. Nach ${warnDays} Tagen muss jeder, der sein Passwort bis dahin nicht geändert hat, es bei der Anmeldung ändern, vorher geht nichts anderes.`,
  lock: () => 'Niemand kann sich mehr anmelden; laufende Sitzungen enden spätestens nach 15 Minuten. Jeder muss sein Passwort über „Passwort vergessen“ per E-Mail neu setzen. Funktioniert der Mailversand nicht, hilft nur noch „teamwerk password-rotation cancel“ auf dem Server.',
}

const ALERT_ERR = 'p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger'

function fmtDateTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime())
    ? iso
    : d.toLocaleString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

// Passwort-Rotation (passwort-rotation): Fälligkeit und Vorwarnzeit einstellen,
// Rotation für alle Konten auslösen. Auslösen ist zweistufig — erst „Rotation
// auslösen“, dann die Bestätigung mit den Folgen, ohne Browser-Dialog.
export default function PasswordRotationCard() {
  const [status, setStatus] = useState<RotationStatus | null>(null)
  const [comment, setComment] = useState('')
  const [mode, setMode] = useState<RotationMode>('warn')
  const [confirming, setConfirming] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [done, setDone] = useState(false)
  // Einstellungen als Text, damit ein geleertes Feld nicht sofort zu 0 wird.
  const [maxAge, setMaxAge] = useState('')
  const [warnInput, setWarnInput] = useState('')
  const [savingSettings, setSavingSettings] = useState(false)
  const [settingsSaved, setSettingsSaved] = useState(false)

  const load = () => {
    api.get<RotationStatus>('/admin/password-rotation')
      .then(r => {
        setStatus(r.data)
        setMaxAge(String(r.data.max_age_days))
        setWarnInput(String(r.data.warn_days))
      })
      .catch(() => setError('Status der Passwort-Rotation konnte nicht geladen werden.'))
  }
  useEffect(load, [])
  useLiveUpdates(event => { if (event === 'password-rotation') load() })

  const trigger = async () => {
    setBusy(true)
    setError(null)
    try {
      await api.post('/admin/password-rotation', { comment: comment.trim(), mode })
      setConfirming(false)
      setComment('')
      setDone(true)
      load()
    } catch (e) {
      setError(errorMessage(e, 'Auslösen fehlgeschlagen.'))
    } finally {
      setBusy(false)
    }
  }

  const saveSettings = async () => {
    setSavingSettings(true)
    setSettingsSaved(false)
    setError(null)
    try {
      await api.put('/admin/password-rotation/settings', {
        max_age_days: Number(maxAge),
        warn_days: Number(warnInput),
      })
      setSettingsSaved(true)
      load()
    } catch (e) {
      setError(errorMessage(e, 'Einstellungen konnten nicht gespeichert werden.'))
    } finally {
      setSavingSettings(false)
    }
  }

  const warnDays = status?.warn_days ?? 0
  const settingsValid = /^\d+$/.test(maxAge) && /^\d+$/.test(warnInput)
  const settingsChanged = status != null &&
    (Number(maxAge) !== status.max_age_days || Number(warnInput) !== status.warn_days)

  return (
    <div className={`${CARD} p-6 space-y-4`}>
      <div className="flex items-center gap-2">
        <KeyRound className="w-5 h-5 text-brand-text-muted" />
        <h2 className={SECTION_TITLE}>Passwort-Rotation</h2>
      </div>

      {status && (
        <p className="text-sm text-brand-text-muted">
          {status.max_age_days > 0
            ? <>Passwörter werden nach {status.max_age_days} Tagen fällig. {warnDays} Tage vorher erscheint ein Hinweis; ab Fälligkeit muss das Passwort bei der Anmeldung geändert werden.</>
            : <>Die altersbedingte Rotation ist abgeschaltet (Fälligkeit 0).</>}{' '}
          Ein neues Passwort darf keinem der letzten {status.history} entsprechen.
        </p>
      )}

      {status && (
        <div className="space-y-2">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label htmlFor="rotation-max-age" className={LABEL}>Fällig nach (Tage, 0 = aus)</label>
              <input
                id="rotation-max-age"
                type="number"
                inputMode="numeric"
                min={0}
                max={3650}
                value={maxAge}
                onChange={e => { setMaxAge(e.target.value); setSettingsSaved(false) }}
                className={INPUT}
              />
            </div>
            <div>
              <label htmlFor="rotation-warn" className={LABEL}>Vorwarnzeit (Tage vor Fälligkeit)</label>
              <input
                id="rotation-warn"
                type="number"
                inputMode="numeric"
                min={0}
                max={365}
                value={warnInput}
                onChange={e => { setWarnInput(e.target.value); setSettingsSaved(false) }}
                className={INPUT}
              />
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <button
              type="button"
              onClick={saveSettings}
              disabled={!settingsValid || !settingsChanged || savingSettings}
              className={BTN_PRIMARY}
            >
              {savingSettings ? 'Speichern…' : 'Einstellungen speichern'}
            </button>
            {settingsSaved && <span className="text-sm text-brand-success">Gespeichert.</span>}
          </div>
          <p className="text-xs text-brand-text-muted">
            Wirkt sofort für alle Konten: Eine kürzere Fälligkeit kann Konten direkt in die Vorwarnung oder den Pflichtwechsel schieben.
          </p>
        </div>
      )}

      {status?.last && (
        <div className="text-sm text-brand-text">
          <p>
            Zuletzt ausgelöst am {fmtDateTime(status.last.created_at)}
            {status.last.triggered_by_name ? ` von ${status.last.triggered_by_name}` : ''}:{' '}
            {status.last.mode === 'lock'
              ? 'Sperre sofort.'
              : `Vorwarnung, Pflichtwechsel ab ${fmtDateTime(status.last.due_at)}.`}
          </p>
          {status.last.comment && <p className="text-brand-text-muted">Kommentar: {status.last.comment}</p>}
          <p className="text-brand-text-muted">Noch nicht geändert: {status.last.pending_users} Konten.</p>
        </div>
      )}

      {error && <div className={ALERT_ERR}>{error}</div>}
      {done && !error && <p className="text-sm text-brand-success">Rotation ausgelöst.</p>}

      <div>
        <label htmlFor="rotation-comment" className={LABEL}>Kommentar (optional, sehen alle Betroffenen)</label>
        <textarea
          id="rotation-comment"
          value={comment}
          onChange={e => { setComment(e.target.value); setDone(false) }}
          maxLength={500}
          rows={2}
          className={INPUT}
          placeholder="z. B. Vorsorglich nach Sicherheitsvorfall beim Mailanbieter"
        />
      </div>

      <fieldset className="space-y-1 text-sm text-brand-text">
        <legend className={LABEL}>Frist</legend>
        <label className="flex items-start gap-2">
          <input type="radio" name="rotation-frist" className="mt-1" checked={mode === 'warn'} onChange={() => setMode('warn')} />
          <span>Sofort mit Puffer: Hinweis ab jetzt, Pflichtwechsel nach {warnDays} Tagen</span>
        </label>
        <label className="flex items-start gap-2">
          <input type="radio" name="rotation-frist" className="mt-1" checked={mode === 'lock'} onChange={() => setMode('lock')} />
          <span>Sofort: Sperre ab jetzt ohne Vorwarnung, nur über „Passwort vergessen“</span>
        </label>
      </fieldset>

      {!confirming ? (
        <button type="button" onClick={() => { setConfirming(true); setDone(false) }} className={BTN_DANGER} disabled={!status}>
          Rotation auslösen
        </button>
      ) : (
        <div className={`${ALERT_ERR} space-y-3`}>
          <p>
            Betrifft <strong>alle Konten</strong>, auch deines.{' '}
            {MODE_CONSEQUENCE[mode](warnDays)}
          </p>
          <div className="flex flex-wrap gap-2">
            <button type="button" onClick={trigger} disabled={busy} className={BTN_DANGER}>
              {busy ? 'Wird ausgelöst…' : 'Ja, für alle auslösen'}
            </button>
            <button type="button" onClick={() => setConfirming(false)} disabled={busy} className={BTN_SECONDARY}>
              Abbrechen
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
