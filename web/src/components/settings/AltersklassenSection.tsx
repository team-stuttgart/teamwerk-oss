import { useEffect, useState } from 'react'
import { api } from '../../lib/api'
import NumberSpinner from '../NumberSpinner'
import { BTN_SMALL, TABLE_FRAME } from '../../lib/buttonStyles'
import { DataTable, EmptyRow, Th, Td } from '../ui'

// Altersklassen-Regeln. Bereich Verein (vereinsdaten: write). (Change menue-einstellungen-system)

interface AgeClassRule {
  age_class: string
  half_duration_minutes: number
  break_minutes: number
}

interface RowState {
  half: string
  brk: string
  saving: boolean
  error: string
  success: boolean
}

export default function AltersklassenSection() {
  const [rules, setRules] = useState<AgeClassRule[]>([])
  const [rowStates, setRowStates] = useState<Record<string, RowState>>({})
  const [loading, setLoading] = useState(false)
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    if (loaded) return
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    setLoading(true)
    api.get<AgeClassRule[]>('/age-class-rules').then(r => {
      const data: AgeClassRule[] = Array.isArray(r.data) ? r.data : []
      setRules(data)
      const initial: Record<string, RowState> = {}
      for (const rule of data) {
        initial[rule.age_class] = { half: String(rule.half_duration_minutes), brk: String(rule.break_minutes), saving: false, error: '', success: false }
      }
      setRowStates(initial)
    }).finally(() => { setLoading(false); setLoaded(true) })
  }, [loaded])

  function updateRow(ageClass: string, field: 'half' | 'brk', value: string) {
    setRowStates(prev => ({ ...prev, [ageClass]: { ...prev[ageClass], [field]: value, error: '', success: false } }))
  }

  async function saveRow(ageClass: string) {
    const s = rowStates[ageClass]
    const half = parseInt(s.half)
    const brk = parseInt(s.brk)
    if (!half || half <= 0 || !brk || brk <= 0) {
      setRowStates(prev => ({ ...prev, [ageClass]: { ...prev[ageClass], error: 'Werte müssen > 0 sein.' } }))
      return
    }
    setRowStates(prev => ({ ...prev, [ageClass]: { ...prev[ageClass], saving: true, error: '' } }))
    try {
      await api.put(`/age-class-rules/${ageClass}`, { half_duration_minutes: half, break_minutes: brk })
      setRowStates(prev => ({ ...prev, [ageClass]: { ...prev[ageClass], saving: false, success: true } }))
    } catch {
      setRowStates(prev => ({ ...prev, [ageClass]: { ...prev[ageClass], saving: false, error: 'Speichern fehlgeschlagen.' } }))
    }
  }

  return (
    <div>
      <div className={`${TABLE_FRAME}`}>
        <DataTable card={false}>
          <thead>
            <tr>
              <Th>Klasse</Th>
              <Th>Halbzeit (min)</Th>
              <Th>Pause (min)</Th>
              <Th>Gesamt</Th>
              <Th></Th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <EmptyRow cols={5}>Laden…</EmptyRow>
            ) : (
              rules.map(rule => {
                const s = rowStates[rule.age_class]
                if (!s) return null
                const half = parseInt(s.half) || 0
                const brk = parseInt(s.brk) || 0
                const total = half > 0 && brk > 0 ? 2 * half + brk : '—'
                return (
                  <tr key={rule.age_class} className="border-t border-brand-border-subtle">
                    <Td className="font-semibold">{rule.age_class}</Td>
                    <Td>
                      <NumberSpinner value={parseInt(s.half) || 1} min={1} step={5} onChange={v => updateRow(rule.age_class, 'half', String(v))} />
                    </Td>
                    <Td>
                      <NumberSpinner value={parseInt(s.brk) || 1} min={1} step={5} onChange={v => updateRow(rule.age_class, 'brk', String(v))} />
                    </Td>
                    <Td muted>
                      {total !== '—' ? `${total} min` : '—'}
                    </Td>
                    <Td align="right">
                      <div className="flex flex-col items-end gap-1">
                        <button onClick={() => saveRow(rule.age_class)} disabled={s.saving} className={BTN_SMALL}>
                          {s.saving ? 'Speichern…' : 'Speichern'}
                        </button>
                        {s.error && <span className="text-xs text-brand-danger">{s.error}</span>}
                        {s.success && !s.error && <span className="text-xs text-brand-success">Gespeichert</span>}
                      </div>
                    </Td>
                  </tr>
                )
              })
            )}
          </tbody>
        </DataTable>
      </div>
      <p className="mt-4 text-sm text-brand-text-muted">
        Gesamt-Spieldauer = 2 × Halbzeit + Pause. Wird für Slot-Zeitberechnung verwendet.
      </p>
    </div>
  )
}
