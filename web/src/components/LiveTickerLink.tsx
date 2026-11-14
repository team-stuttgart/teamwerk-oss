import { ListVideo, Radio } from 'lucide-react'
import { useInstance } from '../lib/instance'

interface LiveTickerLinkProps {
  url: string | null | undefined
  className?: string
}

/** Link zum Live-Ticker auf der Vereins-Homepage; der Server liefert ihn erst, wenn das Spiel läuft. */
export default function LiveTickerLink({ url, className = '' }: LiveTickerLinkProps) {
  if (!url) return null
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      className={`inline-flex items-center gap-1 text-brand-text-muted hover:text-brand-text transition-colors ${className}`}
    >
      <Radio className="w-4 h-4 shrink-0" />
      <span className="text-sm">Live-Ticker</span>
    </a>
  )
}

/**
 * Link „Alle Spiele“ auf die Startseite der Vereins-Homepage; ohne konfigurierte Homepage nichts.
 * Dort listet „Diese Woche“ alle Spiele samt Ticker-Link. Die Seite /liveticker selbst braucht
 * immer ein Token und zeigt ohne „Zu diesem Link gibt es keinen Live-Ticker“.
 */
export function LiveTickerAllLink({ className = '' }: { className?: string }) {
  const { homepage_url } = useInstance()
  if (!homepage_url.trim()) return null
  return (
    <a
      href={`${homepage_url.trim().replace(/\/+$/, '')}/`}
      target="_blank"
      rel="noopener noreferrer"
      className={`inline-flex items-center gap-1 text-brand-text-muted hover:text-brand-text transition-colors ${className}`}
    >
      <ListVideo className="w-4 h-4 shrink-0" />
      <span className="text-sm">Alle Spiele</span>
    </a>
  )
}
