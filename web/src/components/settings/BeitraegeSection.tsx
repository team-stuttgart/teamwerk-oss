import { useEffect, useState } from 'react'
import { Trash2 } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { BEITRAGS_KATEGORIEN, kategorieLabel } from '../../lib/beitragsKategorien'
import { BTN_SMALL, CARD, INPUT } from '../../lib/buttonStyles'
import { DataTable, EmptyRow, Th, TBODY, Td, Tr } from '../ui'
import { formatDate, formatEuro } from '../../lib/tableFormat'
import { SUBSECTION_TITLE } from '../../lib/typography'

// Beitragssätze. Bereich Finanzen (/api/fee-rates an finanzen: write). (Change menue-einstellungen-system)

interface BeitragsSatz {
  id: number
  kategorie: string
  betrag_cent: number
  valid_from: string
}

export default function BeitraegeSection() {
  const [saetze, setSaetze] = useState<BeitragsSatz[]>([])
  const [loaded, setLoaded] = useState(false)
  const [forms, setForms] = useState<Record<string, { datum: string; betrag: string }>>({})
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get('/fee-rates').then(r => {
      setSaetze(r.data.items ?? [])
      setLoaded(true)
    })
  }
  useEffect(() => { if (!loaded) load() }, [loaded])
  useLiveUpdates(event => { if (event === 'beitragssatz-changed') load() })

  const add = async (kategorie: string) => {
    setError(null)
    const f = forms[kategorie] ?? { datum: '', betrag: '' }
    const betrag = parseFloat((f.betrag || '').replace(',', '.'))
    if (!f.datum || isNaN(betrag) || betrag <= 0) {
      setError('Bitte gültiges Datum und einen Betrag > 0 angeben.')
      return
    }
    await api.post('/fee-rates', {
      kategorie,
      betrag_cent: Math.round(betrag * 100),
      valid_from: f.datum,
    })
    setForms({ ...forms, [kategorie]: { datum: '', betrag: '' } })
    load()
  }

  const remove = async (s: BeitragsSatz) => {
    setError(null)
    const label = `${formatDate(s.valid_from)} · ${formatEuro(s.betrag_cent)}`
    if (!window.confirm(`Beitragssatz löschen?\n\n${kategorieLabel(s.kategorie)}\n${label}`)) return
    try {
      await api.delete(`/fee-rates/${s.id}`)
      load()
    } catch {
      setError('Löschen fehlgeschlagen.')
    }
  }

  return (
    <div className="space-y-6 max-w-2xl">
      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      {BEITRAGS_KATEGORIEN.map(kat => {
        const rows = saetze
          .filter(s => s.kategorie === kat)
          .sort((a, b) => b.valid_from.slice(0, 10).localeCompare(a.valid_from.slice(0, 10)))
        const f = forms[kat] ?? { datum: '', betrag: '' }
        return (
          <div key={kat} className={`${CARD} px-5 py-4`}>
            <h3 className={`${SUBSECTION_TITLE} mb-3`}>{kategorieLabel(kat)}</h3>
            <DataTable card={false} className="mb-3">
              <thead>
                <tr>
                  <Th>Gültig ab</Th>
                  <Th align="right">Betrag</Th>
                  <Th className="w-8"></Th>
                </tr>
              </thead>
              <tbody className={TBODY}>
                {rows.length === 0 && (
                  <EmptyRow cols={3}>Noch kein Satz hinterlegt.</EmptyRow>
                )}
                {rows.map(s => (
                  <Tr key={s.id}>
                    <Td nowrap>{formatDate(s.valid_from)}</Td>
                    <Td num nowrap>{formatEuro(s.betrag_cent)}</Td>
                    <Td align="right">
                      <button
                        type="button"
                        onClick={() => remove(s)}
                        aria-label="Beitragssatz löschen"
                        className="text-brand-text-muted hover:text-brand-danger transition-colors"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </DataTable>
            <div className="flex flex-wrap gap-2 items-end">
              <input
                type="date"
                value={f.datum}
                onChange={e => setForms({ ...forms, [kat]: { ...f, datum: e.target.value } })}
                className={`${INPUT} w-auto`}
              />
              <input
                type="text"
                inputMode="decimal"
                placeholder="Betrag in €"
                value={f.betrag}
                onChange={e => setForms({ ...forms, [kat]: { ...f, betrag: e.target.value } })}
                className={`${INPUT} w-32`}
              />
              <button type="button" onClick={() => add(kat)} className={BTN_SMALL}>Hinzufügen</button>
            </div>
          </div>
        )
      })}
    </div>
  )
}
