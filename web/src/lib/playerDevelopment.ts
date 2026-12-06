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
  team_id: number | null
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

// Positionen und Wurfhand: Sportprofil des Mitglieds (lib/sportProfile.ts).
export interface DevProfile {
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
  can_write: boolean
  raters: RaterStat[]
  series: SeriesPoint[]
  latest_profile: { round_id: number; title: string; held_on: string; items: ProfileItem[] } | null
  observations: Observation[]
  /** Alle Runden mit Werten, ungefiltert (Achse der Kurven). */
  rounds?: SeriesPoint[]
  /** Je Kompetenz und Runde die Werte je Bewertendem (Schlüssel user_id). */
  competency_series?: CompetencySeries[]
  /** Je Bewertendem sein Gesamtdurchschnitt je Runde. */
  rater_series?: RaterSeries[]
}

// ── Kurven je Kompetenz und Trainer (Change spielerentwicklung-kurven-je-trainer) ──

export interface CompetencyPoint {
  round_id: number
  /** Wert je Bewertendem; wer nichts abgegeben hat, fehlt (nie 0). */
  scores: Record<string, number>
  average: number
}

export interface CompetencySeries {
  competency_id: number
  label: string
  archived: boolean
  points: CompetencyPoint[]
}

export interface RaterSeries {
  user_id: number
  points: { round_id: number; average: number }[]
}

/** Linienstil eines Bewertenden: Farbe aus einer festen Folge von Marken-Tokens, ab dem dritten zusätzlich gestrichelt. */
export interface RaterStyle {
  color: string
  dash?: string
}

const RATER_COLORS = [
  'var(--color-brand-blue)',
  'var(--color-brand-green)',
  'var(--color-brand-warning)',
  'var(--color-brand-danger)',
  'var(--color-brand-info)',
  'var(--color-brand-text-muted)',
]
const RATER_DASHES = ['6 3', '2 3', '8 3 2 3']

export function raterStyle(index: number): RaterStyle {
  const color = RATER_COLORS[index % RATER_COLORS.length]
  if (index < 2) return { color }
  return { color, dash: RATER_DASHES[(index - 2) % RATER_DASHES.length] }
}

/** Stil je Bewertendem in der Reihenfolge von `raters`. */
export function raterStyles(raters: { user_id: number }[]): Map<number, RaterStyle> {
  return new Map(raters.map((r, i) => [r.user_id, raterStyle(i)]))
}

/** Veränderung des Durchschnitts seit der ersten Runde (null bei weniger als zwei Runden). */
export function changeSinceFirst(points: { average: number }[]): number | null {
  if (points.length < 2) return null
  return points[points.length - 1].average - points[0].average
}

/** +1,5 / −0,5 / ±0,0 */
export function formatDelta(d: number): string {
  const v = Math.abs(d).toFixed(1).replace('.', ',')
  if (v === '0,0') return '±0,0'
  return d > 0 ? `+${v}` : `−${v}`
}

/** Abweichungs-Hinweis: ab diesem Abstand (Punkte) zwischen höchstem und niedrigstem Wert. */
export const DEVIATION_THRESHOLD = 2

/**
 * Spannweite der Werte in der jüngsten Runde mit mindestens zwei Werten, wenn
 * sie mindestens DEVIATION_THRESHOLD beträgt; sonst null.
 */
export function deviationOf(points: CompetencyPoint[]): number | null {
  for (let i = points.length - 1; i >= 0; i--) {
    const vals = Object.values(points[i].scores)
    if (vals.length < 2) continue
    const d = Math.max(...vals) - Math.min(...vals)
    return d >= DEVIATION_THRESHOLD ? d : null
  }
  return null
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

// ── Integration (Change spielerentwicklung-integration) ─────────────────────

/** Ø der vorherigen abgeschlossenen Runde und aktuelles Ziel (nur Kaderübersicht). */
export interface KaderPlayer extends RoundPlayer {
  previous_average?: number
  current_goal: string
}

export interface KaderRounds {
  kader: { id: number; name: string; kind: string }
  rounds: DevRound[]
  players: KaderPlayer[]
  can_write: boolean
  latest_round_id: number
}

export interface DevNote {
  id: number
  member_id: number
  kader_id: number
  kader_name: string
  noted_on: string
  text: string
  competency_id: number | null
  competency: string
  training_session_id: number | null
  game_id: number | null
  event: string
  author_name: string
  own: boolean
  updated_at: string | null
}

export interface PlayerContext {
  since: string
  until: string
  trainings: { attended: number; total: number }
  games: { played: number; goals: number } | null
  diary: { sessions: number; minutes: number }
  notes: DevNote[]
}

export interface TrainingGoal {
  member_id: number
  name: string
  goal: string
  present: boolean
}

export interface DashboardDevRound {
  roundId: number
  kaderId: number
  teamId: number
  kaderName: string
  title: string
  heldOn: string
  ownAssessed: number
  players: number
}

/** Trend gegenüber der Vorrunde: ab 0,3 Punkten Unterschied. */
export function trendOf(current: number | null | undefined, previous: number | null | undefined): 'up' | 'down' | 'flat' | null {
  if (current == null || previous == null) return null
  const d = current - previous
  if (d >= 0.3) return 'up'
  if (d <= -0.3) return 'down'
  return 'flat'
}

/** Stunden mit einer Nachkommastelle: 270 → "4,5 Std.". */
export function formatHours(minutes: number): string {
  return `${(minutes / 60).toFixed(1).replace('.', ',')} Std.`
}

/** Pfad der Spielerakte. */
export function aktePath(memberId: number, tab?: string): string {
  return tab ? `/spieler/${memberId}?tab=${tab}` : `/spieler/${memberId}`
}

/** Linie für die Kurven: Wert je Runde der Achse, null = Lücke. */
export interface AlignedLine {
  key: string
  label: string
  style: RaterStyle
  values: (number | null)[]
}

/** Durchschnitt einer Kompetenz je Runde der Achse. */
export function alignedAverage(rounds: { round_id: number }[], points: { round_id: number; average: number }[]): (number | null)[] {
  const byRound = new Map(points.map(p => [p.round_id, p.average]))
  return rounds.map(r => byRound.get(r.round_id) ?? null)
}

/** Linien je Bewertendem für eine Kompetenz; ausgeblendete und solche ohne Wert entfallen. */
export function competencyLines(
  rounds: { round_id: number }[],
  series: CompetencySeries,
  raters: RaterStat[],
  hidden: Set<number>,
): AlignedLine[] {
  const styles = raterStyles(raters)
  const byRound = new Map(series.points.map(p => [p.round_id, p.scores]))
  const out: AlignedLine[] = []
  for (const r of raters) {
    if (hidden.has(r.user_id)) continue
    const values = rounds.map(rd => byRound.get(rd.round_id)?.[String(r.user_id)] ?? null)
    if (values.every(v => v == null)) continue
    out.push({ key: String(r.user_id), label: r.name, style: styles.get(r.user_id)!, values })
  }
  return out
}

/** Linien je Bewertendem für den Gesamtdurchschnitt. */
export function raterOverallLines(
  rounds: { round_id: number }[],
  series: RaterSeries[],
  raters: RaterStat[],
  hidden: Set<number>,
): AlignedLine[] {
  const styles = raterStyles(raters)
  const byRater = new Map(series.map(s => [s.user_id, s]))
  const out: AlignedLine[] = []
  for (const r of raters) {
    const s = byRater.get(r.user_id)
    if (!s || hidden.has(r.user_id)) continue
    out.push({ key: String(r.user_id), label: r.name, style: styles.get(r.user_id)!, values: alignedAverage(rounds, s.points) })
  }
  return out
}
