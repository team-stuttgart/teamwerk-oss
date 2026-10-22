import { useEffect, useState } from 'react'
import { api } from './api'
import { errorData, errorMessage } from './errors'

// Daten und Texte des Tages-Ausrichters (heimspieltag-ausrichter); die Oberfläche
// dazu steht in components/GameDayHostPicker.tsx.

export interface Ausrichter {
  id: number
  name: string
  aktiv: boolean
  is_default: boolean
  sort_order: number
}

export interface GameDayHostBalance {
  created: number
  deleted: number
  assignments_kept: number
  assignments_lost: number
  slots_before: number
  slots_after: number
  assignments_before: number
  assignments_after: number
}

export interface GameDayHost {
  date: string
  ausrichter_id: number
  ausrichter_name: string
  is_explicit: boolean
  balance?: GameDayHostBalance
  applied?: boolean
}


/** "2026-09-14" → "14.09." — die Kurzform für die tagesbezogene Beschriftung. */
export function formatDayShort(date: string): string {
  const iso = date.slice(0, 10)
  if (iso.length < 10) return iso
  return `${iso.slice(8, 10)}.${iso.slice(5, 7)}.`
}

export function gameDayHostLabel(date: string): string {
  return `Ausrichter am ${formatDayShort(date)}`
}

export const GAME_DAY_HOST_HINT = 'Gilt für alle Termine dieses Tages.'

/** Lädt die Ausrichter-Liste (Authenticated-Tier, nur aktive Einträge). */
export function useAusrichterOptions(enabled = true): Ausrichter[] {
  const [options, setOptions] = useState<Ausrichter[]>([])
  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    api.get<{ items?: Ausrichter[] }>('/ausrichter')
      .then(r => { if (!cancelled) setOptions(r.data?.items ?? []) })
      .catch(() => { if (!cancelled) setOptions([]) })
    return () => { cancelled = true }
  }, [enabled])
  return options
}

export async function fetchGameDayHost(date: string): Promise<GameDayHost> {
  const r = await api.get<GameDayHost>(`/game-days/${date.slice(0, 10)}/host`)
  return r.data
}

export async function previewGameDayHost(date: string, ausrichterId: number): Promise<GameDayHost> {
  const r = await api.post<GameDayHost>('/game-days/host/preview', { date: date.slice(0, 10), ausrichter_id: ausrichterId })
  return r.data
}

export async function applyGameDayHost(date: string, ausrichterId: number): Promise<GameDayHost> {
  const r = await api.post<GameDayHost>('/game-days/host/apply', { date: date.slice(0, 10), ausrichter_id: ausrichterId })
  return r.data
}

export function describeHostError(err: unknown): string {
  const code = errorData<{ error?: string }>(err)?.error
  if (code === 'unknown_ausrichter') return 'Der gewählte Ausrichter existiert nicht (mehr).'
  if (code === 'inactive_ausrichter') return 'Der gewählte Ausrichter ist deaktiviert.'
  if (code === 'no_active_season') return 'Keine aktive Saison eingestellt.'
  if (code === 'no_default_ausrichter') return 'Es ist kein Standard-Ausrichter gesetzt (Einstellungen → Heimspieltage).'
  return errorMessage(err, 'Der Ausrichter konnte nicht geändert werden.')
}
