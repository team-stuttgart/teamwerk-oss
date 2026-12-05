import { useEffect, useState, FormEvent } from 'react'
import { Check } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { errorStatus } from '../../lib/errors'
import { BTN_PRIMARY, CARD, INPUT, LABEL } from '../../lib/buttonStyles'
import { SUBSECTION_TITLE } from '../../lib/typography'

// Namen der eigenen Mannschaften bei Handball4All. Bereich Verein, zusätzlich
// spielplan_import: write (Routen /api/settings/club-aliases). (Change menue-einstellungen-system)
/**
 * Kachel „Name im Verbandsspielbetrieb": die Namen, unter denen die eigenen
 * Mannschaften bei Handball4All geführt werden. Der Spielplan-Import erkennt
 * eigene Spiele nur über diese Liste (eine Zeile je Name).
 */
export default function VerbandsnamenSection() {
  const [text, setText] = useState('')
  const [loaded, setLoaded] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get<{ aliases: string[] }>('/settings/club-aliases').then(r => {
      setText((r.data?.aliases ?? []).join('\n'))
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
      const r = await api.put<{ aliases: string[] }>('/settings/club-aliases', {
        aliases: text.split('\n'),
      })
      setText((r.data?.aliases ?? []).join('\n'))
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch (e) {
      setError(
        errorStatus(e) === 403
          ? 'Keine Berechtigung, die Vereinsnamen zu ändern.'
          : 'Speichern fehlgeschlagen – höchstens 20 Namen mit je 100 Zeichen.',
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className={`${CARD} px-5 py-5 max-w-lg`}>
      <h2 className={`${SUBSECTION_TITLE} mb-4`}>Name im Verbandsspielbetrieb</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="club-aliases" className={LABEL}>Namen der eigenen Mannschaften (einer pro Zeile)</label>
          <textarea
            id="club-aliases"
            rows={3}
            value={text}
            onChange={e => setText(e.target.value)}
            placeholder={'Beispielverein\nBeispielverein 2'}
            className={INPUT}
          />
          <p className="text-sm text-brand-text-muted mt-1">
            So, wie der Verein bei Handball4All im Spielplan steht. Der Spielplan-Import erkennt eigene
            Spiele nur an diesen Namen; eine angehängte Nummer („… 2") steht für die zweite Mannschaft.
          </p>
        </div>
        {error && (
          <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
        )}
        <button type="submit" disabled={saving} className={BTN_PRIMARY}>
          {saving ? 'Speichern…' : saved ? <span className="inline-flex items-center gap-1">Gespeichert <Check className="w-4 h-4" /></span> : 'Speichern'}
        </button>
      </form>
    </div>
  )
}
