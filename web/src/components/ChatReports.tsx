import { useCallback, useEffect, useState } from 'react'
import { ShieldCheck } from 'lucide-react'
import { api } from '../lib/api'
import { openReport, type OpenedReport, type RawReport } from '../lib/chatE2ee/session'
import { errorMessage } from '../lib/errors'
import { relativeTime } from '../lib/relativeTime'
import { SECTION_TITLE } from '../lib/typography'
import { BTN_SMALL } from '../lib/buttonStyles'
import { useChatE2ee } from '../hooks/useChatE2ee'
import { useChatEvents } from '../hooks/useChatEvents'
import { ChatEncryptionBanner } from './ChatEncryption'
import { Card } from './ui'

type Row = RawReport & { opened: OpenedReport | null }

/** Chat-Meldungen, die für die angemeldete Person verschlüsselt sind. Nur sichtbar mit Chat-Verschlüsselung. */
export default function ChatReports() {
  const { status } = useChatE2ee()
  // Ohne Verschlüsselung nichts laden und keine Live-Verbindung öffnen.
  if (status === 'off' || status === 'loading' || status === 'unavailable') return null
  return <ReportList ready={status === 'ready'} />
}

function ReportList({ ready }: { ready: boolean }) {
  const [rows, setRows] = useState<Row[]>([])
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    try {
      const { data } = await api.get<RawReport[]>('/chat/reports')
      setRows(await Promise.all(data.map(async (r) => ({ ...r, opened: await openReport(r).catch(() => null) }))))
    } catch (e) {
      setError(errorMessage(e, 'Die Meldungen konnten nicht geladen werden.'))
    }
  }, [])
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- setzt State erst nach der Antwort
    if (ready) void load()
  }, [ready, load])
  useChatEvents((event) => {
    if (event === 'chat:report' && ready) void load()
  })

  const close = async (id: number) => {
    try {
      await api.post(`/chat/reports/${id}/close`)
      await load()
    } catch (e) {
      setError(errorMessage(e, 'Die Meldung konnte nicht abgeschlossen werden.'))
    }
  }

  return (
    <Card className="p-6 mt-6">
      <h2 className={`${SECTION_TITLE} mb-4`}>Chat-Meldungen</h2>
      <ChatEncryptionBanner />
      {error && <p className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</p>}
      {ready && rows.length === 0 && <p className="text-sm text-brand-text-muted">Keine Meldungen.</p>}
      <ul className="space-y-4">
        {rows.map((r) => (
          <li key={r.id} className="p-4 border border-brand-border-subtle rounded-lg space-y-2">
            <p className="text-sm text-brand-text">
              <span className="font-medium">{r.reporterName}</span> meldet <span className="font-medium">{r.reportedName}</span>
              <span className="text-brand-text-muted"> · {relativeTime(r.createdAt)}{r.closedAt ? ' · abgeschlossen' : ''}</span>
            </p>
            {!r.opened && <p className="text-sm text-brand-text-muted">Mit deinem aktuellen Schlüssel nicht lesbar.</p>}
            {r.opened?.note && <p className="text-sm text-brand-text italic">{r.opened.note}</p>}
            {r.opened?.items.map((it) => (
              <div key={it.id} className={`p-3 rounded-lg text-sm text-brand-text ${it.id === r.messageId ? 'bg-brand-danger-light' : 'bg-brand-surface-card'}`}>
                <p className="text-xs text-brand-text-muted flex items-center gap-1">
                  {it.name}
                  {it.proven && <><ShieldCheck className="w-4 h-4" /> {it.pinned ? 'Echtheit geprüft' : 'Unterschrift gültig, Schlüssel nicht abgeglichen'}</>}
                </p>
                <p className="break-words">{it.text}</p>
                {it.images > 0 && <p className="text-xs text-brand-text-muted">{it.images} Bild(er), nicht in der Meldung enthalten</p>}
              </div>
            ))}
            {!r.closedAt && <button type="button" className={BTN_SMALL} onClick={() => void close(r.id)}>Abschließen</button>}
          </li>
        ))}
      </ul>
    </Card>
  )
}
