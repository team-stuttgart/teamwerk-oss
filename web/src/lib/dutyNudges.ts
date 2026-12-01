import { api } from './api'

/** Variante einer Dienst-Einladung (Change dienst-motivation). */
export type NudgeKind = 'einladung' | 'countdown' | 'teamziel'

/** Freier Dienst in einer Einladung. */
export interface NudgeSlot {
  id: number
  date: string
  time: string
  type: string
  hours: number
  has_instruction: boolean
  event_name: string
  event_type: string
  free: number
}

/** Offene Dienst-Einladung (GET /api/duty-nudges/pending). */
export interface DutyNudge {
  id: number
  kind: NudgeKind
  team_id: number
  team: string
  day?: string
  game?: { id: number; date: string; time: string; opponent: string; venue: string }
  slots: NudgeSlot[]
  /** Teamziel: Plätze des Teams in der Saison; Countdown: Plätze des Heimspieltags. */
  progress?: { filled: number; total: number }
  /** Kinder der Mannschaft, deren Familien schon mitgeholfen haben (Danke-Karte). */
  helpers: number
}

export interface PendingNudges {
  items: DutyNudge[]
  thanksEnabled: boolean
}

export async function fetchPendingNudges(): Promise<PendingNudges> {
  const r = await api.get<{ items?: DutyNudge[]; thanks_enabled?: boolean }>('/duty-nudges/pending')
  return { items: r.data?.items ?? [], thanksEnabled: r.data?.thanks_enabled ?? false }
}

export type NudgeResponse = 'accepted' | 'declined' | 'seen'

export async function respondNudge(id: number, response: NudgeResponse): Promise<void> {
  await api.post(`/duty-nudges/${id}/respond`, { response })
}

/** Trägt den Nutzer für einen Dienst ein (derselbe Weg wie die Dienstbörse). */
export async function claimSlot(slotId: number): Promise<void> {
  await api.post(`/duty-board/${slotId}/claim`, {})
}

/** Einstellungen (GET/PUT /api/settings/duty-nudges). */
export interface DutyNudgeSettings {
  enabled: boolean
  variants: NudgeKind[]
  mode: 'gezielt' | 'zufall'
  threshold_pct: number
  interval_days: number
  thanks: boolean
  exempt_functions: string[]
}

export interface DutyNudgeSettingsResponse extends DutyNudgeSettings {
  functions: { key: string; label: string }[]
  candidates: number
}

export const NUDGE_KIND_LABEL: Record<NudgeKind, string> = {
  teamziel: 'Teamziel',
  einladung: 'Persönliche Einladung',
  countdown: 'Spieltag-Countdown',
}

export const NUDGE_KIND_HINT: Record<NudgeKind, string> = {
  teamziel: 'Fortschritt der Mannschaft, sobald die Hälfte der Dienste vergeben ist.',
  einladung: 'Ein bestimmter freier Dienst beim Heimspiel in drei bis sechs Tagen.',
  countdown: 'Freie Helfer-Plätze zwei bis drei Tage vor dem Heimspieltag.',
}

const WEEKDAYS = ['Sonntag', 'Montag', 'Dienstag', 'Mittwoch', 'Donnerstag', 'Freitag', 'Samstag']

/** „Samstag" zu einem Datum (YYYY-MM-DD…). */
export function weekdayName(date?: string): string {
  if (!date) return ''
  const d = new Date(date.slice(0, 10) + 'T12:00:00')
  return Number.isNaN(d.getTime()) ? '' : WEEKDAYS[d.getDay()]
}

/** Tage bis zu einem Datum, ab heute (lokal). */
export function daysUntil(date?: string, today = new Date()): number {
  if (!date) return 0
  const d = new Date(date.slice(0, 10) + 'T12:00:00')
  const t = new Date(today.getFullYear(), today.getMonth(), today.getDate(), 12)
  return Math.round((d.getTime() - t.getTime()) / 86_400_000)
}

/** Dauer eines Dienstes in Worten („2 Std.", „1 Std.", „30 Min."). */
export function hoursLabel(hours: number): string {
  if (hours <= 0) return ''
  if (hours < 1) return `${Math.round(hours * 60)} Min.`
  return `${Number.isInteger(hours) ? hours : hours.toFixed(1).replace('.', ',')} Std.`
}
