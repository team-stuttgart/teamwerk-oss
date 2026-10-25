import { Radio } from 'lucide-react'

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
