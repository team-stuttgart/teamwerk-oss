import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api } from '../lib/api'
import { useAuth } from '../contexts/AuthContext'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { errorMessage } from '../lib/errors'
import { SECTION_TITLE } from '../lib/typography'
import { Button, Card, Chip, Field, Input, PageHeader } from '../components/ui'
import MobileCard from '../components/MobileCard'
import ChildProtectionStatus from '../components/ChildProtectionStatus'
import ChildProtectionModal from '../components/ChildProtectionModal'
import {
  KINDS, KIND_LABEL, itemFor,
  type OverviewEntry, type ValidityMonths,
} from '../lib/childProtection'

const TH = 'bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left'
const TD = 'px-4 py-3 text-sm text-brand-text'

/** Gültigkeit je Nachweisart (nur mit child_protection_write). */
function ValiditySettings() {
  const [months, setMonths] = useState<ValidityMonths | null>(null)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<ValidityMonths>('/settings/child-protection')
      .then(res => setMonths(res.data))
      .catch(e => setError(errorMessage(e, 'Die Fristen konnten nicht geladen werden.')))
  }, [])
  useEffect(() => { load() }, [load])

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!months) return
    setError('')
    setSaved(false)
    try {
      await api.put('/settings/child-protection', months)
      setSaved(true)
    } catch (err) {
      setError(errorMessage(err, 'Die Fristen konnten nicht gespeichert werden.'))
    }
  }

  if (!months) return null
  return (
    <Card className="p-6 mt-6">
      <h2 className={`${SECTION_TITLE} mb-1`}>Gültigkeit</h2>
      <p className="text-sm text-brand-text-muted mb-4">
        In Monaten, 0 = unbefristet. Das Führungszeugnis zählt ab dem Ausstellungsdatum.
      </p>
      <form onSubmit={submit} className="grid grid-cols-1 sm:grid-cols-4 gap-3 items-end">
        {KINDS.map(k => (
          <Field key={k} id={`cp-months-${k}`} label={KIND_LABEL[k]}>
            <Input
              id={`cp-months-${k}`} type="number" min={0} max={120} required
              value={months[k]}
              onChange={e => { setSaved(false); setMonths({ ...months, [k]: Number(e.target.value) }) }}
            />
          </Field>
        ))}
        <div className="sm:col-span-4 flex items-center justify-end gap-3">
          {saved && <span className="text-sm text-brand-text-muted">Gespeichert</span>}
          <Button type="submit">Fristen speichern</Button>
        </div>
      </form>
      {error && (
        <div className="mt-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
    </Card>
  )
}

export default function KinderschutzPage() {
  const { hasCapability } = useAuth()
  const canWrite = hasCapability('child_protection_write')
  const [onlyOpen, setOnlyOpen] = useState(false)
  const [items, setItems] = useState<OverviewEntry[] | null>(null)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<number | null>(null)

  const load = useCallback(() => {
    api.get<{ items: OverviewEntry[] }>('/child-protection', { params: onlyOpen ? { open: 1 } : {} })
      .then(res => { setItems(res.data.items); setError('') })
      .catch(e => setError(errorMessage(e, 'Die Übersicht konnte nicht geladen werden.')))
  }, [onlyOpen])

  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'child-protection') load() })

  return (
    <div>
      <PageHeader
        title="Kinderschutz"
        subtitle="Ehrenkodex, Selbstverpflichtung, Führungszeugnis und Schulung aller pflichtigen Personen"
        filters={<Chip selected={onlyOpen} onToggle={() => setOnlyOpen(v => !v)}>Nur offene</Chip>}
      />

      {error && (
        <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}

      {items && items.length === 0 && (
        <p className="text-sm text-brand-text-muted">
          {onlyOpen ? 'Bei allen pflichtigen Personen sind die Nachweise vollständig.' : 'Niemand trägt eine Funktion, die Kinderschutz-Nachweise verlangt.'}
        </p>
      )}

      {items && items.length > 0 && (
        <>
          <div className="sm:hidden">
            {items.map(e => (
              <MobileCard key={e.member_id} title={e.name} subtitle={e.functions.join(', ')} onClick={() => setSelected(e.member_id)}>
                <ul className="mt-2 space-y-1">
                  {KINDS.map(k => (
                    <li key={k} className="flex items-center justify-between gap-2">
                      <span className="text-sm text-brand-text-muted">{KIND_LABEL[k]}</span>
                      <ChildProtectionStatus item={itemFor(e.items, k)} />
                    </li>
                  ))}
                </ul>
              </MobileCard>
            ))}
          </div>
          <Card className="hidden sm:block overflow-hidden">
            <table className="w-full text-sm">
              <thead>
                <tr>
                  <th className={TH}>Name</th>
                  <th className={TH}>Funktionen</th>
                  {KINDS.map(k => <th key={k} className={TH}>{KIND_LABEL[k]}</th>)}
                </tr>
              </thead>
              <tbody className="divide-y divide-brand-border-subtle">
                {items.map(e => (
                  <tr key={e.member_id} className="hover:bg-brand-table-select transition-colors cursor-pointer" onClick={() => setSelected(e.member_id)}>
                    <td className={TD}>
                      <button type="button" className="font-medium text-left hover:underline" onClick={() => setSelected(e.member_id)}>{e.name}</button>
                    </td>
                    <td className={`${TD} text-brand-text-muted`}>{e.functions.join(', ')}</td>
                    {KINDS.map(k => (
                      <td key={k} className={TD}><ChildProtectionStatus item={itemFor(e.items, k)} /></td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </Card>
        </>
      )}

      {canWrite && <ValiditySettings />}

      {selected !== null && (
        <ChildProtectionModal memberId={selected} canWrite={canWrite} onClose={() => setSelected(null)} />
      )}
    </div>
  )
}
