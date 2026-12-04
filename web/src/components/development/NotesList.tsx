import { useState } from 'react'
import { Pencil, Trash2 } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { BTN_SMALL, BTN_SMALL_DANGER } from '../../lib/buttonStyles'
import { SUBSECTION_TITLE } from '../../lib/typography'
import { Stamp } from '../ui'
import NoteSheet from './NoteSheet'
import { formatDay, type DevNote } from '../../lib/playerDevelopment'

/** Notizen eines Spielers; eigene lassen sich bearbeiten und löschen. */
export default function NotesList({ notes, memberId, memberName, empty = 'Noch keine Notizen.' }: {
  notes: DevNote[]
  memberId: number
  memberName: string
  empty?: string
}) {
  const [editing, setEditing] = useState<DevNote | null>(null)
  const [error, setError] = useState('')

  async function remove(n: DevNote) {
    if (!window.confirm('Notiz löschen?')) return
    setError('')
    try {
      await api.delete(`/development-notes/${n.id}`)
    } catch (e) {
      setError(errorMessage(e, 'Die Notiz konnte nicht gelöscht werden.'))
    }
  }

  if (notes.length === 0) return <p className="text-sm text-brand-text-muted">{empty}</p>
  return (
    <>
      {error && <p className="text-sm text-brand-danger mb-2">{error}</p>}
      <ul className="divide-y divide-brand-border-subtle">
        {notes.map(n => (
          <li key={n.id} className="py-2 flex gap-2">
            <div className="flex-1 min-w-0">
              <h3 className={SUBSECTION_TITLE}>
                {formatDay(n.noted_on)}{n.event ? ` · ${n.event}` : ''} · {n.author_name}
              </h3>
              <p className="text-brand-text whitespace-pre-line">{n.text}</p>
              {n.competency && <Stamp tone="neutral" className="mt-1">{n.competency}</Stamp>}
            </div>
            {n.own && (
              <div className="flex items-start gap-1">
                <button type="button" className={BTN_SMALL} aria-label="Notiz bearbeiten" onClick={() => setEditing(n)}>
                  <Pencil className="w-4 h-4" />
                </button>
                <button type="button" className={BTN_SMALL_DANGER} aria-label="Notiz löschen" onClick={() => remove(n)}>
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            )}
          </li>
        ))}
      </ul>
      <NoteSheet
        target={editing ? { memberId, memberName } : null}
        note={editing}
        onClose={() => setEditing(null)}
      />
    </>
  )
}
