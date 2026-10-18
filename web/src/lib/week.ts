/**
 * Wochenrechnung der Kalender-Wochensicht (kalender-wochensicht).
 *
 * Eine Woche ist Montag bis Sonntag (ISO 8601). Alle Daten sind lokale
 * Kalendertage im Format YYYY-MM-DD; gerechnet wird über `T12:00:00`, damit
 * Zeitumstellung und UTC-Versatz nie einen Tag verschieben (Gotcha
 * „SQLite DATE-Felder“).
 */

const MONTHS_LONG = ['Januar', 'Februar', 'März', 'April', 'Mai', 'Juni',
  'Juli', 'August', 'September', 'Oktober', 'November', 'Dezember']
const MONTHS_SHORT = ['Jan', 'Feb', 'März', 'Apr', 'Mai', 'Juni',
  'Juli', 'Aug', 'Sep', 'Okt', 'Nov', 'Dez']

function parse(day: string): Date {
  return new Date(day.slice(0, 10) + 'T12:00:00')
}

export function formatDay(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export function addDays(day: string, n: number): string {
  const d = parse(day)
  d.setDate(d.getDate() + n)
  return formatDay(d)
}

/** Montag der Woche, die `day` enthält. */
export function weekStartOf(day: string): string {
  const d = parse(day)
  const offset = (d.getDay() + 6) % 7
  d.setDate(d.getDate() - offset)
  return formatDay(d)
}

/** Die sieben Tage Mo–So ab dem Montag `start`. */
export function weekDays(start: string): string[] {
  return Array.from({ length: 7 }, (_, i) => addDays(start, i))
}

/** ISO-Kalenderwoche (KW) eines Tages. */
export function isoWeek(day: string): number {
  const d = parse(day)
  // Donnerstag derselben Woche bestimmt das Jahr der KW.
  d.setDate(d.getDate() + 3 - ((d.getDay() + 6) % 7))
  const jan4 = new Date(d.getFullYear(), 0, 4, 12)
  return 1 + Math.round(((d.getTime() - jan4.getTime()) / 86400000 - 3 + ((jan4.getDay() + 6) % 7)) / 7)
}

/**
 * Beschriftung der Woche, z. B. „KW 43 · 19.–25. Oktober 2026“ (kurz: „KW 43 ·
 * 19.–25. Okt“). Über Monats- bzw. Jahresgrenzen trägt der erste Tag seinen
 * Monat bzw. sein Jahr mit.
 */
export function formatWeekLabel(start: string, short = false): string {
  const a = parse(start)
  const b = parse(addDays(start, 6))
  const months = short ? MONTHS_SHORT : MONTHS_LONG
  const year = short ? '' : ` ${b.getFullYear()}`
  let from = `${a.getDate()}.`
  if (a.getMonth() !== b.getMonth()) from += ` ${months[a.getMonth()]}`
  if (!short && a.getFullYear() !== b.getFullYear()) from += ` ${a.getFullYear()}`
  return `KW ${isoWeek(start)} · ${from}–${b.getDate()}. ${months[b.getMonth()]}${year}`
}

/** Wert eines `?date=`-Parameters als Montag seiner Woche, sonst die aktuelle Woche. */
export function weekFromParam(param: string | null, today: Date = new Date()): string {
  if (param && /^\d{4}-\d{2}-\d{2}$/.test(param) && !isNaN(parse(param).getTime())) {
    return weekStartOf(param)
  }
  return weekStartOf(formatDay(today))
}
