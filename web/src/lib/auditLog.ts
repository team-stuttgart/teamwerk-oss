// Aktivitätsprotokoll (Change audit-log): Typen und Query-Bau für
// GET /api/admin/audit-log, getrennt von der Seite, damit sie testbar bleiben.

export interface AuditEntry {
  id: number
  ts: string
  user_id: number | null
  user_name: string
  impersonated_by: number | null
  impersonator_name: string
  method: string
  route: string
  params: string
  status: number
  duration_ms: number
  request_id: string
}

const PAGE_SIZE = 50
export const METHODS = ['POST', 'PUT', 'PATCH', 'DELETE', 'GET']
export const STATUS_CLASSES = ['2xx', '3xx', '4xx', '5xx']
const REQUEST_ID = /^[0-9a-f]{32}$/

export interface AuditFilters {
  search: string
  method: string
  status: string
  from: string
  to: string
}

// buildAuditQuery übersetzt die Filter in Query-Parameter. Ein Suchtext, der
// wie eine Request-ID aussieht, sucht exakt nach ihr, sonst im Routen-Muster.
export function buildAuditQuery(f: AuditFilters, offset: number): URLSearchParams {
  const p = new URLSearchParams()
  const s = f.search.trim()
  if (s) p.set(REQUEST_ID.test(s) ? 'request_id' : 'route', s)
  if (f.method) p.set('method', f.method)
  if (f.status) p.set('status', f.status)
  if (f.from) p.set('from', f.from)
  if (f.to) p.set('to', f.to)
  p.set('limit', String(PAGE_SIZE))
  p.set('offset', String(offset))
  return p
}
