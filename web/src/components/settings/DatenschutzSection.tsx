import { useEffect, useState, FormEvent } from 'react'
import { Check } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { errorStatus } from '../../lib/errors'
import { BTN_PRIMARY, BTN_SECONDARY, CARD, INPUT, LABEL } from '../../lib/buttonStyles'

// Datenschutzerklärung der Instanz. Bereich Verein (vereinsdaten: write). (Change menue-einstellungen-system)

/**
 * Datenschutzerklärung der Instanz (Markdown). Ohne gepflegten Text zeigt
 * /datenschutz die mitgelieferte Vorlage mit Hinweis; „Vorlage übernehmen"
 * füllt das Feld als Ausgangspunkt. Leeres Speichern setzt auf die Vorlage zurück.
 */
export default function DatenschutzSection() {
  const [markdown, setMarkdown] = useState('')
  const [template, setTemplate] = useState('')
  const [loaded, setLoaded] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get<{ markdown: string; template: string }>('/settings/privacy').then(r => {
      setMarkdown(r.data?.markdown ?? '')
      setTemplate(r.data?.template ?? '')
      setLoaded(true)
    }).catch(() => setLoaded(true))
  }
  useEffect(() => { if (!loaded) load() }, [loaded])
  useLiveUpdates(event => { if (event === 'settings-changed') load() })

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSaved(false)
    setSaving(true)
    try {
      const r = await api.put<{ markdown: string }>('/settings/privacy', { markdown })
      setMarkdown(r.data?.markdown ?? '')
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch (e) {
      setError(
        errorStatus(e) === 403
          ? 'Keine Berechtigung, die Datenschutzerklärung zu ändern.'
          : 'Speichern fehlgeschlagen – der Text darf höchstens 100.000 Zeichen lang sein.',
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className={`${CARD} px-5 py-5`}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="privacy-markdown" className={LABEL}>Datenschutzerklärung (Markdown)</label>
          <textarea
            id="privacy-markdown"
            rows={18}
            value={markdown}
            onChange={e => setMarkdown(e.target.value)}
            className={`${INPUT} font-mono text-xs`}
          />
          <p className="text-sm text-brand-text-muted mt-1">
            Erscheint öffentlich unter <a href="/datenschutz" className="underline">/datenschutz</a>. Ohne
            Text zeigt die Seite eine Vorlage mit dem Hinweis, dass der Verein sie noch nicht ausgefüllt hat.
            Abschnitte zwischen <code>&lt;!-- abschnitt:analytics --&gt;</code> und{' '}
            <code>&lt;!-- /abschnitt:analytics --&gt;</code> erscheinen nur, wenn Nutzungsstatistiken
            konfiguriert sind.
          </p>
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
            disabled={!template}
            onClick={() => setMarkdown(template)}
            className={BTN_SECONDARY}
          >
            Vorlage übernehmen
          </button>
        </div>
      </form>
    </div>
  )
}
