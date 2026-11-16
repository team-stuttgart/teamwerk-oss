// Kinderschutz-Nachweise (Backend: internal/childprotection, Change kinderschutz-nachweise).

export type ChildProtectionKind = 'ehrenkodex' | 'selbstverpflichtung' | 'fuehrungszeugnis' | 'schulung'
export type ChildProtectionStatus = 'missing' | 'valid' | 'expiring' | 'expired'

export const KINDS: ChildProtectionKind[] = ['ehrenkodex', 'selbstverpflichtung', 'fuehrungszeugnis', 'schulung']

export const KIND_LABEL: Record<ChildProtectionKind, string> = {
  ehrenkodex: 'Ehrenkodex',
  selbstverpflichtung: 'Selbstverpflichtung',
  fuehrungszeugnis: 'Führungszeugnis',
  schulung: 'Schulung',
}

export const STATUS_LABEL: Record<ChildProtectionStatus, string> = {
  missing: 'fehlt',
  valid: 'gültig',
  expiring: 'läuft bald ab',
  expired: 'abgelaufen',
}

export interface ChildProtectionItem {
  kind: ChildProtectionKind
  status: ChildProtectionStatus
  base_date?: string
  valid_until?: string
}

export interface ChildProtectionRecord {
  id: number
  kind: ChildProtectionKind
  done_on: string
  issued_on?: string
  no_relevant_entry?: boolean
  recorded_by_name?: string
  recorded_at: string
}

export interface OverviewEntry {
  member_id: number
  name: string
  functions: string[]
  open: boolean
  items: ChildProtectionItem[]
}

export interface MemberChildProtection {
  member_id: number
  name: string
  required: boolean
  functions: string[]
  items: ChildProtectionItem[]
  records?: ChildProtectionRecord[]
}

export type ValidityMonths = Record<ChildProtectionKind, number>

/** "2026-10-01" → "01.10.2026"; leer bleibt leer. */
export function formatDay(iso?: string): string {
  if (!iso) return ''
  const [y, m, d] = iso.slice(0, 10).split('-')
  return d && m && y ? `${d}.${m}.${y}` : iso
}

/** "2026-09-01" → "09/2026"; leer bleibt leer. */
export function formatMonth(iso?: string): string {
  if (!iso) return ''
  const [y, m] = iso.slice(0, 7).split('-')
  return m && y ? `${m}/${y}` : iso
}

/** Arten, die nur als „vorgelegt“ vermerkt werden (ohne Datum). */
export const PRESENTED_ONLY: ChildProtectionKind[] = ['ehrenkodex', 'selbstverpflichtung']

export function itemFor(items: ChildProtectionItem[], kind: ChildProtectionKind): ChildProtectionItem {
  return items.find(i => i.kind === kind) ?? { kind, status: 'missing' }
}
