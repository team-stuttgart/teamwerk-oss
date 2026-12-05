import { useEffect, useState, FormEvent } from 'react'
import { X, Plus } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import EditModal from '../EditModal'
import MobileCard from '../MobileCard'
import { useEscapeKey } from '../../lib/useEscapeKey'
import { BTN_PRIMARY, BTN_SECONDARY, INPUT, LABEL, MODAL, TABLE_FRAME } from '../../lib/buttonStyles'
import { ActionsCell, DataTable, Stamp, Th, TBODY, Td, Tr } from '../ui'
import { formatDate } from '../../lib/tableFormat'
import { MODAL_TITLE } from '../../lib/typography'

// Saisons. Bereich Verein (vereinsdaten: write). (Change menue-einstellungen-system)

interface Season {
  id: number
  name: string
  start_date: string
  end_date: string
  is_active: boolean
  is_inaugural: boolean
}

function generateSeasonOptions() {
  const now = new Date()
  const currentYear = now.getFullYear()
  const startYear = now.getMonth() < 6 ? currentYear - 1 : currentYear
  return [0, 1, 2].map(offset => {
    const year = startYear + offset
    return { year, label: `${year}/${String(year + 1).slice(-2)}` }
  })
}

export default function SaisonsSection() {
  const [seasons, setSeasons] = useState<Season[]>([])
  const [loading, setLoading] = useState(false)
  const [loaded, setLoaded] = useState(false)

  // Create modal
  const [showCreate, setShowCreate] = useState(false)
  const [preset, setPreset] = useState('')
  const [createName, setCreateName] = useState('')
  const [createStart, setCreateStart] = useState('')
  const [createEnd, setCreateEnd] = useState('')
  const [createInaugural, setCreateInaugural] = useState(false)
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)

  // Edit modal
  const [editId, setEditId] = useState<number | null>(null)
  const [editName, setEditName] = useState('')
  const [editStart, setEditStart] = useState('')
  const [editEnd, setEditEnd] = useState('')
  const [editActive, setEditActive] = useState(false)
  const [editInaugural, setEditInaugural] = useState(false)
  const [saving, setSaving] = useState(false)

  const [deleting, setDeleting] = useState<number | null>(null)
  const [error, setError] = useState<string | null>(null)

  const load = () => api.get('/seasons').then(r => setSeasons(r.data ?? []))

  useLiveUpdates(event => { if (event === 'settings') load() })

  useEffect(() => {
    if (loaded) return
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    setLoading(true)
    load().finally(() => { setLoading(false); setLoaded(true) })
  }, [loaded])

  const handlePreset = (label: string) => {
    setPreset(label)
    const m = label.match(/(\d{4})\//)
    if (m) {
      const year = parseInt(m[1])
      setCreateName(label)
      setCreateStart(`${year}-07-01`)
      setCreateEnd(`${year + 1}-06-30`)
    }
  }

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault()
    if (!createName || !createStart || !createEnd) return
    setCreating(true)
    setCreateError(null)
    try {
      await api.post('/seasons', { name: createName, start_date: createStart, end_date: createEnd, is_inaugural: createInaugural })
      setShowCreate(false)
      setPreset(''); setCreateName(''); setCreateStart(''); setCreateEnd(''); setCreateInaugural(false)
      await load()
    } catch {
      setCreateError('Saison konnte nicht angelegt werden.')
    } finally {
      setCreating(false)
    }
  }

  const openEdit = (s: Season) => {
    setEditId(s.id)
    setEditName(s.name)
    setEditStart(s.start_date.slice(0, 10))
    setEditEnd(s.end_date.slice(0, 10))
    setEditActive(s.is_active)
    setEditInaugural(s.is_inaugural)
  }

  const handleSaveEdit = async () => {
    if (!editId) return
    setSaving(true)
    try {
      await api.put(`/seasons/${editId}`, { name: editName, start_date: editStart, end_date: editEnd, is_inaugural: editInaugural })
      setEditId(null)
      await load()
    } finally {
      setSaving(false)
    }
  }

  const handleActivate = async (id: number) => {
    await api.put(`/seasons/${id}/activate`, {})
    await load()
  }

  const handleDelete = async (id: number) => {
    if (!confirm('Saison wirklich löschen?')) return
    setDeleting(id)
    setError(null)
    try {
      await api.delete(`/seasons/${id}`)
      await load()
    } catch {
      setError('Saison konnte nicht gelöscht werden.')
    } finally {
      setDeleting(null)
    }
  }

  useEscapeKey(showCreate ? () => setShowCreate(false) : null)

  return (
    <div>
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <span className="text-sm text-brand-text-muted">{seasons.length} Saison{seasons.length !== 1 ? 'en' : ''}</span>
        <button onClick={() => setShowCreate(true)} className={`${BTN_PRIMARY} inline-flex items-center gap-1`}>
          <Plus className="w-3.5 h-3.5" />Saison anlegen
        </button>
      </div>

      {error && (
        <p className="mb-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>
      )}

      {/* Create Modal */}
      {showCreate && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40">
          <div className={`${MODAL} w-full max-w-sm mx-4 flex flex-col max-h-[90vh]`}>
            <div className="flex items-center justify-between px-6 pt-6 pb-4 shrink-0 border-b border-brand-border-subtle">
              <h2 className={MODAL_TITLE}>Neue Saison</h2>
              <button onClick={() => setShowCreate(false)} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
                <X className="w-5 h-5" />
              </button>
            </div>
            <form onSubmit={handleCreate} className="flex flex-col flex-1 min-h-0">
              <div className="overflow-y-auto px-6 py-4 space-y-4 flex-1">
                <div>
                  <label className={LABEL}>Saison</label>
                  <select value={preset} onChange={e => handlePreset(e.target.value)} className={INPUT} required>
                    <option value="">Wählen…</option>
                    {generateSeasonOptions().map(opt => (
                      <option key={opt.year} value={opt.label}>{opt.label}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className={LABEL}>Name</label>
                  <input value={createName} onChange={e => setCreateName(e.target.value)} className={INPUT} required />
                </div>
                <div className="flex gap-3">
                  <div className="flex-1">
                    <label className={LABEL}>Startdatum</label>
                    <input type="date" value={createStart} onChange={e => setCreateStart(e.target.value)} className={INPUT} required />
                  </div>
                  <div className="flex-1">
                    <label className={LABEL}>Enddatum</label>
                    <input type="date" value={createEnd} onChange={e => setCreateEnd(e.target.value)} className={INPUT} required />
                  </div>
                </div>
                <label className="flex items-start gap-2 cursor-pointer select-none">
                  <input type="checkbox" checked={createInaugural} onChange={e => setCreateInaugural(e.target.checked)} className="mt-1" />
                  <span className="text-sm text-brand-text">
                    Erstes Abrechnungsjahr
                    <span className="block text-brand-text-muted">Einmalige Startkonzession: alle Mitglieder zahlen im Beitragslauf nur den halben Beitrag.</span>
                  </span>
                </label>
                {createError && (
                  <p className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{createError}</p>
                )}
              </div>
              <div className="flex gap-2 px-6 py-4 border-t border-brand-border-subtle shrink-0">
                <button type="submit" disabled={creating} className={`flex-1 ${BTN_PRIMARY}`}>
                  {creating ? 'Anlegen…' : 'Anlegen'}
                </button>
                <button type="button" onClick={() => setShowCreate(false)}
                  className={BTN_SECONDARY}>
                  Abbrechen
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Edit Modal */}
      <EditModal
        isOpen={editId !== null}
        title={editActive ? `Bearbeiten: ${editName} (aktiv)` : `Bearbeiten: ${editName}`}
        onClose={() => setEditId(null)}
        onSave={handleSaveEdit}
        isSaving={saving}
      >
        {editActive && (
          <p className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            Das ist die aktive Saison. Datumsänderungen wirken sofort.
          </p>
        )}
        <div>
          <label className={LABEL}>Name</label>
          <input value={editName} onChange={e => setEditName(e.target.value)} className={INPUT} />
        </div>
        <div className="flex gap-3">
          <div className="flex-1">
            <label className={LABEL}>Startdatum</label>
            <input type="date" value={editStart} onChange={e => setEditStart(e.target.value)} className={INPUT} />
          </div>
          <div className="flex-1">
            <label className={LABEL}>Enddatum</label>
            <input type="date" value={editEnd} onChange={e => setEditEnd(e.target.value)} className={INPUT} />
          </div>
        </div>
        <label className="flex items-start gap-2 cursor-pointer select-none">
          <input type="checkbox" checked={editInaugural} onChange={e => setEditInaugural(e.target.checked)} className="mt-1" />
          <span className="text-sm text-brand-text">
            Erstes Abrechnungsjahr
            <span className="block text-brand-text-muted">Einmalige Startkonzession: alle Mitglieder zahlen im Beitragslauf nur den halben Beitrag.</span>
          </span>
        </label>
      </EditModal>

      {/* Mobile: Cards */}
      <div className="sm:hidden space-y-0">
        {loading ? (
          <div className="text-sm text-brand-text-muted py-4">Laden…</div>
        ) : seasons.length === 0 ? (
          <p className="text-sm text-brand-text-subtle text-center py-8 italic">Noch keine Saisons angelegt.</p>
        ) : (
          seasons.map(s => (
            <MobileCard
              key={s.id}
              title={s.name}
              subtitle={`${formatDate(s.start_date)} – ${formatDate(s.end_date)}`}
              badge={s.is_active ? { label: 'aktiv', variant: 'green' } : undefined}
              actions={[
                { label: 'Bearbeiten', onClick: () => openEdit(s) },
                ...(!s.is_active ? [
                  { label: 'Aktivieren', onClick: () => handleActivate(s.id) },
                  { label: 'Löschen', onClick: () => handleDelete(s.id), variant: 'danger' as const },
                ] : []),
              ]}
            />
          ))
        )}
      </div>

      {/* Desktop: Table */}
      <div className={`hidden sm:block ${TABLE_FRAME}`}>
        {loading ? (
          <div className="px-5 py-8 text-sm text-brand-text-muted text-center">Laden…</div>
        ) : seasons.length === 0 ? (
          <p className="text-sm text-brand-text-subtle text-center py-8 italic">Noch keine Saisons angelegt.</p>
        ) : (
          <DataTable card={false}>
            <thead>
              <tr>
                <Th>Name</Th>
                <Th>Zeitraum</Th>
                <Th>Status</Th>
                <Th></Th>
              </tr>
            </thead>
            <tbody className={TBODY}>
              {seasons.map(s => (
                <Tr key={s.id}>
                  <Td strong>{s.name}</Td>
                  <Td muted>
                    {formatDate(s.start_date)} – {formatDate(s.end_date)}
                  </Td>
                  <Td>
                    {s.is_active && (
                      <Stamp tone="ok">aktiv</Stamp>
                    )}
                  </Td>
                  <ActionsCell actions={[
                    { label: 'Bearbeiten', onClick: () => openEdit(s) },
                    ...(s.is_active ? [] : [
                      { label: 'Aktivieren', onClick: () => handleActivate(s.id) },
                      { label: deleting === s.id ? 'Löschen…' : 'Löschen', onClick: () => { if (deleting !== s.id) handleDelete(s.id) }, variant: 'danger' as const },
                    ]),
                  ]} />
                </Tr>
              ))}
            </tbody>
          </DataTable>
        )}
      </div>
    </div>
  )
}
