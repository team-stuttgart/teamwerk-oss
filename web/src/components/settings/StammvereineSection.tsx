import { useEffect, useState } from 'react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import MobileCard from '../MobileCard'
import { errorStatus } from '../../lib/errors'
import { BTN_SMALL, BTN_SMALL_DANGER, CARD, INPUT, TABLE_FRAME } from '../../lib/buttonStyles'
import { DataTable, EmptyRow, Th, Td } from '../ui'

// Stammvereine. Bereich Verein (vereinsdaten: write). (Change menue-einstellungen-system)

type Stammverein = { id: number; name: string; aktiv: boolean; sort_order: number }

export default function StammvereineSection() {
  const [vereine, setVereine] = useState<Stammverein[]>([])
  const [loaded, setLoaded] = useState(false)
  const [neu, setNeu] = useState('')
  const [editId, setEditId] = useState<number | null>(null)
  const [editName, setEditName] = useState('')
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get('/stammvereine?include_inactive=1').then(r => {
      setVereine(r.data.items ?? [])
      setLoaded(true)
    })
  }
  useEffect(() => { if (!loaded) load() }, [loaded])
  useLiveUpdates(event => { if (event === 'stammvereine') load() })

  const add = async () => {
    setError(null)
    const name = neu.trim()
    if (!name) return
    try {
      await api.post('/stammvereine', { name })
      setNeu('')
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? 'Ein Stammverein mit diesem Namen existiert bereits.' : 'Anlegen fehlgeschlagen.')
    }
  }

  const rename = async (id: number) => {
    const name = editName.trim()
    if (!name) return
    setError(null)
    try {
      await api.put(`/stammvereine/${id}`, { name })
      setEditId(null)
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? 'Ein Stammverein mit diesem Namen existiert bereits.' : 'Umbenennen fehlgeschlagen.')
    }
  }

  const toggleAktiv = async (v: Stammverein) => {
    await api.put(`/stammvereine/${v.id}`, { aktiv: !v.aktiv })
    load()
  }

  return (
    <div className="space-y-4 max-w-2xl">
      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      <p className="text-sm text-brand-text-muted">
        Stammvereine stehen auf der Mitgliederseite zur Auswahl. Ist einem aktiven Spieler ein Stammverein
        zugeordnet, gilt im Beitragslauf der ermäßigte Satz (aktiv mit Stammverein).
      </p>

      <div className="flex flex-wrap gap-2 items-end">
        <input
          type="text"
          placeholder="Name des Stammvereins"
          value={neu}
          onChange={e => setNeu(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter') add() }}
          className={`${INPUT} w-auto flex-1 min-w-64`}
        />
        <button type="button" onClick={add} className={BTN_SMALL}>Hinzufügen</button>
      </div>

      {/* Mobile: Cards */}
      <div className="sm:hidden space-y-0">
        {vereine.length === 0 ? (
          <p className="text-sm text-brand-text-muted py-4">Noch keine Stammvereine angelegt.</p>
        ) : (
          vereine.map(v => (
            editId === v.id ? (
              <div key={v.id} className={`${CARD} p-4 mb-3 space-y-3`}>
                <input
                  type="text"
                  value={editName}
                  onChange={e => setEditName(e.target.value)}
                  onKeyDown={e => { if (e.key === 'Enter') rename(v.id) }}
                  className={INPUT}
                  autoFocus
                />
                <div className="flex gap-2 justify-end">
                  <button type="button" onClick={() => setEditId(null)} className="text-xs text-brand-text-muted hover:text-brand-text">Abbrechen</button>
                  <button type="button" onClick={() => rename(v.id)} className={BTN_SMALL}>Speichern</button>
                </div>
              </div>
            ) : (
              <MobileCard
                key={v.id}
                title={v.name}
                subtitle={v.aktiv ? 'Aktiv' : 'Deaktiviert'}
                actions={[
                  { label: 'Umbenennen', onClick: () => { setEditId(v.id); setEditName(v.name) } },
                  v.aktiv
                    ? { label: 'Deaktivieren', onClick: () => toggleAktiv(v), variant: 'danger' as const }
                    : { label: 'Aktivieren', onClick: () => toggleAktiv(v) },
                ]}
              />
            )
          ))
        )}
      </div>

      {/* Desktop: Table */}
      <div className={`hidden sm:block ${TABLE_FRAME}`}>
        <DataTable card={false}>
          <thead>
            <tr>
              <Th>Name</Th>
              <Th>Status</Th>
              <Th align="right">Aktionen</Th>
            </tr>
          </thead>
          <tbody>
            {vereine.length === 0 && (
              <EmptyRow cols={3}>Noch keine Stammvereine angelegt.</EmptyRow>
            )}
            {vereine.map(v => (
              <tr key={v.id} className="border-t border-brand-border-subtle">
                <Td>
                  {editId === v.id ? (
                    <input
                      type="text"
                      value={editName}
                      onChange={e => setEditName(e.target.value)}
                      onKeyDown={e => { if (e.key === 'Enter') rename(v.id) }}
                      className={`${INPUT} w-auto`}
                      autoFocus
                    />
                  ) : (
                    <span className={v.aktiv ? '' : 'text-brand-text-muted line-through'}>{v.name}</span>
                  )}
                </Td>
                <Td muted>{v.aktiv ? 'Aktiv' : 'Deaktiviert'}</Td>
                <Td align="right" nowrap>
                  {editId === v.id ? (
                    <>
                      <button type="button" onClick={() => rename(v.id)} className={`${BTN_SMALL} mr-2`}>Speichern</button>
                      <button type="button" onClick={() => setEditId(null)} className="text-xs text-brand-text-muted hover:text-brand-text">Abbrechen</button>
                    </>
                  ) : (
                    <>
                      <button
                        type="button"
                        onClick={() => { setEditId(v.id); setEditName(v.name) }}
                        className={`${BTN_SMALL} mr-2`}
                      >Umbenennen</button>
                      <button
                        type="button"
                        onClick={() => toggleAktiv(v)}
                        className={v.aktiv ? BTN_SMALL_DANGER : BTN_SMALL}
                      >{v.aktiv ? 'Deaktivieren' : 'Aktivieren'}</button>
                    </>
                  )}
                </Td>
              </tr>
            ))}
          </tbody>
        </DataTable>
      </div>
    </div>
  )
}
