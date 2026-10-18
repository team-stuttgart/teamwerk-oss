import { StickyNote } from 'lucide-react'
import LinkifiedText from './LinkifiedText'

type EventNoteIndicatorProps = {
  variant: 'icon' | 'inline'
  note: string
  className?: string
}

/**
 * Markiert einen Termin mit einem Hinweis. Rendert nichts, wenn kein Hinweis
 * vorhanden ist (note leer/whitespace).
 *
 * - `icon`   → kompakter Notizzettel, voller Text als title-Tooltip.
 * - `inline` → Notizzettel + voller Hinweistext in einer eigenen Zeile;
 *   URLs darin (z. B. kopierter Dokument-Link zum Turnierplan) sind klickbar.
 */
export default function EventNoteIndicator({ variant, note, className = '' }: EventNoteIndicatorProps) {
  if (note.trim() === '') return null

  if (variant === 'icon') {
    return (
      <span
        aria-label="Hinweis vorhanden"
        title={`Hinweis: ${note}`}
        className={`inline-flex items-center ${className}`}
      >
        <StickyNote className="w-4 h-4 text-brand-text-muted" />
      </span>
    )
  }

  return (
    <div className={`flex items-start gap-2 text-sm text-brand-text ${className}`}>
      <StickyNote className="w-4 h-4 mt-0.5 shrink-0 text-brand-text-muted" />
      <span className="whitespace-pre-wrap min-w-0 wrap-break-word">
        <LinkifiedText text={note} />
      </span>
    </div>
  )
}
