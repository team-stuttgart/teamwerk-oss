import type { ReactNode } from 'react'
import { LIST_ROW } from '../../lib/buttonStyles'

export interface ListRowProps {
  title: ReactNode
  subtitle?: ReactNode
  leading?: ReactNode
  trailing?: ReactNode
  onClick?: () => void
  className?: string
}

/** Listenzeile; mit `onClick` als Button (ganze Zeile antippbar). */
export default function ListRow({ title, subtitle, leading, trailing, onClick, className = '' }: ListRowProps) {
  const body = (
    <>
      {leading && <span className="shrink-0">{leading}</span>}
      <span className="flex-1 min-w-0 text-left">
        <span className="block font-medium text-brand-text truncate">{title}</span>
        {subtitle && <span className="block text-sm text-brand-text-muted truncate">{subtitle}</span>}
      </span>
      {trailing && <span className="shrink-0">{trailing}</span>}
    </>
  )
  const cls = `${LIST_ROW} ${className}`.trim()
  return onClick
    ? <button type="button" onClick={onClick} className={`${cls} w-full hover:bg-brand-table-select transition-colors`}>{body}</button>
    : <div className={cls}>{body}</div>
}
