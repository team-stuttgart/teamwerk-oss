import type { ReactNode } from 'react'
import { PAGE_HEADER, PAGE_HEADER_TABS } from '../../lib/buttonStyles'
import { PAGE_TITLE } from '../../lib/typography'
import { useUiVariant } from '../../lib/uiVariant'

export interface PageHeaderProps {
  title: ReactNode
  /** Kleine Zeile unter dem Titel (Saison, Mannschaft, Datum, Status). */
  subtitle?: ReactNode
  /** Header-Controls rechts neben dem Titel. */
  actions?: ReactNode
  /** Zeile unter dem Titel: Suche, Chips. */
  filters?: ReactNode
  /** Tab-Leiste als letzte Zeile (`Tabs`); die Kopfzeile verzichtet dann auf ihre eigene Linie. */
  tabs?: ReactNode
  /**
   * Breite des Inhalts im Kopf (z. B. `max-w-2xl`) für schmale Seiten: der Kopf selbst
   * reicht über die ganze Breite, Titel und Aktionen fluchten mit dem Inhalt darunter.
   */
  width?: string
  /**
   * Klassisch ohne fixierten Kopf (nur Titelzeile mit `className`): für Seiten, die
   * klassisch nie einen hatten (Detail- und Formularseiten). Die Variante matchday
   * bekommt immer den Seitenkopf.
   */
  plainInClassic?: boolean
  className?: string
}

/**
 * Kopfzeile einer App-Seite (fixiert beim Scrollen). In der Variante `matchday`
 * zeichnet `matchday.css` darauf den Hallenboden mit Spielfeldlinien.
 * Muss direktes Kind des Seiten-Wrappers sein (siehe `PAGE_HEADER`), also nie in
 * einem `max-w-*`; schmale Seiten geben die Breite über `width`.
 */
export default function PageHeader({ title, subtitle, actions, filters, tabs, width, plainInClassic, className = 'mb-4' }: PageHeaderProps) {
  const variant = useUiVariant()
  const plain = plainInClassic && variant !== 'matchday'
  const frame = plain ? '' : tabs ? PAGE_HEADER_TABS : PAGE_HEADER
  const body = (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <h1 className={PAGE_TITLE}>{title}</h1>
          {subtitle && <div className="text-sm text-brand-text-muted ui-subtitle">{subtitle}</div>}
        </div>
        {actions && <div className="flex flex-wrap items-center gap-1.5">{actions}</div>}
      </div>
      {filters && <div className="mt-3 flex flex-wrap items-center gap-1.5">{filters}</div>}
      {tabs && <div className="mt-3">{tabs}</div>}
    </>
  )
  return (
    <div className={`${frame} ${className}`.trim()}>
      {width ? <div className={width}>{body}</div> : body}
    </div>
  )
}
