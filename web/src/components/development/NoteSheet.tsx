import { useEffect, useState } from 'react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { Button, Field, Select, Sheet, Textarea } from '../ui'
import type { Competency, DevNote } from '../../lib/playerDevelopment'

export interface NoteTarget {
  memberId: number
  memberName: string
  trainingSessionId?: number
  gameId?: number
}

/**
 * Schnellnotiz anlegen oder (eigene) bearbeiten. Kurz, optional mit
 * Kompetenz; ein Training oder Spiel aus dem Aufrufer wird mitgeschickt.
 */
export default function NoteSheet({ target, note, onClose, onSaved }: {
  target: NoteTarget | null
  note?: DevNote | null
  onClose: () => void
  onSaved?: () => void
}) {
  const [text, setText] = useState('')
  const [competency, setCompetency] = useState('')
  const [competencies, setCompetencies] = useState<Competency[]>([])
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  // Nur beim Öffnen für ein anderes Ziel zurücksetzen, nicht bei jedem Render
  // (Aufrufer bauen `target` als neues Objekt).
  const openKey = target ? `${target.memberId}-${note?.id ?? 'neu'}` : ''
  useEffect(() => {
    if (!target) return
    // eslint-disable-next-line react-hooks/set-state-in-effect -- Formular beim Öffnen vorbelegen
    setText(note?.text ?? '')
    setCompetency(note?.competency_id ? String(note.competency_id) : '')
    setError('')
    api.get<{ items: Competency[] }>('/competencies')
      .then(res => setCompetencies((res.data.items ?? []).filter(c => !c.archived)))
      .catch(() => setCompetencies([]))
    // eslint-disable-next-line react-hooks/exhaustive-deps -- openKey fasst target und note zusammen
  }, [openKey])

  async function save() {
    if (!target) return
    setSaving(true)
    setError('')
    const competency_id = competency ? Number(competency) : null
    try {
      if (note) {
        await api.put(`/development-notes/${note.id}`, { text, competency_id })
      } else {
        await api.post(`/members/${target.memberId}/development-notes`, {
          text, competency_id,
          ...(target.trainingSessionId ? { training_session_id: target.trainingSessionId } : {}),
          ...(target.gameId ? { game_id: target.gameId } : {}),
        })
      }
      onSaved?.()
      onClose()
    } catch (e) {
      setError(errorMessage(e, 'Die Notiz konnte nicht gespeichert werden.'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Sheet
      open={target !== null}
      title={target ? `Notiz zu ${target.memberName}` : 'Notiz'}
      onClose={onClose}
      footer={(
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>Abbrechen</Button>
          <Button onClick={save} disabled={saving || !text.trim()}>{saving ? 'Speichert…' : 'Speichern'}</Button>
        </>
      )}
    >
      {error && <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>}
      <Field id="note-text" label="Beobachtung" hint="Nur für den Stab sichtbar, wird nach 12 Monaten gelöscht.">
        <Textarea id="note-text" rows={3} maxLength={500} value={text} onChange={e => setText(e.target.value)} />
      </Field>
      <Field id="note-competency" label="Kompetenz (optional)">
        <Select id="note-competency" value={competency} onChange={e => setCompetency(e.target.value)}>
          <option value="">Keine</option>
          {competencies.map(c => <option key={c.id} value={c.id}>{c.label}</option>)}
        </Select>
      </Field>
    </Sheet>
  )
}
