import { ReactNode } from 'react'
import { ChevronRight } from 'lucide-react'

// Ausklappbarer Erklärblock im Stil der Hilfe (benutzerhandbuch.html,
// details.howto): blaue Zusammenfassung mit Pfeil, der sich beim Öffnen dreht,
// blauer Rahmen im offenen Zustand. Natives <details>, daher ohne State und
// per Tastatur bedienbar.
export default function HowtoDetails({ summary, children, defaultOpen = false, className = '' }: {
  summary: string
  children: ReactNode
  defaultOpen?: boolean
  className?: string
}) {
  return (
    <details
      open={defaultOpen}
      className={`group rounded-lg border border-brand-border-subtle bg-brand-white open:border-brand-blue ${className}`}
    >
      <summary className="flex cursor-pointer select-none list-none items-center gap-2 px-3 py-2 text-sm font-semibold text-brand-blue [&::-webkit-details-marker]:hidden">
        <ChevronRight className="w-4 h-4 shrink-0 transition-transform group-open:rotate-90" aria-hidden="true" />
        {summary}
      </summary>
      <div className="border-t border-brand-border-subtle px-3 pb-3 pt-2 pl-9 text-sm text-brand-text">
        {children}
      </div>
    </details>
  )
}
