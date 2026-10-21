import type { ReactNode } from 'react'
import { Check, X } from 'lucide-react'
import { useUiVariant } from '../../lib/uiVariant'

export type RsvpState = 'yes' | 'no' | 'maybe' | 'none'

/** Fragezeichen ohne Kreis (lucide hat nur HelpCircle); Strichstärke wie die übrigen Icons. */
export function QuestionMark({ className = '' }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={3} strokeLinecap="square" className={className} aria-hidden="true">
      <path d="M8.5 9a3.5 3.5 0 1 1 5 3.2c-1 .5-1.5 1.2-1.5 2.3M12 18.5v.5" />
    </svg>
  )
}

export interface RsvpMarkProps {
  state: RsvpState
  /** Bisheriges Symbol der klassischen Oberfläche; ohne Variante wird genau das gerendert. */
  classic: ReactNode
  /** Zugängliche Bezeichnung des Zustands; ohne Label ist die Marke dekorativ (Bezeichnung trägt der Aufrufer). */
  label?: string
  className?: string
}

/**
 * Rückmeldung als Kästchen (Change ui-matchday-regeln). In der Variante `matchday` überall gleich:
 * Zusage Ink-Haken auf Grün, Absage weißes Kreuz auf Rot, vielleicht „?“ in weißer Box,
 * keine Rückmeldung leere weiße Box mit Ink-Rahmen (Regeln in `matchday.css`, Marker `ui-rsvp-mark-*`).
 * Klassisch bleibt das übergebene Symbol unverändert.
 */
export default function RsvpMark({ state, classic, label, className = '' }: RsvpMarkProps) {
  if (useUiVariant() !== 'matchday') return <>{classic}</>
  const icon = state === 'yes' ? <Check /> : state === 'no' ? <X /> : state === 'maybe' ? <QuestionMark /> : null
  return (
    <span
      className={`ui-rsvp-mark ui-rsvp-mark-${state} ${className}`.trim()}
      {...(label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true })}
    >
      {icon}
    </span>
  )
}
