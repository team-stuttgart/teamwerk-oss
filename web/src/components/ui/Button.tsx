import { forwardRef, type ButtonHTMLAttributes } from 'react'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, BTN_SMALL_DANGER } from '../../lib/buttonStyles'

const VARIANT = {
  primary: BTN_PRIMARY,
  secondary: BTN_SECONDARY,
  danger: BTN_DANGER,
  small: BTN_SMALL,
  smallDanger: BTN_SMALL_DANGER,
} as const

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** Rolle: Bestätigung (`primary`), Abbrechen (`secondary`), destruktiv, oder klein in einer Zeile. */
  variant?: keyof typeof VARIANT
}

/** Formular-, Modal- und Zeilen-Aktion. Layout-Klassen (`w-full`, `mt-4`) über `className`. */
const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = 'primary', className = '', type = 'button', ...rest }, ref,
) {
  return <button ref={ref} type={type} className={`${VARIANT[variant]} ${className}`.trim()} {...rest} />
})

export default Button
