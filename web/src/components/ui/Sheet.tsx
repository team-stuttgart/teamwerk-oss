import { useId, useRef, type ReactNode } from 'react'
import { X } from 'lucide-react'
import { MODAL } from '../../lib/buttonStyles'
import { MODAL_TITLE } from '../../lib/typography'
import { useDialogA11y } from '../../lib/useDialogA11y'
import { useEscapeKey } from '../../lib/useEscapeKey'

export interface SheetProps {
  open: boolean
  title: ReactNode
  onClose: () => void
  /** Aktionen am Fuß (z. B. zwei `Button`). */
  footer?: ReactNode
  maxWidthClass?: string
  children: ReactNode
}

/**
 * Dialog. Klassisch zentriertes Modal; in der Variante `matchday` auf dem Handy
 * ein Blatt von unten (Marker `ui-sheet`, Regeln in `matchday.css`).
 */
export default function Sheet({ open, title, onClose, footer, maxWidthClass = 'max-w-md', children }: SheetProps) {
  const titleId = useId()
  const ref = useRef<HTMLDivElement>(null)
  useEscapeKey(open ? onClose : null)
  useDialogA11y(ref, open)
  if (!open) return null
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center ui-sheet">
      <div className="fixed inset-0 bg-brand-ink/40" onClick={onClose} />
      <div
        ref={ref}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        className={`relative ${MODAL} ${maxWidthClass} mx-4 w-full max-h-[90vh] overflow-y-auto ui-sheet-panel`}
      >
        <div className="flex items-center justify-between gap-3 px-6 py-4 border-b border-brand-border-subtle">
          <h2 id={titleId} className={MODAL_TITLE}>{title}</h2>
          <button type="button" onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>
        <div className="p-6 space-y-4">{children}</div>
        {footer && <div className="flex gap-2 justify-end px-6 py-4 border-t border-brand-border-subtle">{footer}</div>}
      </div>
    </div>
  )
}
