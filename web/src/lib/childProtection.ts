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

/** Ausstellung mehr als drei Monate vor der Einsichtnahme (nur Hinweis, keine Sperre). */
export function issuedTooEarly(issuedOn: string, doneOn: string): boolean {
  if (!issuedOn || !doneOn) return false
  const limit = new Date(doneOn + 'T12:00:00')
  limit.setMonth(limit.getMonth() - 3)
  return new Date(issuedOn + 'T12:00:00') < limit
}

export function itemFor(items: ChildProtectionItem[], kind: ChildProtectionKind): ChildProtectionItem {
  return items.find(i => i.kind === kind) ?? { kind, status: 'missing' }
}
