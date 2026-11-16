// Einheitliche Darstellung von Zelleninhalten in Tabellen (Komponente DataTable).

import { formatBetrag } from './sepa'

/** Platzhalter für „kein Wert“ in jeder Tabellenzelle (Gedankenstrich, nicht „-“ oder „—“). */
export const EMPTY = '–'

/** Wert oder Platzhalter; leere Strings, null und undefined gelten als „kein Wert“. */
export function orDash(value: string | number | null | undefined): string | number {
  return value === null || value === undefined || value === '' ? EMPTY : value
}

/** "2026-09-01" oder "2026-09-01T00:00:00Z" → "01.09.2026"; leer → Platzhalter. */
export function formatDate(iso?: string | null): string {
  if (!iso) return EMPTY
  const [y, m, d] = iso.slice(0, 10).split('-')
  return y && m && d ? `${d}.${m}.${y}` : iso
}

/** Cent → "96,00 €" (deutsches Format mit Komma); null → Platzhalter. */
export function formatEuro(cent?: number | null): string {
  return cent === null || cent === undefined ? EMPTY : formatBetrag(cent)
}
