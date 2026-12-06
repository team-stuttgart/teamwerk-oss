import { useCallback, useEffect, useState } from 'react'
import { ArrowDownRight, ArrowRight, ArrowUpRight, Plus } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { OVERLINE } from '../../lib/typography'
import { Button, ListRow } from '../ui'
import PersonChip from '../PersonChip'
import { AkteLink, RosterHeading, RosterRow, RosterStamp, RosterTable } from '../RosterTable'
import { useAuth } from '../../contexts/AuthContext'
import { RoundForm, RoundView, StatusStamp } from './RoundManager'
import {
  formatAverage, formatDay, trendOf,
  type KaderPlayer, type KaderRounds,
} from '../../lib/playerDevelopment'

const TREND_ICON = {
  up: <ArrowUpRight className="w-4 h-4" aria-label="besser als die Vorrunde" />,
  down: <ArrowDownRight className="w-4 h-4" aria-label="schwächer als die Vorrunde" />,
  flat: <ArrowRight className="w-4 h-4" aria-label="wie in der Vorrunde" />,
}

/**
 * Reiter „Entwicklung“ in Mein Team (Changes spielerentwicklung-integration
 * und -integriert): offene Runde mit eigenem Fortschritt, je Spieler Ø der
 * jüngsten Runde, Trend gegen die vorherige abgeschlossene Runde und aktuelles
 * Ziel, darunter alle Runden der Mannschaft. Hier wird jede Runde angelegt,
 * geöffnet, bewertet, abgeschlossen und gelöscht; `roundId` (aus `?runde=`)
 * öffnet eine Runde direkt. Nur für Nutzer mit spielerentwicklung im Kader
 * (bzw. vereinsweit); der Aufrufer blendet den Reiter sonst aus.
 */
export default function TeamDevelopmentTab({ kaderId, roundId = 0, onRound }: {
  kaderId: number
  roundId?: number
  onRound: (id: number | null) => void
}) {
  const { user } = useAuth()
  const [data, setData] = useState<KaderRounds | null>(null)
  const [error, setError] = useState('')
  const [creating, setCreating] = useState(false)

  const load = useCallback(() => {
    api.get<KaderRounds>(`/kader/${kaderId}/development-rounds`)
      .then(res => { setData(res.data); setError('') })
      .catch(e => setError(errorMessage(e, 'Die Entwicklung konnte nicht geladen werden.')))
  }, [kaderId])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'player-development') load() })

  if (roundId) return <RoundView key={roundId} roundId={roundId} onBack={() => onRound(null)} />
  if (error) return <p className="text-sm text-brand-danger">{error}</p>
  if (!data) return <div className="h-20 bg-brand-border-subtle rounded-lg animate-pulse" />

  const open = data.rounds.find(r => r.status === 'open')
  const latest = data.rounds[0]
  const own = data.players.filter(p => p.own_assessed).length

  const row = (p: KaderPlayer) => {
    const trend = trendOf(p.average, p.previous_average)
    return (
      <RosterRow
        key={p.member_id}
        jersey={p.jersey_number}
        me={user != null && p.user_id === user.id}
        trailing={(
          <span className="inline-flex items-center gap-1.5 text-brand-text">
            <span className="tabular-nums" aria-label={`Durchschnitt ${formatAverage(p.average)}`}>
              Ø {formatAverage(p.average)}
            </span>
            {trend && <span className="text-brand-text-muted">{TREND_ICON[trend]}</span>}
          </span>
        )}
      >
        <PersonChip userId={p.user_id || undefined} name={p.name} />
        <AkteLink memberId={p.member_id} name={p.name} tab="entwicklung" />
        {p.current_goal && <RosterStamp>Ziel: {p.current_goal}</RosterStamp>}
      </RosterRow>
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
          <Button variant="small" onClick={() => onRound(open.id)}>
            {data.can_write ? 'Bewerten' : 'Ansehen'}
          </Button>
        </div>
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-brand-text-muted">
            {latest ? `Letzte Runde: ${latest.title} (${formatDay(latest.held_on)})` : 'Noch keine Bewertungsrunde.'}
          </p>
          {data.can_write && (
            <Button variant="small" onClick={() => setCreating(true)}>
              <span className="inline-flex items-center gap-1"><Plus className="w-4 h-4" />Neue Runde</span>
            </Button>
          )}
        </div>
      )}
      {data.players.length === 0 ? (
        <p className="text-sm text-brand-text-muted">Keine Spieler im Kader.</p>
      ) : (
        <div>
          {data.players.some(p => !p.extended) && (
            <RosterTable header>
              {data.players.filter(p => !p.extended).map(row)}
            </RosterTable>
          )}
          {data.players.some(p => p.extended) && (
            <div className="mt-5">
              <RosterHeading>Erweiterter Kader</RosterHeading>
              <RosterTable>
                {data.players.filter(p => p.extended).map(row)}
              </RosterTable>
            </div>
          )}
        </div>
      )}
      {data.rounds.length > 0 && (
        <div>
          <div className={`${OVERLINE} mb-1`}>Alle Runden</div>
          <div className="-mx-5">
            {data.rounds.map(r => (
              <ListRow
                key={r.id}
                title={r.title}
                subtitle={`${formatDay(r.held_on)} · ${r.assessed_players} von ${data.players.length} Spielern bewertet · ${r.assessments} Bewertungen`}
                trailing={<StatusStamp status={r.status} />}
                onClick={() => onRound(r.id)}
              />
            ))}
          </div>
        </div>
      )}
      {creating && (
        <RoundForm
          initial={null}
          onClose={() => setCreating(false)}
          onSubmit={async v => {
            const res = await api.post<{ id: number }>(`/kader/${kaderId}/development-rounds`, v)
            setCreating(false)
            onRound(res.data.id)
          }}
        />
      )}
    </div>
  )
}
