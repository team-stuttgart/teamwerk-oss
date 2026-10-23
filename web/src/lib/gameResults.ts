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
  place?: 1 | 2 | 3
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

export const PLACE_LABEL: Record<1 | 2 | 3, string> = {
  1: 'Meister',
  2: 'Vizemeister',
  3: 'Platz 3',
}

/** Titel des Modals: das größte Ereignis gibt den Ton an. */
export function resultsTitle(items: GameResultItem[]): string {
  const best = items.filter(i => i.kind === 'placement').map(i => i.place ?? 3).sort()[0]
  if (best) return best === 1 ? 'Meister!' : best === 2 ? 'Vizemeister!' : 'Aufs Treppchen!'
  return items.length === 1 ? 'Neues Ergebnis' : 'Neue Ergebnisse'
}
