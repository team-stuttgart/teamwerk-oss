import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { FileUser } from 'lucide-react'
import { aktePath } from '../lib/playerDevelopment'

/**
 * Kaderliste in Mein Team: Tabelle mit Rückennummer und Name, darin
 * Personen-Chip, Akte-Link und Stempel. Gemeinsam für die Reiter „Team“ und
 * „Entwicklung“, damit beide gleich aussehen; „Entwicklung“ hängt rechts eine
 * Wertspalte an.
 */
export function RosterTable({ header = false, children }: {
  header?: boolean
  children: ReactNode
}) {
  return (
    <div className="overflow-x-auto -mx-5 px-5">
      <table className="w-full text-sm">
        {header && (
          <thead>
            <tr className="text-left">
              <th className="pb-2 pr-4 text-xs text-brand-text-muted font-medium">#</th>
              <th className="pb-2 text-xs text-brand-text-muted font-medium">Name</th>
            </tr>
          </thead>
        )}
        <tbody>{children}</tbody>
      </table>
    </div>
  )
}

export function RosterRow({ jersey, me = false, trailing, children }: {
  jersey: number | null | undefined
  me?: boolean
  trailing?: ReactNode
  children: ReactNode
}) {
  return (
    <tr className="border-t border-brand-border-subtle ui-team-row">
      <td className="py-2 pr-4 text-brand-text-muted w-8">{jersey != null ? jersey : '–'}</td>
      <td className="py-2">
        <div className={`flex flex-wrap items-center gap-1.5 ${me ? 'font-semibold' : ''}`}>{children}</div>
      </td>
      {trailing !== undefined && <td className="py-2 pl-4 text-right whitespace-nowrap">{trailing}</td>}
    </tr>
  )
}

/** Zwischenzeile über dem erweiterten Kader. */
export function RosterHeading({ children }: { children: ReactNode }) {
  return <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">{children}</p>
}

/** Stempel neben dem Namen (Strafenwart, Aufgaben, Entwicklungsziel). */
export function RosterStamp({ children }: { children: ReactNode }) {
  return (
    <span className="inline-flex items-center rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text-muted ui-team-stamp">
      {children}
    </span>
  )
}

export function AkteLink({ memberId, name, tab }: { memberId: number; name: string; tab?: string }) {
  return (
    <Link to={aktePath(memberId, tab)} aria-label={`Spielerakte ${name}`} title="Spielerakte"
      className="inline-flex items-center text-brand-text-muted hover:text-brand-text">
      <FileUser className="w-4 h-4" />
    </Link>
  )
}
