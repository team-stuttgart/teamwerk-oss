import type { HTMLAttributes } from 'react'
import { STAMP, STAMP_ACCENT, STAMP_DANGER, STAMP_INK, STAMP_MUTED, STAMP_NEUTRAL, STAMP_OK, STAMP_WARN } from '../../lib/buttonStyles'

const TONE = {
  neutral: STAMP_NEUTRAL, accent: STAMP_ACCENT, ink: STAMP_INK, muted: STAMP_MUTED,
  ok: STAMP_OK, warn: STAMP_WARN, danger: STAMP_DANGER,
} as const

export interface StampProps extends HTMLAttributes<HTMLSpanElement> {
  tone?: keyof typeof TONE
}

/** Status-Etikett (Status, Rolle, Zähler). */
export default function Stamp({ tone = 'neutral', className = '', ...rest }: StampProps) {
  return <span className={`${STAMP} ${TONE[tone]} ${className}`.trim()} {...rest} />
}
