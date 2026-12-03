// Spielerentwicklung (Backend: internal/development, Change spielerentwicklung).

export interface Competency {
  id: number
  label: string
  description: string
  sort_order: number
  archived: boolean
  used: boolean
}

export interface DevKader {
  id: number
  name: string
  players: number
  open_rounds: number
  can_write: boolean
}

export type RoundStatus = 'open' | 'closed'

export interface DevRound {
  id: number
  kader_id: number
  kader_name: string
  title: string
  held_on: string
  status: RoundStatus
  closed_at: string | null
  assessments: number
  assessed_players: number
}

export interface RoundCompetency {
  id: number
  label: string
  description: string
  archived: boolean
}

export interface RoundPlayer {
  member_id: number
  name: string
  jersey_number: number | null
  extended: boolean
  position: string
  assessments: number
  average: number | null
  own_assessed: boolean
}

export interface RoundDetail {
  round: DevRound
  competencies: RoundCompetency[]
  players: RoundPlayer[]
  can_write: boolean
  can_rate: boolean
}

export interface RaterColumn {
  user_id: number
  name: string
  own: boolean
  observation: string
  next_goal: string
  updated_at: string
  scores: Record<string, number>
}

export interface PlayerAssessments {
  round: DevRound
  member: { id: number; name: string }
  competencies: RoundCompetency[]
  raters: RaterColumn[]
  averages: Record<string, number>
  overall: number | null
  can_rate: boolean
}

export type ThrowingHand = '' | 'rechts' | 'links' | 'beidseitig'

export const THROWING_HAND_LABEL: Record<ThrowingHand, string> = {
  '': 'Keine Angabe',
  rechts: 'Rechts',
  links: 'Links',
  beidseitig: 'Beidseitig',
}

export interface DevProfile {
  positions: string[]
  throwing_hand: ThrowingHand
  strengths: string
  development_areas: string
  current_goal: string
  updated_by_name: string | null
  updated_at: string | null
}

export interface SeriesPoint {
  round_id: number
  title: string
  held_on: string
  status: RoundStatus
  kader_name: string
  season_name: string
  average: number
}

export interface RaterStat {
  user_id: number
  name: string
  count: number
  average: number | null
}

export interface ProfileItem {
  competency_id: number
  label: string
  average: number | null
}

export interface Observation {
  round_id: number
  title: string
  held_on: string
  rater_name: string
  observation: string
  next_goal: string
}

export interface MemberDevelopment {
  member: { id: number; name: string }
  profile: DevProfile
  positions: string[]
  can_write: boolean
  raters: RaterStat[]
  series: SeriesPoint[]
  latest_profile: { round_id: number; title: string; held_on: string; items: ProfileItem[] } | null
  observations: Observation[]
}

/** Skala der Bewertung. */
export const SCORES = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

/** Durchschnitt mit einer Nachkommastelle und Komma; ohne Wert „–“. */
export function formatAverage(v: number | null | undefined): string {
  if (v === null || v === undefined || Number.isNaN(v)) return '–'
  return v.toFixed(1).replace('.', ',')
}

/** "2026-10-01" → "01.10.2026". */
export function formatDay(iso: string): string {
  const d = iso.slice(0, 10).split('-')
  return d.length === 3 ? `${d[2]}.${d[1]}.${d[0]}` : iso
}

/** Durchschnitt je Kompetenz aus den Spalten (für die Live-Anzeige beim Bearbeiten). */
export function averagesOf(columns: Record<string, number>[]): Record<string, number> {
  const sum: Record<string, number> = {}
  const cnt: Record<string, number> = {}
  for (const col of columns) {
    for (const [k, v] of Object.entries(col)) {
      if (v >= 1 && v <= 10) {
        sum[k] = (sum[k] ?? 0) + v
        cnt[k] = (cnt[k] ?? 0) + 1
      }
    }
  }
  const out: Record<string, number> = {}
  for (const k of Object.keys(sum)) out[k] = sum[k] / cnt[k]
  return out
}

/** Gesamtdurchschnitt = Mittel der Kompetenz-Durchschnitte (wie das Backend). */
export function overallOf(averages: Record<string, number>): number | null {
  const vals = Object.values(averages)
  if (vals.length === 0) return null
  return vals.reduce((a, b) => a + b, 0) / vals.length
}
