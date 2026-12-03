import { useCallback, useEffect, useState } from 'react'
import { Archive, ArchiveRestore, ChevronDown, ChevronUp, Pencil, Plus, Trash2 } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { SECTION_TITLE } from '../../lib/typography'
import { BTN_SMALL, BTN_SMALL_DANGER } from '../../lib/buttonStyles'
import { Button, Card, Field, Input, Sheet, Stamp, Textarea } from '../ui'
import type { Competency } from '../../lib/playerDevelopment'

interface Draft {
  id: number | null
  label: string
  description: string
}

/**
 * Pflege des Kompetenzprofils (nur mit `competencies_manage`): anlegen,
 * bearbeiten, sortieren, archivieren, löschen. Neue Runden übernehmen die
 * aktiven Kompetenzen in dieser Reihenfolge; bestehende Runden bleiben.
 */
export default function CompetencyManager() {
  const [items, setItems] = useState<Competency[]>([])
  const [draft, setDraft] = useState<Draft | null>(null)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<{ items: Competency[] }>('/competencies', { params: { archived: 1 } })
      .then(res => setItems(res.data.items))
      .catch(e => setError(errorMessage(e, 'Die Kompetenzen konnten nicht geladen werden.')))
  }, [])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'player-development') load() })

  const active = items.filter(c => !c.archived)
  const archived = items.filter(c => c.archived)

  async function run(fn: () => Promise<unknown>, fallback: string) {
    setError('')
    try {
      await fn()
      load()
      return true
    } catch (e) {
      setError(errorMessage(e, fallback))
      return false
    }
  }

  function move(index: number, delta: number) {
    const ids = active.map(c => c.id)
    const target = index + delta
    if (target < 0 || target >= ids.length) return
    ;[ids[index], ids[target]] = [ids[target], ids[index]]
    void run(() => api.put('/competencies/order', { ids }), 'Die Reihenfolge konnte nicht gespeichert werden.')
  }

  async function saveDraft() {
    if (!draft) return
    setSaving(true)
    const body = { label: draft.label, description: draft.description }
    const ok = await run(
      () => draft.id === null ? api.post('/competencies', body) : api.put(`/competencies/${draft.id}`, body),
      'Die Kompetenz konnte nicht gespeichert werden.',
    )
    setSaving(false)
    if (ok) setDraft(null)
  }

  function remove(c: Competency) {
    if (!window.confirm(`Kompetenz „${c.label}“ löschen?`)) return
    void run(() => api.delete(`/competencies/${c.id}`), 'Die Kompetenz konnte nicht gelöscht werden.')
  }

  const row = (c: Competency, index: number) => (
    <li key={c.id} className="flex items-center gap-2 py-2">
      <div className="flex-1 min-w-0">
        <div className="font-medium text-brand-text truncate">{c.label}</div>
        {c.description && <div className="text-sm text-brand-text-muted truncate">{c.description}</div>}
      </div>
      {!c.archived && (
        <>
          <button type="button" className={BTN_SMALL} aria-label={`${c.label} nach oben`} disabled={index === 0} onClick={() => move(index, -1)}>
            <ChevronUp className="w-4 h-4" />
          </button>
          <button type="button" className={BTN_SMALL} aria-label={`${c.label} nach unten`} disabled={index === active.length - 1} onClick={() => move(index, 1)}>
            <ChevronDown className="w-4 h-4" />
          </button>
        </>
      )}
      <button type="button" className={BTN_SMALL} aria-label={`${c.label} bearbeiten`} onClick={() => setDraft({ id: c.id, label: c.label, description: c.description })}>
        <Pencil className="w-4 h-4" />
      </button>
      <button
        type="button" className={BTN_SMALL}
        aria-label={c.archived ? `${c.label} wiederherstellen` : `${c.label} archivieren`}
        onClick={() => void run(() => api.put(`/competencies/${c.id}`, { archived: !c.archived }), 'Die Kompetenz konnte nicht geändert werden.')}
      >
        {c.archived ? <ArchiveRestore className="w-4 h-4" /> : <Archive className="w-4 h-4" />}
      </button>
      {!c.used && (
        <button type="button" className={BTN_SMALL_DANGER} aria-label={`${c.label} löschen`} onClick={() => remove(c)}>
          <Trash2 className="w-4 h-4" />
        </button>
      )}
    </li>
  )

  return (
    <Card className="p-6">
      <div className="flex items-center justify-between gap-2 mb-1">
        <h2 className={SECTION_TITLE}>Kompetenzprofil</h2>
        <Button variant="small" onClick={() => setDraft({ id: null, label: '', description: '' })}>
          <Plus className="w-4 h-4" /> Kompetenz
        </Button>
      </div>
      <p className="text-sm text-brand-text-muted mb-3">
        Gilt für den ganzen Verein. Neue Bewertungsrunden übernehmen die aktiven Kompetenzen in dieser Reihenfolge;
        bestehende Runden bleiben unverändert. Benutzte Kompetenzen lassen sich nur archivieren.
      </p>
      {error && (
        <div className="mb-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      <ul className="divide-y divide-brand-border-subtle">{active.map(row)}</ul>
      {active.length === 0 && <p className="text-sm text-brand-text-muted">Keine aktive Kompetenz – neue Runden sind so nicht möglich.</p>}
      {archived.length > 0 && (
        <div className="mt-4">
          <Stamp tone="muted">Archiviert</Stamp>
          <ul className="divide-y divide-brand-border-subtle opacity-70">{archived.map(row)}</ul>
        </div>
      )}

      <Sheet
        open={draft !== null}
        title={draft?.id === null ? 'Kompetenz anlegen' : 'Kompetenz bearbeiten'}
        onClose={() => setDraft(null)}
        footer={(
          <>
            <Button variant="secondary" onClick={() => setDraft(null)} disabled={saving}>Abbrechen</Button>
            <Button onClick={saveDraft} disabled={saving || !draft?.label.trim()}>{saving ? 'Speichert…' : 'Speichern'}</Button>
          </>
        )}
      >
        {draft && (
          <>
            <Field id="competency-label" label="Bezeichnung">
              <Input id="competency-label" maxLength={60} value={draft.label} onChange={e => setDraft({ ...draft, label: e.target.value })} />
            </Field>
            <Field id="competency-description" label="Beschreibung (optional)" hint="Erscheint als Hinweis in der Bewertung.">
              <Textarea id="competency-description" rows={3} maxLength={500} value={draft.description}
                onChange={e => setDraft({ ...draft, description: e.target.value })} />
            </Field>
          </>
        )}
      </Sheet>
    </Card>
  )
}
