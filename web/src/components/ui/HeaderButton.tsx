import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from 'react'
import { HEADER_CTRL, HEADER_CTRL_ICON, HEADER_DANGER, HEADER_GHOST, HEADER_NEUTRAL, HEADER_PRIMARY } from '../../lib/buttonStyles'

const TONE = { primary: HEADER_PRIMARY, neutral: HEADER_NEUTRAL, danger: HEADER_DANGER, ghost: HEADER_GHOST } as const

export interface HeaderButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  tone?: keyof typeof TONE
  icon?: ReactNode
  /** Ohne Beschriftung: `aria-label` ist dann Pflicht. */
  iconOnly?: boolean
}

/** Bedienelement in der Zeile der Seitenüberschrift (Aktion, Umschalter). */
const HeaderButton = forwardRef<HTMLButtonElement, HeaderButtonProps>(function HeaderButton(
  { tone = 'neutral', icon, iconOnly = false, className = '', type = 'button', children, ...rest }, ref,
) {
  const base = iconOnly ? HEADER_CTRL_ICON : HEADER_CTRL
  return (
    <button ref={ref} type={type} className={`${base} ${TONE[tone]} ${className}`.trim()} {...rest}>
      {icon}
      {!iconOnly && children}
    </button>
  )
})

export default HeaderButton
