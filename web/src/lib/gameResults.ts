import { api } from './api'

/** Offene Ergebnis- oder Platzierungs-Meldung (GET /api/game-results/pending). */
export interface GameResultItem {
  id: number
  kind: 'result' | 'placement'
  scope: 'own' | 'club'
  team: string
  url: string
  date?: string
  time?: string
  opponent?: string
  isHome: boolean
  goalsFor?: number
  goalsAgainst?: number
  htFor?: number
  htAgainst?: number
  outcome?: 'win' | 'draw' | 'loss'
  place?: number
  staffel?: string
  pointsPlus?: number
  pointsMinus?: number
}

export interface PendingResults {
  items: GameResultItem[]
  latestId: number
}

export async function fetchPendingResults(): Promise<PendingResults> {
  const r = await api.get<PendingResults>('/game-results/pending')
  return { items: r.data?.items ?? [], latestId: r.data?.latestId ?? 0 }
}

export async function ackResults(upToId: number): Promise<void> {
  if (upToId <= 0) return
  await api.post('/game-results/ack', { up_to_id: upToId })
}

export const OUTCOME_LABEL: Record<NonNullable<GameResultItem['outcome']>, string> = {
  win: 'Sieg',
  draw: 'Unentschieden',
  loss: 'Niederlage',
}

const PLACE_WORD: Record<number, string> = { 1: 'Meister', 2: 'Vizemeister' }

/** Bezeichnung der Platzierung: Meister, Vizemeister, sonst „Platz N". */
export function placeLabel(place: number): string {
  return PLACE_WORD[place] ?? `Platz ${place}`
}

/**
 * Titel des Modals. Bei Platzierungen nennt die Karte den Platz; der Titel
 * gratuliert bei Platz 1–3, ab Platz 4 (Holzmedaille) zieht er nur Bilanz.
 */
export function resultsTitle(items: GameResultItem[]): string {
  const places = items.filter(i => i.kind === 'placement')
  if (places.some(i => (i.place ?? 0) <= 3)) return 'Glückwunsch!'
  if (places.length > 0) return 'Saisonabschluss'
  return items.length === 1 ? 'Neues Ergebnis' : 'Neue Ergebnisse'
}
