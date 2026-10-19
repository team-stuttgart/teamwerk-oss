import type { ReactNode } from 'react'
import { PAGE_HEADER, PAGE_HEADER_TABS } from '../../lib/buttonStyles'
import { PAGE_TITLE } from '../../lib/typography'

export interface PageHeaderProps {
  title: ReactNode
  /** Kleine Zeile unter dem Titel (Saison, Mannschaft, Datum). */
  subtitle?: ReactNode
  /** Header-Controls rechts neben dem Titel. */
  actions?: ReactNode
  /** Zeile unter dem Titel: Suche, Chips. */
  filters?: ReactNode
  /** Tab-Leiste als letzte Zeile (`Tabs`); die Kopfzeile verzichtet dann auf ihre eigene Linie. */
  tabs?: ReactNode
  className?: string
}

/**
 * Kopfzeile einer App-Seite (fixiert beim Scrollen). In der Variante `matchday`
 * zeichnet `matchday.css` darauf den Hallenboden mit Spielfeldlinien.
 * Muss direktes Kind des Seiten-Wrappers sein (siehe `PAGE_HEADER`).
 */
export default function PageHeader({ title, subtitle, actions, filters, tabs, className = 'mb-4' }: PageHeaderProps) {
  return (
    <div className={`${tabs ? PAGE_HEADER_TABS : PAGE_HEADER} ${className}`.trim()}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <h1 className={PAGE_TITLE}>{title}</h1>
          {subtitle && <p className="text-sm text-brand-text-muted ui-subtitle">{subtitle}</p>}
        </div>
        {actions && <div className="flex flex-wrap items-center gap-1.5">{actions}</div>}
      </div>
      {filters && <div className="mt-3 flex flex-wrap items-center gap-1.5">{filters}</div>}
      {tabs && <div className="mt-3">{tabs}</div>}
    </div>
  )
}
