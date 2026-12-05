import { useEffect, useState, FormEvent } from 'react'
import { Check } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { errorStatus } from '../../lib/errors'
import { BTN_PRIMARY, BTN_SECONDARY, CARD, INPUT, LABEL } from '../../lib/buttonStyles'
import { SUBSECTION_TITLE } from '../../lib/typography'

// Begrüßungsmail. Bereich Mitglieder: /api/settings/welcome-mail liegt an
// mitglieder: write. (Change menue-einstellungen-system)
interface WelcomeMailSettings {
  subject: string
  body: string
  configured: boolean
  default_subject: string
  default_body: string
  placeholders: { key: string; label: string }[]
}

/**
 * Kachel „Begrüßungsmail": Betreff und Text mit Platzhaltern. Anhänge sind die
 * im Dokumente-Bereich als „Begrüßungs-Anhang" markierten Dateien.
 */
export default function BegruessungsmailSection() {
  const [data, setData] = useState<WelcomeMailSettings | null>(null)
  const [subject, setSubject] = useState('')
  const [body, setBody] = useState('')
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get<WelcomeMailSettings>('/settings/welcome-mail').then(r => {
      if (typeof r.data?.subject !== 'string') return
      setData(r.data)
      setSubject(r.data.subject)
      setBody(r.data.body)
    }).catch(() => {})
  }
  useEffect(() => { load() }, [])
  useLiveUpdates(event => { if (event === 'settings-changed') load() })

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSaved(false)
    setSaving(true)
    try {
      const r = await api.put<WelcomeMailSettings>('/settings/welcome-mail', { subject, body })
      setData(r.data)
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch (e) {
      setError(
        errorStatus(e) === 403
          ? 'Keine Berechtigung, die Begrüßungsmail zu ändern.'
          : 'Speichern fehlgeschlagen – Betreff und Text ausfüllen (Betreff einzeilig, höchstens 200 Zeichen).',
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className={`${CARD} px-5 py-5 max-w-lg`}>
      <h2 className={`${SUBSECTION_TITLE} mb-4`}>Begrüßungsmail</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="welcome-subject" className={LABEL}>Betreff</label>
          <input id="welcome-subject" value={subject} onChange={e => setSubject(e.target.value)} className={INPUT} />
        </div>
        <div>
          <label htmlFor="welcome-body" className={LABEL}>Text</label>
          <textarea id="welcome-body" rows={10} value={body} onChange={e => setBody(e.target.value)} className={INPUT} />
          {data && (
            <p className="text-sm text-brand-text-muted mt-1">
              Platzhalter: {(data.placeholders ?? []).map((p, i) => (
                <span key={p.key}>{i > 0 && ', '}<code title={p.label}>{p.key}</code></span>
              ))}. Anhänge sind die im Dokumente-Bereich als „Begrüßungs-Anhang" markierten Dateien.
            </p>
          )}
        </div>
        {error && (
          <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
        )}
        <div className="flex flex-wrap gap-3">
          <button type="submit" disabled={saving} className={BTN_PRIMARY}>
            {saving ? 'Speichern…' : saved ? <span className="inline-flex items-center gap-1">Gespeichert <Check className="w-4 h-4" /></span> : 'Speichern'}
          </button>
          <button
            type="button"
            disabled={!data}
            onClick={() => { if (data) { setSubject(data.default_subject); setBody(data.default_body) } }}
            className={BTN_SECONDARY}
          >
            Standardtext übernehmen
          </button>
        </div>
      </form>
    </div>
  )
}
