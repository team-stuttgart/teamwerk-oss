import { useCallback, useEffect, useState } from 'react'
import { RefreshCw } from 'lucide-react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { parseServerTime } from '../../lib/relativeTime'
import MobileCard from '../../components/MobileCard'
import { BTN_SECONDARY, HEADER_CTRL_ICON, HEADER_FIELD, HEADER_GROUP, HEADER_NEUTRAL, PAGE_HEADER, TABLE_FRAME, TABLE_ROW } from '../../lib/buttonStyles'
import { DataTable } from '../../components/ui'
import { PAGE_TITLE } from '../../lib/typography'
import { buildAuditQuery, METHODS, STATUS_CLASSES, type AuditEntry, type AuditFilters } from '../../lib/auditLog'

// Aktivitätsprotokoll (Change audit-log): wer hat wann welche API-Route mit
// welchem Ergebnis ausgeführt. Nur System-Rolle admin. Kein SSE — das
// Protokoll ändert sich bei jedem Request, Live-Update wäre Rauschen.

function formatTS(ts: string): string {
  return parseServerTime(ts).toLocaleString('de-DE', {
    day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

function statusClass(status: number): string {
  if (status >= 500) return 'text-brand-danger font-semibold'
  if (status >= 400) return 'text-brand-danger'
  return 'text-brand-text'
}

function who(e: AuditEntry): string {
  if (e.user_id == null) return 'nicht angemeldet'
  const name = e.user_name || `Nutzer #${e.user_id}`
  if (e.impersonated_by == null) return name
  return `${name} (als ${e.impersonator_name || `Admin #${e.impersonated_by}`})`
}

export default function AuditLogPage() {
  const [filters, setFilters] = useState<AuditFilters>({ search: '', method: '', status: '', from: '', to: '' })
  const [items, setItems] = useState<AuditEntry[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(async (offset: number) => {
    setLoading(true)
    setError('')
    try {
      const r = await api.get(`/admin/audit-log?${buildAuditQuery(filters, offset).toString()}`)
      const next: AuditEntry[] = r.data?.items ?? []
      setItems(prev => (offset === 0 ? next : [...prev, ...next]))
      setTotal(r.data?.total ?? 0)
    } catch (err) {
      setError(errorMessage(err, 'Protokoll konnte nicht geladen werden'))
    } finally {
      setLoading(false)
    }
  }, [filters])

  // Neu laden, sobald sich ein Filter ändert (Suchtext entprellt).
  useEffect(() => {
    const t = setTimeout(() => { load(0) }, 300)
    return () => clearTimeout(t)
  }, [load])

  const set = (key: keyof AuditFilters) => (value: string) => setFilters(f => ({ ...f, [key]: value }))

  return (
    <div>
      {/* Kopfzeile samt Filtern bleibt stehen; der Erklärtext scrollt mit der Liste. */}
      <div className={`${PAGE_HEADER} mb-4`}>
        <div className="flex flex-col sm:flex-row sm:flex-wrap sm:items-center sm:justify-between gap-3">
          <h1 className={PAGE_TITLE}>Aktivitätsprotokoll</h1>
          <div className="flex flex-wrap items-center gap-2">
            <div className={HEADER_GROUP}>
              <input
                type="search"
                aria-label="Route oder Request-ID"
                placeholder="Route oder Request-ID…"
                value={filters.search}
                onChange={e => set('search')(e.target.value)}
                className={`${HEADER_FIELD} flex-1 min-w-0`}
              />
            </div>
            <select aria-label="Methode" value={filters.method} onChange={e => set('method')(e.target.value)} className={HEADER_FIELD}>
              <option value="">Alle Methoden</option>
              {METHODS.map(m => <option key={m} value={m}>{m}</option>)}
            </select>
            <select aria-label="Status" value={filters.status} onChange={e => set('status')(e.target.value)} className={HEADER_FIELD}>
              <option value="">Alle Status</option>
              {STATUS_CLASSES.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
            <input type="date" aria-label="Von" value={filters.from} onChange={e => set('from')(e.target.value)} className={HEADER_FIELD} />
            <input type="date" aria-label="Bis" value={filters.to} onChange={e => set('to')(e.target.value)} className={HEADER_FIELD} />
            <button
              type="button"
              aria-label="Aktualisieren"
              title="Aktualisieren"
              onClick={() => load(0)}
              className={`${HEADER_CTRL_ICON} ${HEADER_NEUTRAL}`}
            >
              <RefreshCw className={`w-4 h-4${loading ? ' animate-spin' : ''}`} />
            </button>
          </div>
        </div>
      </div>
      <p className="mb-4 text-sm text-brand-text-muted">
        Verändernde Zugriffe und fehlgeschlagene Abrufe der letzten 90 Tage. Ohne Inhalte, IP-Adressen oder Suchbegriffe.
      </p>

      {error && (
        <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}

      {!loading && items.length === 0 && !error && (
        <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">Keine Einträge für diese Filter.</div>
      )}

      {items.length > 0 && (
        <>
          <div className="sm:hidden">
            {items.map(e => (
              <MobileCard
                key={e.id}
                title={`${e.method} ${e.route}`}
                subtitle={`${formatTS(e.ts)} · ${who(e)}`}
                badge={{ label: String(e.status), variant: e.status >= 400 ? 'red' : 'green' }}
              >
                <div className="text-xs text-brand-text-muted break-all">
                  {e.params && <span>{e.params} · </span>}
                  {e.duration_ms} ms · {e.request_id}
                </div>
              </MobileCard>
            ))}
          </div>

          <div className={`hidden sm:block ${TABLE_FRAME} ui-auditlog`}>
            <div className="overflow-x-auto">
              <DataTable card={false}>
                <thead>
                  <tr>
                    {['Zeit', 'Nutzer', 'Methode', 'Route', 'Status', 'Dauer', 'Request-ID'].map(h => (
                      <th key={h} className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left">{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {items.map(e => (
                    <tr key={e.id} className={TABLE_ROW}>
                      <td className="px-4 py-3 text-sm text-brand-text whitespace-nowrap ui-logtime">{formatTS(e.ts)}</td>
                      <td className="px-4 py-3 text-sm text-brand-text">{who(e)}</td>
                      <td className="px-4 py-3 text-sm text-brand-text ui-logtime">{e.method}</td>
                      <td className="px-4 py-3 text-sm text-brand-text">
                        <span className="font-mono">{e.route}</span>
                        {e.params && <span className="text-brand-text-muted"> ({e.params})</span>}
                      </td>
                      <td className={`px-4 py-3 text-sm ui-logstatus ${statusClass(e.status)}`}>{e.status}</td>
                      <td className="px-4 py-3 text-sm text-brand-text-muted whitespace-nowrap">{e.duration_ms} ms</td>
                      <td className="px-4 py-3 text-xs text-brand-text-muted font-mono">{e.request_id}</td>
                    </tr>
                  ))}
                </tbody>
              </DataTable>
            </div>
          </div>

          <div className="mt-4 flex items-center justify-between gap-3">
            <span className="text-sm text-brand-text-muted">{items.length} von {total}</span>
            {items.length < total && (
              <button type="button" onClick={() => load(items.length)} disabled={loading} className={BTN_SECONDARY}>
                Mehr laden
              </button>
            )}
          </div>
        </>
      )}
    </div>
  )
}
