import { ChevronDown, ChevronUp } from 'lucide-react'

/** Standardlänge einer Rangliste, bevor „Alle anzeigen“ erscheint. */
export const PREVIEW_ROWS = 10

/** Fußzeile einer gekürzten Liste: klappt auf alle Zeilen aus und wieder ein. */
export default function ShowMoreFooter({ total, expanded, onToggle }: {
  total: number
  expanded: boolean
  onToggle: () => void
}) {
  if (total <= PREVIEW_ROWS) return null
  const Icon = expanded ? ChevronUp : ChevronDown
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-expanded={expanded}
      className="w-full flex items-center justify-center gap-1 px-4 py-2.5 sm:py-2 text-sm text-brand-text-muted hover:text-brand-text hover:bg-brand-table-select transition-colors border-t border-brand-border-subtle"
    >
      <Icon className="w-4 h-4" />
      {expanded ? 'Weniger anzeigen' : `Alle ${total} anzeigen`}
    </button>
  )
}
