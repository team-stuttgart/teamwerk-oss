import { Link } from 'react-router-dom'
import { Pencil, Timer } from 'lucide-react'
import { Button, Card, Stamp } from './ui'
import { SECTION_TITLE, OVERLINE } from '../lib/typography'
import { useScoreboard } from '../hooks/useScoreboard'
import { formatClock, KIND_LABEL, type ScoreboardState } from '../lib/scoreboard'

// Karte „Anzeigetafel“ auf der Termin-Detailseite eines Trainingsspiels
// (Change trainingsspiel-scoreboard). Sie steht dort, wo bei Verbandsspielen der
// Spielbericht steht: alle mit Zugriff sehen den Stand live, der Zeitnehmer
// bedient von hier aus die Vollbild-Tafel.

/** Stand nach jedem Tor im Verlauf („5 : 4“), zurückgenommene Ereignisse zählen nicht. */
function runningScores(state: ScoreboardState): Map<number, string> {
  const out = new Map<number, string>()
  let home = 0
  let away = 0
  for (const e of state.events) {
    if (e.undone) continue
    if (e.kind === 'goal' || e.kind === 'seven_m_goal') {
      if (e.side === 'home') home++
      else away++
      out.set(e.id, `${home} : ${away}`)
    }
  }
  return out
}

export default function ScoreboardPanel({ gameId }: { gameId: number }) {
  const sb = useScoreboard(gameId)
  const { state } = sb
  if (sb.loading || !state) return null

  const canWrite = state.can_operate && !state.closed
  const tafel = `/termine/spiel/${gameId}/tafel`

  if (!state.exists) {
    // Keine Tafel: nur wer sie einrichten darf, sieht einen Hinweis.
    if (!canWrite) return null
    return (
      <Card className="p-6">
        <h2 className={SECTION_TITLE}>Anzeigetafel</h2>
        <p className="mt-2 text-sm text-brand-text-muted">
          Für dieses Trainingsspiel ist noch keine Tafel eingerichtet. Sie ist optional.
        </p>
        <Link to={`${tafel}?konfig=1`} className="contents">
          <Button className="mt-4 inline-flex items-center gap-2"><Timer className="w-5 h-5" /> Anzeigetafel einrichten</Button>
        </Link>
      </Card>
    )
  }

  const scores = runningScores(state)
  const name = (side: 'home' | 'away') => (side === 'home' ? state.home_name : state.away_name)
  const periodName = new Map(state.periods.map(p => [p.id, p.name]))
  const current = state.periods.find(p => p.id === state.current_period_id)
  const events = state.events.filter(e => !e.undone).slice(-8).reverse()

  return (
    <Card className="p-6">
      <div className="flex items-center justify-between gap-2">
        <h2 className={SECTION_TITLE}>Anzeigetafel</h2>
        {state.closed ? <Stamp tone="muted">Abgeschlossen</Stamp>
          : state.clock_running ? <Stamp tone="danger">Läuft</Stamp>
          : <Stamp tone="muted">Trainingsspiel</Stamp>}
      </div>

      {!state.closed && current && (
        <p className={`${OVERLINE} mt-4 text-center`}>
          {current.name}{state.clock_running ? ` · ${formatClock(sb.clockSec)}` : ''}
        </p>
      )}
      <div className="mt-2 grid grid-cols-[1fr_auto_1fr] items-center gap-3 text-center">
        <p className="text-sm font-semibold text-brand-text">{state.home_name}</p>
        <p className="text-4xl font-extrabold tabular-nums text-brand-text" aria-label="Spielstand">
          {state.home.score} : {state.away.score}
        </p>
        <p className="text-sm font-semibold text-brand-text">{state.away_name}</p>
      </div>

      <p className={`${OVERLINE} mt-5 mb-2`}>Abschnitte</p>
      <ul className="divide-y divide-brand-border-subtle border-y border-brand-border-subtle">
        {state.periods.map(p => (
          <li key={p.id} className="flex items-center justify-between py-2 text-sm text-brand-text">
            <span>{p.name}{p.minutes ? ` · ${p.minutes} min` : ''}</span>
            <span className="font-semibold tabular-nums">{p.home} : {p.away}</span>
          </li>
        ))}
      </ul>

      {events.length > 0 && (
        <>
          <p className={`${OVERLINE} mt-5 mb-2`}>Verlauf</p>
          <ul className="space-y-1 text-sm text-brand-text">
            {events.map(e => (
              <li key={e.id} className="flex gap-3">
                <span className="w-12 tabular-nums text-brand-text-muted">{formatClock(e.clock_sec)}</span>
                <span className="flex-1 min-w-0 truncate">{name(e.side)} · {KIND_LABEL[e.kind]}</span>
                <span className="tabular-nums text-brand-text-muted">{scores.get(e.id) ?? periodName.get(e.period_id)}</span>
              </li>
            ))}
          </ul>
        </>
      )}

      {state.operator && !state.closed && (
        <p className="mt-4 text-sm text-brand-text-muted">Zeitnehmer: {state.operator.name}</p>
      )}

      {canWrite && (
        <div className="mt-5 flex flex-wrap gap-2">
          <Link to={tafel} className="contents">
            <Button className="inline-flex items-center gap-2"><Timer className="w-5 h-5" /> Tafel öffnen</Button>
          </Link>
          <Link to={`${tafel}?konfig=1`} className="contents">
            <Button variant="secondary" className="inline-flex items-center gap-2"><Pencil className="w-5 h-5" /> Abschnitte ändern</Button>
          </Link>
        </div>
      )}
    </Card>
  )
}
