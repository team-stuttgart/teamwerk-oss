import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowDownRight, ArrowRight, ArrowUpRight, ChevronRight } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { OVERLINE } from '../../lib/typography'
import { Button, ListRow, Stamp } from '../ui'
import {
  aktePath, formatAverage, formatDay, trendOf,
  type KaderPlayer, type KaderRounds,
} from '../../lib/playerDevelopment'

const TREND_ICON = {
  up: <ArrowUpRight className="w-4 h-4" aria-label="besser als die Vorrunde" />,
  down: <ArrowDownRight className="w-4 h-4" aria-label="schwächer als die Vorrunde" />,
  flat: <ArrowRight className="w-4 h-4" aria-label="wie in der Vorrunde" />,
}

/**
 * Reiter „Entwicklung“ in Mein Team (Change spielerentwicklung-integration):
 * offene Runde mit eigenem Fortschritt, je Spieler Ø der jüngsten Runde,
 * Trend gegen die vorherige abgeschlossene Runde und aktuelles Ziel. Nur für
 * Nutzer mit spielerentwicklung im Kader; der Aufrufer blendet den Reiter
 * sonst aus.
 */
export default function TeamDevelopmentTab({ kaderId }: { kaderId: number }) {
  const navigate = useNavigate()
  const [data, setData] = useState<KaderRounds | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<KaderRounds>(`/kader/${kaderId}/development-rounds`)
      .then(res => { setData(res.data); setError('') })
      .catch(e => setError(errorMessage(e, 'Die Entwicklung konnte nicht geladen werden.')))
  }, [kaderId])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'player-development') load() })

  if (error) return <p className="text-sm text-brand-danger">{error}</p>
  if (!data) return <div className="h-20 bg-brand-border-subtle rounded-lg animate-pulse" />

  const open = data.rounds.find(r => r.status === 'open')
  const latest = data.rounds[0]
  const own = data.players.filter(p => p.own_assessed).length
  const roundUrl = (id: number) => `/spielerentwicklung?kader=${kaderId}&runde=${id}`

  const row = (p: KaderPlayer) => {
    const trend = trendOf(p.average, p.previous_average)
    return (
      <ListRow
        key={p.member_id}
        onClick={() => navigate(aktePath(p.member_id, 'entwicklung'))}
        leading={<span className="w-6 text-sm text-brand-text-muted tabular-nums">{p.jersey_number ?? '–'}</span>}
        title={p.name}
        subtitle={p.current_goal ? `Ziel: ${p.current_goal}` : (p.position || 'Kein Ziel gesetzt')}
        trailing={(
          <span className="flex items-center gap-2 text-sm">
            <span className="tabular-nums font-medium text-brand-text" aria-label={`Durchschnitt ${formatAverage(p.average)}`}>
              Ø {formatAverage(p.average)}
            </span>
            {trend && <span className="text-brand-text-muted">{TREND_ICON[trend]}</span>}
            <ChevronRight className="w-4 h-4 text-brand-text-subtle" />
          </span>
        )}
      />
    )
  }

  return (
    <div className="space-y-4">
      {open ? (
        <div className="p-3 border border-brand-border-subtle rounded-lg flex flex-wrap items-center justify-between gap-3">
          <div>
            <div className={OVERLINE}>Offene Runde</div>
            <div className="font-medium text-brand-text">{open.title} · {formatDay(open.held_on)}</div>
            <div className="text-sm text-brand-text-muted">du: {own} von {data.players.length} bewertet</div>
          </div>
          <Button variant="small" onClick={() => navigate(roundUrl(open.id))}>
            {data.can_write ? 'Bewerten' : 'Ansehen'}
          </Button>
        </div>
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-brand-text-muted">
            {latest ? `Letzte Runde: ${latest.title} (${formatDay(latest.held_on)})` : 'Noch keine Bewertungsrunde.'}
          </p>
          {data.can_write && (
            <Button variant="small" onClick={() => navigate(`/spielerentwicklung?kader=${kaderId}`)}>Neue Runde</Button>
          )}
        </div>
      )}
      {data.players.length === 0 ? (
        <p className="text-sm text-brand-text-muted">Keine Spieler im Kader.</p>
      ) : (
        <div className="-mx-5">
          {data.players.filter(p => !p.extended).map(row)}
          {data.players.some(p => p.extended) && (
            <>
              <div className="px-5 pt-3"><Stamp tone="muted">Erweiterter Kader</Stamp></div>
              {data.players.filter(p => p.extended).map(row)}
            </>
          )}
        </div>
      )}
    </div>
  )
}
