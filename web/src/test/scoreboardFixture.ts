import type { ScoreboardState, SideStats } from '../lib/scoreboard'

export const emptyStats = (over: Partial<SideStats> = {}): SideStats => ({
  score: 0, goals: 0, seven_m_goals: 0, seven_m_misses: 0, seven_m_attempts: 0,
  yellow: 0, two_min: 0, red: 0, blue: 0, timeouts: 0, ...over,
})

/** Eine eingerichtete Tafel mit drei Dritteln, Stand 2:1, die Uhr steht. */
export function scoreboardState(over: Partial<ScoreboardState> = {}): ScoreboardState {
  return {
    exists: true,
    closed: false,
    can_operate: true,
    can_take_over: false,
    game_id: 7,
    home_name: 'Herren 1',
    away_name: 'Auswahl A-Jugend',
    periods: [
      { id: 11, position: 0, name: 'Drittel 1', minutes: 20, home: 2, away: 1 },
      { id: 12, position: 1, name: 'Drittel 2', minutes: 20, home: 0, away: 0 },
      { id: 13, position: 2, name: 'Drittel 3', minutes: 20, home: 0, away: 0 },
    ],
    current_period_id: 11,
    clock_sec: 754,
    clock_running: false,
    clock_started_at: null,
    server_time: '2026-10-17T10:00:00Z',
    home: emptyStats({ score: 2, goals: 2 }),
    away: emptyStats({ score: 1, goals: 1 }),
    events: [
      { id: 1, seq: 1, period_id: 11, clock_sec: 60, side: 'home', kind: 'goal', undone: false, created_at: '2026-10-17T09:51:00Z' },
      { id: 2, seq: 2, period_id: 11, clock_sec: 120, side: 'away', kind: 'goal', undone: false, created_at: '2026-10-17T09:52:00Z' },
      { id: 3, seq: 3, period_id: 11, clock_sec: 300, side: 'home', kind: 'goal', undone: false, created_at: '2026-10-17T09:55:00Z' },
    ],
    operator: { user_id: 5, name: 'Max Mustermann', mine: true, active: true },
    ...over,
  }
}
