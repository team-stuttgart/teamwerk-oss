import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { HEADER_CTRL, HEADER_NEUTRAL, HEADER_PRIMARY } from '../../lib/buttonStyles'

export interface ChipProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'onChange'> {
  selected: boolean
  onToggle?: () => void
  icon?: ReactNode
}

/** Filter- oder Ansichts-Chip. Zustand über `aria-pressed`. */
export function Chip({ selected, onToggle, icon, className = '', children, ...rest }: ChipProps) {
  return (
    <button
      type="button"
      aria-pressed={selected}
      onClick={onToggle}
      className={`${HEADER_CTRL} ${selected ? HEADER_PRIMARY : HEADER_NEUTRAL} ui-chip ${className}`.trim()}
      {...rest}
    >
      {icon}
      {children}
    </button>
  )
}

/** Reihe von Chips; bricht auf schmalen Bildschirmen nicht um, sondern scrollt. */
export function ChipGroup({ label, className = '', children }: { label: string; className?: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label} className={`flex gap-1.5 overflow-x-auto scrollbar-none [&::-webkit-scrollbar]:hidden ui-chipgroup ${className}`.trim()}>
      {children}
    </div>
  )
}
