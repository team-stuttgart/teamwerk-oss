import type { CompetencySeries, DevNote, MemberDevelopment, SeriesPoint } from '../../../lib/playerDevelopment'

// Pseudonyme Beispieldaten: drei Runden, Carla Probe bewertet erst ab Runde 3.
const round = (id: number, title: string, held_on: string, status: 'open' | 'closed', average: number): SeriesPoint =>
  ({ round_id: id, title, held_on, status, kader_name: 'C-Jugend', season_name: '2026/27', average })

export const ROUNDS = [
  round(11, 'Frühjahr', '2026-03-01', 'closed', 5),
  round(12, 'Sommer', '2026-06-01', 'closed', 6),
  round(13, 'Herbst', '2026-10-01', 'open', 7),
]

export const RATERS = [
  { user_id: 1, name: 'Anna Beispiel', count: 3, average: 6 },
  { user_id: 2, name: 'Bernd Muster', count: 3, average: 6 },
  { user_id: 3, name: 'Carla Probe', count: 1, average: 8 },
]

export const COMPETENCY_SERIES: CompetencySeries[] = [
  { competency_id: 1, label: 'Passqualität', archived: false, points: [
    { round_id: 11, scores: { '1': 5, '2': 4 }, average: 4.5 },
    { round_id: 12, scores: { '1': 6, '2': 6 }, average: 6 },
    { round_id: 13, scores: { '1': 7, '2': 8, '3': 8 }, average: 23 / 3 },
  ] },
  { competency_id: 2, label: 'Abwehrverhalten', archived: false, points: [
    { round_id: 13, scores: { '1': 6, '2': 4 }, average: 5 },
  ] },
  { competency_id: 3, label: 'Wurftechnik', archived: false, points: [
    { round_id: 11, scores: { '1': 6 }, average: 6 },
    { round_id: 13, scores: { '1': 6 }, average: 6 },
  ] },
  { competency_id: 4, label: 'Spielverständnis', archived: true, points: [
    { round_id: 11, scores: { '2': 5 }, average: 5 },
  ] },
]

export const RATER_SERIES = [
  { user_id: 1, points: [{ round_id: 11, average: 5.5 }, { round_id: 12, average: 6 }, { round_id: 13, average: 6.5 }] },
  { user_id: 2, points: [{ round_id: 11, average: 4.5 }, { round_id: 12, average: 6 }, { round_id: 13, average: 6 }] },
  { user_id: 3, points: [{ round_id: 13, average: 8 }] },
]

export const DEV: MemberDevelopment = {
  member: { id: 7, name: 'Max Mustermann' },
  profile: { strengths: '', development_areas: '', current_goal: '', updated_by_name: null, updated_at: null },
  can_write: true,
  raters: RATERS,
  series: ROUNDS,
  latest_profile: null,
  observations: [],
  rounds: ROUNDS,
  competency_series: COMPETENCY_SERIES,
  rater_series: RATER_SERIES,
}

const note = (id: number, text: string, competency_id: number | null, competency: string): DevNote => ({
  id, member_id: 7, kader_id: 1, kader_name: 'C-Jugend', noted_on: '2026-11-20', text, competency_id, competency,
  training_session_id: null, game_id: null, event: '', author_name: 'Bernd Muster', own: false, updated_at: null,
})

export const NOTES: DevNote[] = [
  note(1, 'Präziser Pass in den Kreis', 1, 'Passqualität'),
  note(2, 'Zu passiv in der Abwehr', 2, 'Abwehrverhalten'),
  note(3, 'Allgemein motiviert', null, ''),
]
