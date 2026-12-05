import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { FileUser } from 'lucide-react'
import { api } from '../../lib/api'
import { OVERLINE } from '../../lib/typography'
import { aktePath, formatDay, formatHours, type PlayerContext } from '../../lib/playerDevelopment'

/**
 * „Seit der letzten Runde“ in der Bewertungsmatrix (Variante C): Training,
 * Spiele, Eigentraining und Notizen im Zeitraum, damit die Bewertung nicht
 * aus der Erinnerung entsteht. Ohne Spielzuordnung steht das ehrlich da.
 */
export default function PlayerContextBlock({ roundId, memberId, memberName }: { roundId: number; memberId: number; memberName: string }) {
  const [ctx, setCtx] = useState<PlayerContext | null>(null)
  useEffect(() => {
    api.get<PlayerContext>(`/development-rounds/${roundId}/players/${memberId}/context`)
      .then(res => setCtx(res.data?.trainings ? res.data : null))
      .catch(() => setCtx(null))
  }, [roundId, memberId])

  return (
    <section className="p-3 border border-brand-border-subtle rounded-lg text-sm" aria-label="Seit der letzten Runde">
      <div className="flex items-center justify-between gap-2">
        <div className={OVERLINE}>
          Seit der letzten Runde{ctx ? ` (${formatDay(ctx.since)} – ${formatDay(ctx.until)})` : ''}
        </div>
        <Link to={aktePath(memberId)} className="inline-flex items-center gap-1 text-brand-text-muted hover:text-brand-text" aria-label={`Spielerakte ${memberName}`}>
          <FileUser className="w-4 h-4" /> Akte
        </Link>
      </div>
      {ctx && (
        <>
          <ul className="flex flex-wrap gap-x-4 gap-y-1 mt-1 text-brand-text">
            <li>Training {ctx.trainings.attended} von {ctx.trainings.total}</li>
            <li>{ctx.games ? `${ctx.games.played} Spiele · ${ctx.games.goals} Tore` : 'keine Spielstatistik'}</li>
            <li>Eigentraining {ctx.diary.sessions}× · {formatHours(ctx.diary.minutes)}</li>
          </ul>
          {ctx.notes.length > 0 && (
            <ul className="mt-2 space-y-1">
              {ctx.notes.map(n => (
                <li key={n.id} className="text-brand-text">
                  <span className="text-brand-text-muted">{formatDay(n.noted_on)}{n.competency ? ` · ${n.competency}` : ''}:</span> {n.text}
                </li>
              ))}
            </ul>
          )}
        </>
      )}
    </section>
  )
}
