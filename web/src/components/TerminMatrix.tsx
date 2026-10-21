import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Calendar, Circle, Dumbbell, HelpCircle, Home, Minus, Plane, ThumbsDown, ThumbsUp, UserCheck, UserX } from 'lucide-react'
import { getEventColors } from '../lib/eventColors'
import { LINEUP_LABEL, LINEUP_MATRIX_IN_FRAME, LINEUP_MATRIX_SURFACE, LINEUP_SHAPE, type LineupState } from '../lib/lineup'
import {
  cellTitle,
  formatColumnDate,
  formatParticipation,
  isCellRespondable,
  participation,
  terminDetailPath,
  type MatrixCell,
  type RsvpMatrix,
} from '../lib/terminMatrix'
import { CARD } from '../lib/buttonStyles'
import { RsvpMark } from './ui'
import { useUiVariant } from '../lib/uiVariant'

const WEEKDAY_SHORT = ['So', 'Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa']
/** Kurzer Wochentag zu "YYYY-MM-DD" (Variante matchday: Spaltenkopf). */
function weekdayShort(date: string): string {
  return WEEKDAY_SHORT[new Date(date.slice(0, 10) + 'T12:00:00').getDay()]
}

const TYPE_ICON = {
  training: Dumbbell,
  heim: Home,
  'auswärts': Plane,
  generisch: Calendar,
} as const

const TYPE_LABEL = {
  training: 'Training',
  heim: 'Heimspiel',
  'auswärts': 'Auswärtsspiel',
  generisch: 'Sonstiges',
} as const

/** Marker je Typ für die Variante matchday (Spaltenkopf in Trikotfarben, Regeln in matchday.css). */
const TYPE_MARKER = {
  training: 'ui-mx-t-tr',
  heim: 'ui-mx-t-heim',
  'auswärts': 'ui-mx-t-aus',
  generisch: 'ui-mx-t-ev',
} as const

/**
 * Symbol + Beschriftung einer Zelle. Anwesenheit (Trainer-Sicht) geht vor der
 * Rückmeldung. Auf der grünen Fläche (aufgestellt + zugesagt) ist das Symbol weiß,
 * sonst behält es seine Farbe.
 */
function cellView(cell: MatrixCell): { icon: ReactNode; label: string } {
  const cls = 'w-4 h-4 mx-auto'  // ui-mx-*: Marker für die Variante matchday (Farbe/Form per CSS)
  const filled = isLineupFilled(cell)
  const tone = (base: string) => (filled ? 'text-white' : base)
  if (cell.present === true) return { icon: <UserCheck className={`${cls} ui-mx-pa ${tone('text-brand-green')}`} />, label: 'anwesend' }
  if (cell.present === false) return { icon: <UserX className={`${cls} ui-mx-pn ${tone('text-brand-danger')}`} />, label: 'gefehlt' }
  if (cell.unavailable) return { icon: <Minus className={`${cls} ui-mx-none ${tone('text-brand-text-subtle')}`} />, label: 'für die Serie abgemeldet' }
  const faded = cell.is_default ? (filled ? ' opacity-60' : ' opacity-40') : ''
  const suffix = cell.is_default ? ' (Voreinstellung)' : ''
  switch (cell.status) {
    case 'confirmed':
      return { icon: <RsvpMark state="yes" className={faded} classic={<ThumbsUp className={`${cls} ui-mx-yes ${tone('text-brand-green')}${faded}`} />} />, label: `zugesagt${suffix}` }
    case 'declined':
      return { icon: <RsvpMark state="no" className={faded} classic={<ThumbsDown className={`${cls} ui-mx-no ${tone('text-brand-danger')}${faded}`} />} />, label: `abgesagt${suffix}` }
    case 'maybe':
      return { icon: <RsvpMark state="maybe" classic={<HelpCircle className={`${cls} ui-mx-maybe ${tone('text-brand-warning')}`} />} />, label: 'vielleicht' }
    default:
      return { icon: <RsvpMark state="none" classic={<Circle className={`${cls} ui-mx-ring ${tone('text-brand-text-subtle')}`} />} />, label: 'keine Rückmeldung' }
  }
}

/** Volle grüne Fläche nur bei aufgestellt UND zugesagt; sonst bei „aufgestellt" nur der grüne Rahmen. */
function isLineupFilled(cell: MatrixCell): boolean {
  return cell.lineup === 'in' && cell.status === 'confirmed'
}

/**
 * Gestrichelte Diagonale (links unten nach rechts oben) für „nicht aufgestellt",
 * hinter dem Symbol. Strichstärke und Strichlänge in px, unabhängig von der Boxgröße.
 */
function LineupDiagonal() {
  return (
    <svg
      data-lineup-diagonal
      aria-hidden="true"
      className="absolute inset-0 w-full h-full text-brand-text-subtle pointer-events-none"
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
    >
      <line x1="0" y1="100" x2="100" y2="0" stroke="currentColor" strokeWidth="1.5" strokeDasharray="2 2" vectorEffect="non-scaling-stroke" />
    </svg>
  )
}

/** Box gleicher Geometrie in jeder Zelle; ohne Aufstellung unsichtbar. */
function LineupBox({ lineup, filled, children }: { lineup: LineupState | undefined; filled: boolean; children: ReactNode }) {
  const surface = !lineup ? 'border-transparent' : lineup === 'in' && !filled ? LINEUP_MATRIX_IN_FRAME : LINEUP_MATRIX_SURFACE[lineup]
  const mark = !lineup ? '' : lineup === 'in' ? (filled ? 'ui-mx-lu-in' : 'ui-mx-lu-frame') : `ui-mx-lu-${lineup}`
  return (
    <span
      data-lineup={lineup}
      className={`ui-mx-box ${mark} relative w-full min-w-11 h-8 flex items-center justify-center ${LINEUP_SHAPE} ${surface}`}
    >
      {lineup === 'out' && <LineupDiagonal />}
      <span className="relative">{children}</span>
    </span>
  )
}

interface Props {
  matrix: RsvpMatrix
  /** Indizes der sichtbaren Spalten (Typ-Filter), siehe `visibleColumns`. */
  columns: number[]
  /** "YYYY-MM-DD" — trennt „Bisher" von „Geplant". */
  today: string
  /** Tipp auf eine antwortbare Zelle (eigene Zeile, Kind). */
  onCellClick?: (row: number, col: number) => void
  /** Darf nach der Rückmeldefrist noch ändern (Trainer/Vorstand). */
  canOverrideCutoff?: boolean
}

export default function TerminMatrix({ matrix, columns, today, onCellClick, canOverrideCutoff = false }: Props) {
  const { events, members } = matrix
  const matchday = useUiVariant() === 'matchday'
  const withPresence = members.some(m => m.cells.some(c => c.present !== undefined))
  // Abgesagte Termine stehen als durchgestrichene Spalte in der Tabelle, zählen
  // hier aber nicht mit — wie im Nenner der Teilnahme-Quote.
  const held = columns.filter(i => !events[i].cancelled)
  const counts = {
    training: held.filter(i => events[i].event_type === 'training').length,
    spiele: held.filter(i => events[i].event_type === 'heim' || events[i].event_type === 'auswärts').length,
    sonstige: held.filter(i => events[i].event_type === 'generisch').length,
  }
  // Variante matchday: dicker Trenner zwischen „Bisher" und „Geplant" vor der ersten Spalte ab heute.
  const sepCol = columns.findIndex(i => events[i].date.slice(0, 10) >= today)
  const sepIdx = sepCol > 0 ? columns[sepCol] : -1
  const sepClass = (i: number) => (i === sepIdx ? ' ui-mx-sep' : '')
  // Fußzeile „dabei": erfasste Anwesenheit (Trainer-Sicht), sonst Zusage; abgesagte Termine zählen nicht.
  const dabei = (i: number) => members.filter(m => (m.cells[i].present !== undefined ? m.cells[i].present === true : m.cells[i].status === 'confirmed')).length

  if (members.length === 0) {
    return (
      <div className={`${CARD} p-8 text-center`}>
        <p className="text-brand-text-muted">Für diese Mannschaft ist in der aktiven Saison kein Kader hinterlegt.</p>
      </div>
    )
  }

  return (
    <div className="ui-mx space-y-3">
      <p className="ui-mx-counts p-3 bg-brand-surface-card rounded-lg text-sm text-brand-text-muted">
        <span className="font-semibold text-brand-text">{counts.training}</span> Trainings
        {' | '}<span className="font-semibold text-brand-text">{counts.spiele}</span> Spiele
        {' | '}<span className="font-semibold text-brand-text">{counts.sonstige}</span> Sonstige
      </p>

      <div className={`${CARD} ui-mx-card overflow-hidden`}>
        {/* Eigener Scrollbereich in beiden Achsen, höhenbegrenzt: nur so hat
            `sticky top-0` am Kopf einen Bezug. Mit overflow-x-auto allein wäre
            der Wrapper Scroll-Container ohne senkrechten Scroll (den macht <main>).
            Die Höhe lässt Platz für die Legende darunter: ist <main> ganz nach unten
            gescrollt, bleibt der Kopf trotzdem sichtbar. Gemessen an der engsten
            Lage — mobil (App-Kopfleiste + fünfzeilige Legende) und 640 px mit
            Seitenleiste (dreizeilige Legende); 8rem reichte dort nicht. */}
        <div className="overflow-auto max-h-[calc(100dvh-13rem)]">
          <table className="ui-mx-table border-separate border-spacing-0 text-sm">
            <thead>
              <tr>
                <th
                  scope="col"
                  className="ui-mx-name ui-mx-th sticky top-0 left-0 z-30 bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left border-b border-r border-brand-border-subtle"
                >
                  Spieler
                </th>
                <th scope="col" title="Vergangene Termine: erfasste Anwesenheit, sonst Zusage" className="ui-mx-th hidden sm:table-cell sticky top-0 z-20 bg-brand-surface-card text-brand-text-muted text-xs uppercase px-3 py-3 text-left border-b border-brand-border-subtle whitespace-nowrap">
                  Bisher
                </th>
                <th scope="col" title="Heutige und künftige Termine: Zusagen" className="ui-mx-th hidden sm:table-cell sticky top-0 z-20 bg-brand-surface-card text-brand-text-muted text-xs uppercase px-3 py-3 text-left border-b border-r border-brand-border-subtle whitespace-nowrap">
                  Geplant
                </th>
                {columns.map(i => {
                  const ev = events[i]
                  const Icon = TYPE_ICON[ev.event_type] ?? Calendar
                  const title = `${TYPE_LABEL[ev.event_type] ?? ''} ${formatColumnDate(ev.date)} ${ev.time}${ev.title ? ` – ${ev.title}` : ''}${ev.cancelled ? ' (abgesagt)' : ''}`
                  return (
                    <th
                      key={`${ev.kind}-${ev.id}`}
                      scope="col"
                      className={`ui-mx-th ui-mx-col ${TYPE_MARKER[ev.event_type] ?? ''}${ev.cancelled ? ' ui-mx-cancelled' : ''}${sepClass(i)} sticky top-0 z-20 bg-brand-surface-card px-1 py-2 border-b border-brand-border-subtle font-normal`}
                    >
                      <Link
                        to={terminDetailPath(ev)}
                        title={title}
                        aria-label={title}
                        className={`flex flex-col items-center gap-0.5 text-xs text-brand-text-muted hover:text-brand-text ${ev.cancelled ? 'opacity-50 line-through' : ''}`}
                      >
                        <Icon className={`w-4 h-4 ${getEventColors(ev.event_type).card.icon}`} />
                        {matchday && <span className="ui-mx-wd">{weekdayShort(ev.date)}</span>}
                        <span className="ui-mx-date whitespace-nowrap">{formatColumnDate(ev.date)}</span>
                      </Link>
                    </th>
                  )
                })}
              </tr>
            </thead>
            <tbody>
              {members.map((m, rowIdx) => {
                const prev = members[rowIdx - 1]
                const groupStart = m.extended && (!prev || !prev.extended)
                const part = participation(m, events, columns, today)
                const groupBorder = groupStart ? 'border-t-2 border-t-brand-border' : ''
                return (
                  <tr key={m.member_id} className={`group${m.is_self ? ' ui-mx-me' : ''}`}>
                    <th
                      scope="row"
                      className={`ui-mx-name sticky left-0 z-10 bg-brand-surface-card group-hover:bg-brand-table-select px-4 py-2.5 text-left font-medium text-brand-text border-b border-r border-brand-border-subtle max-w-36 sm:max-w-56 truncate ${groupBorder}`}
                      title={m.extended ? `${m.name} (erweiterter Kader)` : m.name}
                    >
                      {m.name}
                      {m.is_self && <span className="ml-1 text-xs font-normal text-brand-text-subtle">(ich)</span>}
                      {m.extended && <span className="ml-1 text-xs font-normal text-brand-text-subtle">erw.</span>}
                    </th>
                    <td className={`ui-mx-sum hidden sm:table-cell px-3 py-2.5 text-brand-text whitespace-nowrap border-b border-brand-border-subtle group-hover:bg-brand-table-select ${groupBorder}`}>
                      {formatParticipation(part.past)}
                    </td>
                    <td className={`ui-mx-sum hidden sm:table-cell px-3 py-2.5 text-brand-text whitespace-nowrap border-b border-r border-brand-border-subtle group-hover:bg-brand-table-select ${groupBorder}`}>
                      {formatParticipation(part.future)}
                    </td>
                    {columns.map(i => {
                      const ev = events[i]
                      const cell = m.cells[i]
                      const view = ev.cancelled
                        ? { icon: null, label: 'Termin abgesagt' }
                        : cellView(cell)
                      const lineup = ev.cancelled ? undefined : cell.lineup
                      const icon = <LineupBox lineup={lineup} filled={!ev.cancelled && isLineupFilled(cell)}>{view.icon}</LineupBox>
                      const label = cellTitle(view.label, lineup)
                      const tdClass = `ui-mx-cell${sepClass(i)} px-1 py-1 text-center border-b border-brand-border-subtle group-hover:bg-brand-table-select ${groupBorder}`
                      if (onCellClick && isCellRespondable(m, ev, cell, canOverrideCutoff)) {
                        return (
                          <td key={`${ev.kind}-${ev.id}`} className={`${tdClass} ui-mx-can bg-brand-accent/10`}>
                            <button
                              type="button"
                              onClick={() => onCellClick(rowIdx, i)}
                              title={`${label} – ändern`}
                              aria-label={`${m.name}, ${formatColumnDate(ev.date)}: ${label} – ändern`}
                              className="w-full flex items-center justify-center rounded-md hover:ring-2 hover:ring-brand-accent focus:outline-hidden focus:ring-2 focus:ring-brand-accent"
                            >
                              {icon}
                            </button>
                          </td>
                        )
                      }
                      return (
                        <td key={`${ev.kind}-${ev.id}`} title={label} aria-label={label} className={tdClass}>
                          {icon}
                        </td>
                      )
                    })}
                  </tr>
                )
              })}
            </tbody>
            {matchday && (
              <tfoot>
                <tr className="ui-mx-foot">
                  <th scope="row" className="ui-mx-name sticky left-0 z-10 px-4 py-2 text-left">dabei</th>
                  <td className="ui-mx-sum hidden sm:table-cell" colSpan={2} />
                  {columns.map(i => (
                    <td key={`${events[i].kind}-${events[i].id}`} className={`ui-mx-cell${sepClass(i)} px-1 py-2 text-center`}>
                      {events[i].cancelled ? '–' : dabei(i)}
                    </td>
                  ))}
                </tr>
              </tfoot>
            )}
          </table>
        </div>
        {columns.length === 0 && (
          <p className="px-4 py-6 text-sm text-brand-text-muted text-center">Keine Termine im gewählten Zeitraum.</p>
        )}
      </div>

      <ul className="ui-mx-legend flex flex-wrap gap-x-4 gap-y-1 text-xs text-brand-text-muted" aria-label="Legende">
        <li className="flex items-center gap-1"><RsvpMark state="yes" classic={<ThumbsUp className="ui-mx-yes w-4 h-4 text-brand-green" />} /> zugesagt</li>
        <li className="flex items-center gap-1"><RsvpMark state="no" classic={<ThumbsDown className="ui-mx-no w-4 h-4 text-brand-danger" />} /> abgesagt</li>
        <li className="flex items-center gap-1"><RsvpMark state="maybe" classic={<HelpCircle className="ui-mx-maybe w-4 h-4 text-brand-warning" />} /> vielleicht</li>
        <li className="flex items-center gap-1"><RsvpMark state="none" classic={<Circle className="ui-mx-ring w-4 h-4 text-brand-text-subtle" />} /> keine Rückmeldung</li>
        <li className="flex items-center gap-1"><RsvpMark state="yes" className="opacity-40" classic={<ThumbsUp className="w-4 h-4 text-brand-green opacity-40" />} /> Voreinstellung</li>
        <li className="flex items-center gap-1"><Minus className="ui-mx-none w-4 h-4 text-brand-text-subtle" /> für die Serie abgemeldet</li>
        {onCellClick && members.some(m => m.can_respond) && (
          <li className="flex items-center gap-1"><span className="inline-block w-4 h-4 rounded-sm bg-brand-accent/30" /> antippen zum Zu-/Absagen</li>
        )}
        {(['in', 'out', 'open'] as const).map(state => (
          <li key={state} className="flex items-center gap-1">
            <span className={`ui-mx-sw ui-mx-lu-${state} relative inline-block w-5 h-4 ${LINEUP_SHAPE} ${LINEUP_MATRIX_SURFACE[state]}`}>
              {state === 'out' && <LineupDiagonal />}
            </span> {LINEUP_LABEL[state]}{state === 'in' && ' + zugesagt'}
          </li>
        ))}
        <li className="flex items-center gap-1">
          <span className={`ui-mx-sw ui-mx-lu-frame inline-block w-5 h-4 ${LINEUP_SHAPE} ${LINEUP_MATRIX_IN_FRAME}`} /> {LINEUP_LABEL.in}, nicht zugesagt
        </li>
        {withPresence && (
          <>
            <li className="flex items-center gap-1"><UserCheck className="ui-mx-pa w-4 h-4 text-brand-green" /> anwesend</li>
            <li className="flex items-center gap-1"><UserX className="ui-mx-pn w-4 h-4 text-brand-danger" /> gefehlt</li>
          </>
        )}
      </ul>
    </div>
  )
}
