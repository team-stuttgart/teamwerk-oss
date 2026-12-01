import { useCallback, useEffect, useState } from 'react'
import { api } from '../lib/api'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import Toggle from './Toggle'
import { Button, Field, Input, Select } from './ui'
import { CARD } from '../lib/buttonStyles'
import { SECTION_TITLE, SUBSECTION_TITLE } from '../lib/typography'
import { errorStatus } from '../lib/errors'
import {
  NUDGE_KIND_HINT, NUDGE_KIND_LABEL,
  type DutyNudgeSettings as Settings, type DutyNudgeSettingsResponse, type NudgeKind,
} from '../lib/dutyNudges'

const KINDS: NudgeKind[] = ['einladung', 'countdown', 'teamziel']

/**
 * Einstellungs-Tab „Dienst-Motivation“ (Change dienst-motivation): ob und wie
 * Familien unter der Schwelle der Dienst-Bilanz zu freien Diensten eingeladen
 * werden, und welche Vereinsfunktionen ausgenommen sind.
 */
export default function DutyNudgeSettings() {
  const [data, setData] = useState<DutyNudgeSettingsResponse | null>(null)
  const [form, setForm] = useState<Settings | null>(null)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<DutyNudgeSettingsResponse>('/settings/duty-nudges')
      .then(r => {
        setData(r.data)
        const { functions: _f, candidates: _c, ...settings } = r.data
        setForm(settings)
      })
      .catch(() => setError('Die Einstellungen konnten nicht geladen werden.'))
  }, [])

  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'duty-nudge-settings') load() })

  if (!form || !data) {
    return error ? <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p> : null
  }

  const set = <K extends keyof Settings>(key: K, value: Settings[K]) => {
    setForm(f => (f ? { ...f, [key]: value } : f))
    setSaved(false)
  }
  const toggleIn = <T extends string>(list: T[], value: T) =>
    list.includes(value) ? list.filter(v => v !== value) : [...list, value]

  const save = async () => {
    setSaving(true)
    setError('')
    try {
      await api.put('/settings/duty-nudges', form)
      setSaved(true)
      load()
    } catch (e) {
      setError(errorStatus(e) === 400
        ? 'Bitte die Werte prüfen: Schwelle 10–100 %, Abstand 7–60 Tage.'
        : 'Speichern fehlgeschlagen.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-6">
      <p className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
        Familien, die bisher wenige Dienste übernommen haben, bekommen eine freundliche Einladung zu einem
        konkreten freien Dienst ihrer Mannschaft – nie eine Mahnung, nie eine persönliche Zahl. Nach dem
        Eintragen bedankt sich die App.
      </p>

      <div className={`${CARD} p-6 space-y-5`} data-card="dienst-motivation">
        <div className="flex items-center justify-between gap-4">
          <div>
            <h2 className={SECTION_TITLE}>Einladungen verschicken</h2>
            <p className="text-xs text-brand-text-muted mt-1">
              {data.candidates === 1
                ? 'Heute käme eine Familie in Frage.'
                : `Heute kämen ${data.candidates} Familien in Frage.`}
              {' '}Der Lauf ist abends zwischen 17 und 20 Uhr.
            </p>
          </div>
          <Toggle enabled={form.enabled} onToggle={() => set('enabled', !form.enabled)} label="Dienst-Motivation aktiv" />
        </div>

        <div>
          <h3 className={`${SUBSECTION_TITLE} mb-2`}>Varianten</h3>
          <div className="space-y-2">
            {KINDS.map(kind => (
              <label key={kind} className="flex items-start gap-2 text-sm text-brand-text">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={form.variants.includes(kind)}
                  onChange={() => set('variants', toggleIn(form.variants, kind))}
                />
                <span>
                  <span className="font-medium">{NUDGE_KIND_LABEL[kind]}</span>
                  <span className="block text-xs text-brand-text-muted">{NUDGE_KIND_HINT[kind]}</span>
                </span>
              </label>
            ))}
          </div>
        </div>

        <div className="grid gap-4 sm:grid-cols-3">
          <Field id="nudge-mode" label="Auswahl" hint={form.mode === 'gezielt' ? 'Die konkreteste passende Variante.' : 'Abwechslung unter den passenden.'}>
            <Select id="nudge-mode" value={form.mode} onChange={e => set('mode', e.target.value as Settings['mode'])}>
              <option value="gezielt">Gezielt</option>
              <option value="zufall">Zufällig</option>
            </Select>
          </Field>
          <Field id="nudge-threshold" label="Schwelle (% des Solls)" hint="Nur intern, wird nie angezeigt.">
            <Input id="nudge-threshold" type="number" min={10} max={100} value={form.threshold_pct}
              onChange={e => set('threshold_pct', Number(e.target.value))} />
          </Field>
          <Field id="nudge-interval" label="Höchstens alle (Tage)">
            <Input id="nudge-interval" type="number" min={7} max={60} value={form.interval_days}
              onChange={e => set('interval_days', Number(e.target.value))} />
          </Field>
        </div>

        <div className="flex items-center justify-between gap-4">
          <div>
            <h3 className={SUBSECTION_TITLE}>Danke-Karte</h3>
            <p className="text-xs text-brand-text-muted mt-1">Nach dem Eintragen aus der Einladung.</p>
          </div>
          <Toggle enabled={form.thanks} onToggle={() => set('thanks', !form.thanks)} label="Danke-Karte anzeigen" />
        </div>

        <div>
          <h3 className={`${SUBSECTION_TITLE} mb-1`}>Ausgenommen</h3>
          <p className="text-xs text-brand-text-muted mb-2">Wer eine dieser Vereinsfunktionen trägt, bekommt keine Einladung.</p>
          <div className="grid gap-x-4 gap-y-1.5 sm:grid-cols-2">
            {data.functions.map(fn => (
              <label key={fn.key} className="flex items-center gap-2 text-sm text-brand-text">
                <input
                  type="checkbox"
                  checked={form.exempt_functions.includes(fn.key)}
                  onChange={() => set('exempt_functions', toggleIn(form.exempt_functions, fn.key))}
                />
                {fn.label}
              </label>
            ))}
          </div>
        </div>

        {error && <p role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>}
        <div className="flex items-center justify-end gap-3">
          {saved && <span className="text-sm text-brand-text-muted">Gespeichert</span>}
          <Button disabled={saving} onClick={save}>Speichern</Button>
        </div>
      </div>
    </div>
  )
}
