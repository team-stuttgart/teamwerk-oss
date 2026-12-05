import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ChevronDown, ChevronRight, Plus, Target } from 'lucide-react'
import { api } from '../../lib/api'
import { useAuth } from '../../contexts/AuthContext'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { SECTION_TITLE } from '../../lib/typography'
import { Button, Card } from '../ui'
import NoteSheet, { type NoteTarget } from './NoteSheet'
import { aktePath, type TrainingGoal } from '../../lib/playerDevelopment'

export interface EventPlayer {
  member_id: number
  member_name: string
  /** anwesend (erfasst) bzw. zugesagt */
  coming: boolean
}

/**
 * Ziele der Anwesenden (nur Training, mit Leserecht im Kader des Trainings).
 * Der Endpunkt antwortet ohne Recht mit 404; dann bleibt der Abschnitt weg,
 * die Spieler- und Elternsicht des Termins ändert sich nicht.
 */
export function TrainingGoals({ sessionId }: { sessionId: number }) {
  const [goals, setGoals] = useState<TrainingGoal[] | null>(null)
  const { capabilities } = useAuth()
  const canRead = capabilities.includes('player_development_read')
  const load = () => {
    api.get<{ items: TrainingGoal[] }>(`/training-sessions/${sessionId}/development-goals`)
      .then(res => setGoals(res.data?.items ?? []))
      .catch(() => setGoals(null))
  }
  // eslint-disable-next-line react-hooks/exhaustive-deps -- load hängt nur an sessionId
  useEffect(() => { if (canRead) load() }, [sessionId, canRead])
  useLiveUpdates(event => {
    if (canRead && (event === 'player-development' || event === 'attendance-changed' || event === 'trainings')) load()
  })

  if (!canRead || !goals || goals.length === 0) return null
  return (
    <Card className="p-6">
      <h2 className={`${SECTION_TITLE} mb-3 flex items-center gap-2`}><Target className="w-5 h-5" /> Ziele der Anwesenden</h2>
      <ul className="space-y-1.5">
        {goals.map(g => (
          <li key={g.member_id} className="text-sm">
            <Link to={aktePath(g.member_id, 'entwicklung')} className="font-medium text-brand-text hover:underline">{g.name}</Link>
            <span className="text-brand-text-muted">: {g.goal}</span>
          </li>
        ))}
      </ul>
    </Card>
  )
}

/**
 * Schnellnotizen am Termin: je anwesendem bzw. zugesagtem Spieler „+ Notiz“.
 * Nur mit Schreibrecht; das Backend prüft den Kader des Termins.
 */
export function EventNotes({ players, trainingSessionId, gameId }: {
  players: EventPlayer[]
  trainingSessionId?: number
  gameId?: number
}) {
  const { capabilities } = useAuth()
  const [target, setTarget] = useState<NoteTarget | null>(null)
  const [saved, setSaved] = useState<Set<number>>(new Set())
  const [open, setOpen] = useState(false)
  if (!capabilities.includes('player_development_write')) return null
  const coming = players.filter(p => p.coming)
  if (coming.length === 0) return null

  return (
    <Card className="p-6">
      <button type="button" onClick={() => setOpen(o => !o)} aria-expanded={open}
        className="w-full flex items-center justify-between gap-2 text-left">
        <h2 className={SECTION_TITLE}>Notizen zu Spielern</h2>
        {open ? <ChevronDown className="w-5 h-5 text-brand-text-muted" /> : <ChevronRight className="w-5 h-5 text-brand-text-muted" />}
      </button>
      <p className="text-sm text-brand-text-muted mt-1">Kurze Beobachtung festhalten; sie erscheint bei der nächsten Bewertung.</p>
      {open && <ul className="divide-y divide-brand-border-subtle mt-3">
        {coming.map(p => (
          <li key={p.member_id} className="py-1.5 flex items-center justify-between gap-2">
            <span className="text-sm text-brand-text">{p.member_name}</span>
            <Button variant="small" aria-label={`Notiz zu ${p.member_name}`}
              onClick={() => setTarget({ memberId: p.member_id, memberName: p.member_name, trainingSessionId, gameId })}>
              <Plus className="w-4 h-4" /> {saved.has(p.member_id) ? 'Weitere' : 'Notiz'}
            </Button>
          </li>
        ))}
      </ul>}
      <NoteSheet
        target={target}
        onClose={() => setTarget(null)}
        onSaved={() => { if (target) setSaved(prev => new Set(prev).add(target.memberId)) }}
      />
    </Card>
  )
}
