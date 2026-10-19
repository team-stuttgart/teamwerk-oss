import type { ReactNode } from 'react'
import { TAB, TAB_ACTIVE, TAB_BAR, TAB_INACTIVE } from '../../lib/buttonStyles'

export interface TabItem<K extends string> {
  key: K
  label: ReactNode
  icon?: ReactNode
}

export interface TabsProps<K extends string> {
  items: TabItem<K>[]
  value: K
  onChange: (key: K) => void
  label: string
  className?: string
}

/** Tab-Leiste unter einer Überschrift; scrollt auf Mobile seitlich. */
export default function Tabs<K extends string>({ items, value, onChange, label, className = '' }: TabsProps<K>) {
  return (
    <div role="tablist" aria-label={label} className={`${TAB_BAR} ${className}`.trim()}>
      {items.map(it => (
        <button
          key={it.key}
          type="button"
          role="tab"
          aria-selected={it.key === value}
          onClick={() => onChange(it.key)}
          className={`${TAB} ${it.key === value ? TAB_ACTIVE : TAB_INACTIVE}`}
        >
          {it.icon}
          {it.label}
        </button>
      ))}
    </div>
  )
}
