import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'

export interface BottomNavItem {
  key: string
  label: string
  icon: ReactNode
  /** Ziel; ohne `to` ist der Eintrag ein Button (`onClick`). */
  to?: string
  onClick?: () => void
  /** Routen-Präfixe, für die der Eintrag aktiv ist. */
  match?: string[]
  badge?: number
}

function isActive(item: BottomNavItem, path: string): boolean {
  return (item.match ?? (item.to ? [item.to] : [])).some(p => (p === '/' ? path === '/' : path === p || path.startsWith(p + '/')))
}

/**
 * Tab-Leiste am unteren Rand (nur Variante `matchday`, nur Handy; AppShell
 * entscheidet). Ist kein Eintrag aktiv, gilt der mit `fallbackActive`.
 */
export default function BottomNav({ items, fallbackActive }: { items: BottomNavItem[]; fallbackActive?: string }) {
  const { pathname } = useLocation()
  const activeKey = items.find(it => isActive(it, pathname))?.key ?? fallbackActive
  return (
    <nav aria-label="Hauptnavigation" className="ui-bottomnav shrink-0 grid bg-brand-ink" style={{ gridTemplateColumns: `repeat(${items.length}, 1fr)` }}>
      {items.map(it => {
        const active = it.key === activeKey
        const cls = `ui-bottomnav-item relative flex flex-col items-center justify-center gap-0.5 h-14 ${active ? 'bg-brand-accent text-brand-ink' : 'text-brand-white/70'}`
        const inner = (
          <>
            {it.icon}
            <span className="ui-bottomnav-label">{it.label}</span>
            {!!it.badge && it.badge > 0 && (
              <span aria-hidden="true" className="absolute top-1.5 left-1/2 ml-2 min-w-4 h-4 px-1 rounded-full bg-brand-accent text-brand-ink text-[10px] font-bold leading-4 text-center ring-1 ring-brand-ink">
                {it.badge > 99 ? '99+' : it.badge}
              </span>
            )}
          </>
        )
        const label = it.badge ? `${it.label}, ${it.badge} ungelesen` : it.label
        return it.to
          ? <Link key={it.key} to={it.to} aria-current={active ? 'page' : undefined} aria-label={label} className={cls}>{inner}</Link>
          : <button key={it.key} type="button" onClick={it.onClick} aria-label={label} aria-expanded={undefined} className={cls}>{inner}</button>
      })}
    </nav>
  )
}
