import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { Check, ChevronLeft, Pause, Play, Plus, SkipForward, Undo2, X } from 'lucide-react'
import { useScoreboard } from '../hooks/useScoreboard'
import ScoreboardConfigSheet from '../components/ScoreboardConfigSheet'
import { Stamp } from '../components/ui'
import { formatClock, type EventKind, type Side, type SideStats } from '../lib/scoreboard'

// Vollbild-Anzeigetafel eines Trainingsspiels (Change trainingsspiel-scoreboard).
// Bedient der Zeitnehmer; wer nur lesen darf, sieht dieselbe Tafel ohne Tasten.

const HALF_BTN = 'flex h-11 items-center justify-center gap-2 border border-brand-white/40 text-sm font-semibold disabled:opacity-40'

function SideColumn({
  name, stats, side, onEvent, disabled,
}: { name: string; stats: SideStats; side: Side; onEvent: (side: Side, kind: EventKind) => void; disabled: boolean }) {
  const fire = (kind: EventKind) => () => onEvent(side, kind)
  return (
    <div className="border-2 border-brand-white/30 p-2 text-center" data-side={side}>
      <p className="truncate text-sm font-semibold">{name}</p>
      <p className="text-6xl font-extrabold tabular-nums leading-tight" aria-label={`Stand ${name}`}>{stats.score}</p>
      <p className="text-xs text-brand-white/70">
        7m {stats.seven_m_goals}/{stats.seven_m_attempts} · Gelb {stats.yellow} · 2 min {stats.two_min} · Rot {stats.red} · Blau {stats.blue}
      </p>
      {!disabled && (
        <>
          <button type="button" onClick={fire('goal')} className="mt-2 flex h-14 w-full items-center justify-center gap-2 bg-brand-accent text-brand-ink font-extrabold text-lg">
            <Plus className="w-6 h-6" /> Tor
          </button>
          <div className="mt-2 grid grid-cols-2 gap-2">
            <button type="button" onClick={fire('seven_m_goal')} className={HALF_BTN} aria-label="7m getroffen"><Check className="w-4 h-4" /> 7m</button>
            <button type="button" onClick={fire('seven_m_miss')} className={HALF_BTN} aria-label="7m nicht getroffen"><X className="w-4 h-4" /> 7m</button>
          </div>
          <div className="mt-2 grid grid-cols-2 gap-2">
            <button type="button" onClick={fire('yellow')} className={HALF_BTN}><span className="h-4 w-3 bg-brand-accent" /> Gelb</button>
            <button type="button" onClick={fire('two_min')} className={HALF_BTN}>2 min</button>
            <button type="button" onClick={fire('red')} className={HALF_BTN}><span className="h-4 w-3 bg-brand-danger" /> Rot</button>
            <button type="button" onClick={fire('blue')} className={HALF_BTN}><span className="h-4 w-3 bg-brand-blue" /> Blau</button>
          </div>
          <button type="button" onClick={fire('timeout')} className={`${HALF_BTN} mt-2 w-full`}>Timeout</button>
        </>
      )}
    </div>
  )
}

export default function ScoreboardPage() {
  const { id } = useParams()
  const gameId = Number(id)
  const [query] = useSearchParams()
  const navigate = useNavigate()
  const sb = useScoreboard(gameId)
  const [configOpen, setConfigOpen] = useState(query.get('konfig') === '1')
  const { state } = sb

  // Bildschirm anlassen, solange die Tafel offen ist (Hallenlicht, kein Sperrbildschirm).
  useEffect(() => {
    let lock: WakeLockSentinel | null = null
    let cancelled = false
    navigator.wakeLock?.request('screen').then(l => {
      if (cancelled) void l.release()
      else lock = l
    }).catch(() => {})
    return () => { cancelled = true; void lock?.release() }
  }, [])

  const back = `/termine/spiel/${gameId}`
  if (sb.loading) return <div className="min-h-dvh bg-brand-ink" />
  if (!state) {
    return (
      <div className="min-h-dvh bg-brand-ink p-4 text-brand-white">
        <Link to={back} className="inline-flex items-center gap-1 text-sm"><ChevronLeft className="w-5 h-5" /> Termin</Link>
        <p className="mt-6 text-sm">{sb.error ?? 'Die Tafel ist nicht verfügbar.'}</p>
      </div>
    )
  }

  const period = state.periods.find(p => p.id === state.current_period_id)
  const periodIdx = period ? state.periods.indexOf(period) : -1
  const canWrite = state.can_operate && !state.closed
  const setupNeeded = canWrite && !state.exists
  const foreignOperator = state.operator && !state.operator.mine && state.operator.active

  return (
    <>
      <div className="flex min-h-dvh flex-col bg-brand-ink text-brand-white">
        <div className="flex items-center justify-between px-4 pt-4">
          <Link to={back} className="inline-flex items-center gap-1 text-sm text-brand-white/80" aria-label="Zurück zum Termin">
            <ChevronLeft className="w-5 h-5" /> Termin
          </Link>
          <div className="flex items-center gap-2">
            {sb.pending > 0 && <Stamp tone="warn">{sb.pending} warten auf Verbindung</Stamp>}
            {state.closed ? <Stamp tone="muted">Abgeschlossen</Stamp> : <Stamp tone="accent">Trainingsspiel</Stamp>}
          </div>
        </div>

        {setupNeeded ? (
          <div className="mt-10 px-4 text-center">
            <p className="text-lg font-semibold">Die Tafel ist noch nicht eingerichtet.</p>
            <p className="mt-1 text-sm text-brand-white/70">Wähle die Spielabschnitte, dann geht es los.</p>
            <button type="button" onClick={() => setConfigOpen(true)} className="mt-5 h-14 bg-brand-accent px-6 text-lg font-extrabold text-brand-ink">Abschnitte einstellen</button>
          </div>
        ) : !state.exists ? (
          <p className="mt-10 px-4 text-center text-sm">Für dieses Spiel gibt es keine Anzeigetafel.</p>
        ) : (
          <>
            <p className="mt-3 text-center text-sm font-semibold uppercase tracking-wide text-brand-white/70">
              {period ? `${period.name} (${periodIdx + 1} von ${state.periods.length})` : 'Spiel'}
              {period?.minutes ? ` · Ende ${formatClock(period.minutes * 60)}` : ''}
            </p>
            <p className="mt-1 text-center text-7xl font-extrabold tabular-nums leading-none text-brand-accent" aria-label="Spielzeit">
              {formatClock(sb.clockSec)}
            </p>

            {foreignOperator && (
              <div className="mx-4 mt-3 flex items-center justify-between gap-3 border border-brand-white/40 p-2 text-sm">
                <span>{state.operator!.name} bedient die Tafel.</span>
                {state.can_take_over && (
                  <button type="button" onClick={() => void sb.claim()} className="h-9 bg-brand-accent px-3 font-bold text-brand-ink">Übernehmen</button>
                )}
              </div>
            )}
            {sb.error && (
              <p role="alert" className="mx-4 mt-3 border border-brand-danger p-2 text-sm text-brand-white" onClick={sb.clearError}>{sb.error}</p>
            )}

            <div className="mt-3 grid grid-cols-2 gap-3 px-4">
              <SideColumn name={state.home_name} stats={state.home} side="home" onEvent={sb.addEvent} disabled={!canWrite} />
              <SideColumn name={state.away_name} stats={state.away} side="away" onEvent={sb.addEvent} disabled={!canWrite} />
            </div>

            {canWrite && (
              <div className="mt-auto grid grid-cols-3 gap-3 p-4 pb-6">
                {state.clock_running ? (
                  <button type="button" onClick={() => void sb.stopClock()} className="flex h-14 items-center justify-center gap-2 bg-brand-danger font-extrabold"><Pause className="w-5 h-5" /> Stopp</button>
                ) : (
                  <button type="button" onClick={() => void sb.startClock()} className="flex h-14 items-center justify-center gap-2 bg-brand-accent font-extrabold text-brand-ink"><Play className="w-5 h-5" /> Start</button>
                )}
                <button type="button" onClick={() => void sb.undoLast()} className="flex h-14 items-center justify-center gap-2 border-2 border-brand-white/40 font-semibold"><Undo2 className="w-5 h-5" /> Zurück</button>
                <button type="button" onClick={() => void sb.nextPeriod()} disabled={periodIdx >= state.periods.length - 1} className="flex h-14 items-center justify-center gap-2 border-2 border-brand-white/40 font-semibold disabled:opacity-40"><SkipForward className="w-5 h-5" /> Abschnitt</button>
              </div>
            )}
            {canWrite && (
              <button type="button" onClick={() => setConfigOpen(true)} className="mx-4 mb-4 h-9 text-xs text-brand-white/60">Abschnitte und Namen ändern</button>
            )}
          </>
        )}
      </div>

      {/* Außerhalb des dunklen Containers, sonst erbt das Blatt die weiße Schrift. */}
      {configOpen && canWrite && (
        <ScoreboardConfigSheet
          open
          state={state}
          busy={sb.busy}
          onClose={() => { setConfigOpen(false); if (query.get('konfig')) navigate(`/termine/spiel/${gameId}/tafel`, { replace: true }) }}
          onSave={sb.configure}
        />
      )}
    </>
  )
}
