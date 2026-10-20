import { api } from './api'
import { parseServerTime } from './relativeTime'

// Anzeigetafel für Trainingsspiele (Change trainingsspiel-scoreboard).
// Typen spiegeln die Antwort von GET /games/{id}/scoreboard.

export type Side = 'home' | 'away'
export type EventKind = 'goal' | 'seven_m_goal' | 'seven_m_miss' | 'yellow' | 'two_min' | 'red' | 'blue' | 'timeout'

export interface SideStats {
  score: number
  goals: number
  seven_m_goals: number
  seven_m_misses: number
  seven_m_attempts: number
  yellow: number
  two_min: number
  red: number
  blue: number
  timeouts: number
}

export interface ScoreboardPeriod {
  id: number
  position: number
  name: string
  minutes: number | null
  home: number
  away: number
}

export interface ScoreboardEvent {
  id: number
  seq: number
  period_id: number
  clock_sec: number
  side: Side
  kind: EventKind
  undone: boolean
  created_at: string
}

export interface ScoreboardState {
  exists: boolean
  closed: boolean
  can_operate: boolean
  can_take_over: boolean
  game_id: number
  home_name: string
  away_name: string
  periods: ScoreboardPeriod[]
  current_period_id: number | null
  clock_sec: number
  clock_running: boolean
  clock_started_at: string | null
  server_time: string
  home: SideStats
  away: SideStats
  events: ScoreboardEvent[]
  operator: { user_id: number; name: string; mine: boolean; active: boolean } | null
}

export interface PeriodInput {
  id?: number
  name: string
  minutes: number | null
}

export const getScoreboard = (gameId: number) =>
  api.get<ScoreboardState>(`/games/${gameId}/scoreboard`).then(r => r.data)

export const putScoreboard = (gameId: number, body: { home_name?: string; away_name?: string; periods?: PeriodInput[] }) =>
  api.put<ScoreboardState>(`/games/${gameId}/scoreboard`, body).then(r => r.data)

export const postEvent = (gameId: number, body: { side: Side; kind: EventKind; clock_sec?: number }) =>
  api.post<ScoreboardState>(`/games/${gameId}/scoreboard/events`, body).then(r => r.data)

export const undoEvent = (gameId: number, eventId: number) =>
  api.delete<ScoreboardState>(`/games/${gameId}/scoreboard/events/${eventId}`).then(r => r.data)

export const postClock = (gameId: number, action: 'start' | 'stop' | 'next', clockSec?: number) =>
  api.post<ScoreboardState>(`/games/${gameId}/scoreboard/clock`, { action, clock_sec: clockSec }).then(r => r.data)

export const claimScoreboard = (gameId: number) =>
  api.post<ScoreboardState>(`/games/${gameId}/scoreboard/claim`).then(r => r.data)

/** Vorlagen für die Abschnitte; danach beliebig änderbar. */
export interface PeriodTemplate {
  key: string
  label: string
  periods: PeriodInput[]
}

export const PERIOD_TEMPLATES: PeriodTemplate[] = [
  { key: 'halves', label: '2 Halbzeiten', periods: [{ name: 'Halbzeit 1', minutes: 30 }, { name: 'Halbzeit 2', minutes: 30 }] },
  { key: 'thirds', label: '3 Drittel', periods: [1, 2, 3].map(i => ({ name: `Drittel ${i}`, minutes: 20 })) },
  { key: 'quarters', label: '4 Viertel', periods: [1, 2, 3, 4].map(i => ({ name: `Viertel ${i}`, minutes: 15 })) },
  { key: 'free', label: 'Frei', periods: [{ name: 'Abschnitt 1', minutes: 10 }] },
]

/** mm:ss (Minuten können über 59 gehen). */
export function formatClock(totalSec: number): string {
  const s = Math.max(0, Math.floor(totalSec))
  return `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`
}

/**
 * Uhrstand zum Zeitpunkt nowMs. Der Server schickt `server_time` mit, damit
 * eine falsch gehende Geräteuhr den Stand nicht verschiebt: skewMs ist
 * Date.parse(server_time) minus der Geräte-Zeit beim Empfang.
 */
export function clockAt(state: Pick<ScoreboardState, 'clock_sec' | 'clock_running' | 'clock_started_at'>, skewMs: number, nowMs: number): number {
  if (!state.clock_running || !state.clock_started_at) return state.clock_sec
  const started = parseServerTime(state.clock_started_at).getTime()
  return state.clock_sec + Math.max(0, Math.floor((nowMs + skewMs - started) / 1000))
}

export const KIND_LABEL: Record<EventKind, string> = {
  goal: 'Tor',
  seven_m_goal: '7m getroffen',
  seven_m_miss: '7m nicht getroffen',
  yellow: 'Gelb',
  two_min: '2 min',
  red: 'Rot',
  blue: 'Blau',
  timeout: 'Timeout',
}

/** Ereignis, das noch auf eine Verbindung wartet (Funkloch in der Halle). */
export interface PendingEvent {
  side: Side
  kind: EventKind
  clock_sec: number
}

/** Zählt wartende Ereignisse in die Anzeige ein (nur Stand und Zähler). */
export function withPending(state: ScoreboardState, pending: PendingEvent[]): ScoreboardState {
  if (pending.length === 0) return state
  const home = { ...state.home }
  const away = { ...state.away }
  for (const p of pending) {
    const s = p.side === 'home' ? home : away
    switch (p.kind) {
      case 'goal': s.goals++; s.score++; break
      case 'seven_m_goal': s.seven_m_goals++; s.seven_m_attempts++; s.score++; break
      case 'seven_m_miss': s.seven_m_misses++; s.seven_m_attempts++; break
      case 'yellow': s.yellow++; break
      case 'two_min': s.two_min++; break
      case 'red': s.red++; break
      case 'blue': s.blue++; break
      case 'timeout': s.timeouts++; break
    }
  }
  return { ...state, home, away }
}
