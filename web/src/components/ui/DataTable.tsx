import type { HTMLAttributes, ReactNode, TdHTMLAttributes, ThHTMLAttributes } from 'react'
import ActionMenu from '../ActionMenu'
import { TABLE_FRAME, TABLE_ROW, TABLE_TD, TABLE_TH } from '../../lib/buttonStyles'

/** Ab welchem Breakpoint eine Spalte sichtbar ist (Tailwind-Klassen müssen als Literal stehen). */
const SHOW_FROM = {
  sm: 'hidden sm:table-cell',
  md: 'hidden md:table-cell',
  lg: 'hidden lg:table-cell',
  xl: 'hidden xl:table-cell',
} as const
const ALIGN = { left: 'text-left', right: 'text-right', center: 'text-center' } as const

interface CellProps {
  /** Spalte erst ab diesem Breakpoint zeigen (darunter `display: none`). */
  from?: keyof typeof SHOW_FROM
  align?: keyof typeof ALIGN
}

function cell(base: string, { from, align = 'left' }: CellProps, extra?: string) {
  return [base, ALIGN[align], from ? SHOW_FROM[from] : '', extra ?? ''].filter(Boolean).join(' ')
}

/** Kachel um eine Tabelle (gelbe Oberkante, `overflow-hidden`). Layout über `className` (`hidden sm:block`, `mb-4`). */
export function TableCard({ className = '', ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div className={`${TABLE_FRAME} ${className}`.trim()} {...rest} />
}

/**
 * Standard-Tabelle der App: Kachel, horizontales Scrollen, `<table class="w-full">`.
 * Kopf `<thead><tr><Th>…`, Rumpf `<tbody className={TBODY}>` mit `<Tr>`/`<Td>`.
 * `tableClassName` hängt Klassen an die `<table>` (z. B. einen Marker der Variante).
 * `card={false}` liefert nur Scroll-Container und Tabelle, wenn die Kachel schon
 * von außen kommt (Tabelle neben Kopfzeile oder Leerzustand in derselben Kachel).
 */
export function DataTable({ card = true, className = '', tableClassName = '', children }: { card?: boolean; className?: string; tableClassName?: string; children: ReactNode }) {
  const table = (
    <div className={`overflow-x-auto ${card ? '' : className}`.trim()}>
      <table className={`w-full text-sm ${tableClassName}`.trim()}>{children}</table>
    </div>
  )
  return card ? <TableCard className={className}>{table}</TableCard> : table
}

/** Klasse für `<tbody>`: dünne Trennlinie zwischen den Zeilen. */
export const TBODY = 'divide-y divide-brand-border-subtle'

export function Th({ from, align, className, ...rest }: Omit<ThHTMLAttributes<HTMLTableCellElement>, 'align'> & CellProps) {
  return <th className={cell(TABLE_TH, { from, align }, className)} {...rest} />
}

interface TdProps extends Omit<TdHTMLAttributes<HTMLTableCellElement>, 'align'>, CellProps {
  /** Gedämpfte Schrift (Nebeninformation). */
  muted?: boolean
  /** Hauptzelle der Zeile (Name, Titel). */
  strong?: boolean
  /** Zahl: rechtsbündig, Ziffern gleich breit. */
  num?: boolean
  /** Kein Zeilenumbruch (Datum, Uhrzeit, Beträge). */
  nowrap?: boolean
}

export function Td({ from, align, muted, strong, num, nowrap, className, ...rest }: TdProps) {
  const base = muted ? TABLE_TD.replace(/text-brand-text(?=\s|$)/, 'text-brand-text-muted') : TABLE_TD
  const extra = [strong ? 'font-medium' : '', num ? 'tabular-nums' : '', nowrap ? 'whitespace-nowrap' : '', className ?? ''].filter(Boolean).join(' ')
  return <td className={cell(base, { from, align: align ?? (num ? 'right' : 'left') }, extra)} {...rest} />
}

/** Anklickbarer Haupttext einer Zeile (öffnet Details oder Bearbeiten); sieht überall gleich aus. */
export function CellLink({ className = '', type = 'button', ...rest }: React.ButtonHTMLAttributes<HTMLButtonElement>) {
  return <button type={type} className={`font-medium text-left hover:underline ${className}`.trim()} {...rest} />
}

/** Aktionsspalte: immer rechtsbündig, immer das Drei-Punkte-Menü (`ActionMenu`). */
export function ActionsCell({ actions, ...rest }: { actions: Parameters<typeof ActionMenu>[0]['actions'] } & Omit<TdHTMLAttributes<HTMLTableCellElement>, 'children' | 'align'>) {
  return <Td align="right" {...rest}><ActionMenu actions={actions} /></Td>
}

/** Leerzeile einer Tabelle („Noch keine …“, „Laden…“): eine Zelle über alle Spalten, gedämpft und zentriert. */
export function EmptyRow({ cols, children }: { cols: number; children: ReactNode }) {
  return <tr><Td colSpan={cols} muted align="center" className="py-6">{children}</Td></tr>
}

/** Zeile mit Hover; mit `onClick` zusätzlich als klickbar gekennzeichnet. */
export function Tr({ className = '', onClick, ...rest }: HTMLAttributes<HTMLTableRowElement>) {
  return <tr onClick={onClick} className={`${TABLE_ROW} ${onClick ? 'cursor-pointer' : ''} ${className}`.trim()} {...rest} />
}
