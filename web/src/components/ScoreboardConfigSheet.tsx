import { useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import { Button, Sheet } from './ui'
import { INPUT, LABEL } from '../lib/buttonStyles'
import { OVERLINE } from '../lib/typography'
import { PERIOD_TEMPLATES, type PeriodInput, type ScoreboardState } from '../lib/scoreboard'

interface Row {
  id?: number
  name: string
  minutes: string
}

interface Props {
  open: boolean
  state: ScoreboardState
  busy: boolean
  onClose: () => void
  onSave: (body: { home_name: string; away_name: string; periods: PeriodInput[] }) => Promise<boolean>
}

const toRows = (periods: PeriodInput[]): Row[] =>
  periods.map(p => ({ id: p.id, name: p.name, minutes: p.minutes === null ? '' : String(p.minutes) }))

/** Spielabschnitte und Mannschaftsnamen einstellen (Vorlagen, beliebig viele Abschnitte). */
export default function ScoreboardConfigSheet({ open, state, busy, onClose, onSave }: Props) {
  const initialRows = state.exists
    ? toRows(state.periods.map(p => ({ id: p.id, name: p.name, minutes: p.minutes })))
    : toRows(PERIOD_TEMPLATES[1].periods)
  const [rows, setRows] = useState<Row[]>(initialRows)
  const [home, setHome] = useState(state.home_name)
  const [away, setAway] = useState(state.away_name)
  const [template, setTemplate] = useState<string | null>(state.exists ? null : PERIOD_TEMPLATES[1].key)

  const pickTemplate = (key: string) => {
    const t = PERIOD_TEMPLATES.find(x => x.key === key)!
    setTemplate(key)
    // Bestehende Abschnitte mit Ereignissen behalten ihre id nur, solange die Zeile bleibt.
    setRows(t.periods.map((p, i) => ({
      id: rows[i]?.id,
      name: p.name,
      minutes: p.minutes === null ? '' : String(p.minutes),
    })))
  }

  const setRow = (i: number, patch: Partial<Row>) => {
    setTemplate(null)
    setRows(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)))
  }

  const minutesValid = (m: string) => m === '' || (/^\d+$/.test(m) && Number(m) >= 1 && Number(m) <= 180)
  const valid = rows.length > 0 && rows.every(r => r.name.trim() !== '' && minutesValid(r.minutes)) &&
    home.trim() !== '' && away.trim() !== ''

  const save = async () => {
    const ok = await onSave({
      home_name: home.trim(),
      away_name: away.trim(),
      periods: rows.map(r => ({
        id: r.id,
        name: r.name.trim(),
        minutes: r.minutes === '' ? null : Number(r.minutes),
      })),
    })
    if (ok) onClose()
  }

  return (
    <Sheet
      open={open}
      title="Spielabschnitte"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>Abbrechen</Button>
          <Button onClick={save} disabled={!valid || busy}>{busy ? 'Speichern…' : 'Speichern'}</Button>
        </>
      }
    >
      <div>
        <p className={`${OVERLINE} mb-2`}>Vorlage</p>
        <div className="flex flex-wrap gap-2" role="group" aria-label="Vorlage">
          {PERIOD_TEMPLATES.map(t => (
            <button
              key={t.key}
              type="button"
              onClick={() => pickTemplate(t.key)}
              aria-pressed={template === t.key}
              className={template === t.key
                ? 'px-3 py-1.5 text-sm font-semibold bg-brand-ink text-brand-white'
                : 'px-3 py-1.5 text-sm border border-brand-border text-brand-text'}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      <ul className="divide-y divide-brand-border-subtle border-y border-brand-border-subtle">
        {rows.map((r, i) => (
          <li key={r.id ?? `neu-${i}`} className="flex items-center gap-2 py-2">
            {/* INPUT bringt w-full mit: die Breite regeln deshalb die Umhüllungen. */}
            <div className="flex-1 min-w-0">
              <input
                aria-label={`Name Abschnitt ${i + 1}`}
                value={r.name}
                maxLength={40}
                onChange={e => setRow(i, { name: e.target.value })}
                className={INPUT}
              />
            </div>
            <div className="w-24 shrink-0">
              <input
                aria-label={`Minuten Abschnitt ${i + 1}`}
                inputMode="numeric"
                value={r.minutes}
                placeholder="min"
                onChange={e => setRow(i, { minutes: e.target.value })}
                className={INPUT}
              />
            </div>
            <button
              type="button"
              aria-label={`Abschnitt ${i + 1} entfernen`}
              disabled={rows.length === 1}
              onClick={() => { setTemplate(null); setRows(rows.filter((_, j) => j !== i)) }}
              className="p-1 text-brand-text-muted hover:text-brand-danger disabled:opacity-40"
            >
              <Trash2 className="w-5 h-5" />
            </button>
          </li>
        ))}
      </ul>
      <button
        type="button"
        onClick={() => { setTemplate(null); setRows([...rows, { name: `Abschnitt ${rows.length + 1}`, minutes: '10' }]) }}
        className="inline-flex items-center gap-1 text-sm font-semibold text-brand-text"
      >
        <Plus className="w-4 h-4" /> Abschnitt hinzufügen
      </button>
      <p className="text-xs text-brand-text-muted">Minuten leer lassen: Abschnitt ohne Uhr.</p>

      <div>
        <p className={`${OVERLINE} mb-2`}>Mannschaften</p>
        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className={LABEL} htmlFor="sb-home">Heim</label>
            <input id="sb-home" value={home} maxLength={60} onChange={e => setHome(e.target.value)} className={INPUT} />
          </div>
          <div>
            <label className={LABEL} htmlFor="sb-away">Gast</label>
            <input id="sb-away" value={away} maxLength={60} onChange={e => setAway(e.target.value)} className={INPUT} />
          </div>
        </div>
      </div>
    </Sheet>
  )
}
