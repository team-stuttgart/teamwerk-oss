import type { HTMLAttributes } from 'react'
import { CARD } from '../../lib/buttonStyles'

/** Kachel. Innenabstand und Layout über `className` (`p-6`, `overflow-hidden`). */
export default function Card({ className = '', ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div className={`${CARD} ${className}`.trim()} {...rest} />
}
