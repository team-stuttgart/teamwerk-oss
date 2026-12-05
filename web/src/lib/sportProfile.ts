import { useEffect, useState } from 'react'
import { api } from './api'

// Sportprofil am Mitglied (Change spielerentwicklung-integriert): geordnete
// Positionen (erste = Hauptposition) und Wurfhand. Der Katalog kommt aus
// GET /api/members/positions (Quelle: internal/members/positions.go), nie aus
// einer Kopie im Frontend.

export interface PositionDef {
  name: string
  short: string
}

export type ThrowingHand = '' | 'rechts' | 'links' | 'beidseitig'

export const THROWING_HAND_LABEL: Record<string, string> = {
  rechts: 'Rechts',
  links: 'Links',
  beidseitig: 'Beidseitig',
}

export interface SportProfile {
  positions: string[]
  throwing_hand: ThrowingHand
  can_edit: boolean
}

interface Catalog {
  positions: PositionDef[]
  throwing_hands: ThrowingHand[]
}

let cache: Promise<Catalog> | null = null

/** Lädt den Katalog einmal je Sitzung; bei Fehler beim nächsten Aufruf erneut. */
export function loadPositionCatalog(): Promise<Catalog> {
  if (!cache) {
    cache = api.get<Catalog>('/members/positions').then(r => r.data).catch(e => {
      cache = null
      throw e
    })
  }
  return cache
}

/** Nur für Tests: Katalog-Cache zurücksetzen. */
export function resetPositionCatalog() {
  cache = null
}

export function usePositionCatalog(): PositionDef[] {
  const [list, setList] = useState<PositionDef[]>([])
  useEffect(() => {
    let alive = true
    loadPositionCatalog().then(c => { if (alive) setList(Array.isArray(c?.positions) ? c.positions : []) }).catch(() => {})
    return () => { alive = false }
  }, [])
  return list
}

/** Positionen als Text, Hauptposition zuerst („Rückraum Mitte, Kreisläufer“). */
export function formatPositions(list: string[] | null | undefined): string {
  return (list ?? []).join(', ')
}
