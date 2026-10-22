import { useEffect, useState } from 'react'
import { Home, Plane, Calendar, Dumbbell, Flag, ClipboardList, ClipboardCheck, StickyNote, Check, X, Plus } from 'lucide-react'
import { getEventColors } from '../lib/eventColors'
import { FOCUS_FLASH_CLASS } from '../lib/focusFlash'
import { hourRange, layoutDay, toMinutes, type DaySpan } from '../lib/weekLayout'

/**
 * Woche als Zeitraster (kalender-wochensicht): Zeitachse links, je Tag eine
 * Spalte, Termine nach Uhrzeit positioniert und so hoch wie ihre Dauer — mit
 * einer Mindesthöhe, die nie unterschritten wird; ist ein Termin kürzer, zeigt
 * ein Dauerbalken am linken Rand sein echtes Ende. Gleichzeitige Termine stehen
 * am Desktop nebeneinander, auf dem Handy (`cascade`) versetzt übereinander.
 * Auf dem Handy klappt der erste Tipp den Tag breit auf und holt den Termin
 * nach vorne; erst ein Tipp auf den vorderen (oder unverdeckten) Termin des
 * aufgeklappten Tages öffnet ihn.
 * Mehrtägiges und Abwesenheiten stehen im Ganztagsband oben.
 */

export type WeekEventKind = 'heim' | 'auswärts' | 'generisch' | 'training'

export interface WeekEvent {
  key: string
  domId: string
  kind: WeekEventKind
  /** Mannschaft(en) bzw. Übungsgruppe, kurz. */
  label: string
  opponent?: string
  start: string
  end?: string | null
  meetTime?: string | null
  meetPrevDay?: boolean
  /** Offene Dienstplätze (> 0 = rot). */
  openSlots?: number
  /** Es gibt Dienste und alle sind besetzt. */
  slotsFilled?: boolean
  note?: string
  confirmed?: number
  declined?: number
  /** Eigene Rückmeldung durch Abwesenheit gesetzt (Training). */
  rsvpLocked?: boolean
  cancelled?: boolean
  title: string
  onClick: () => void
}

export interface WeekAllDayItem {
  key: string
  label: string
  title: string
  className: string
  onClick: () => void
}

export interface WeekDay {
  date: string
  isToday: boolean
  events: WeekEvent[]
  allDay: WeekAllDayItem[]
}

interface Props {
  days: WeekDay[]
  cascade: boolean
  hourPx: number
  minHeightPx: number
  /** Dauer eines Termins ohne eingetragenes Ende (Spiele). */
  defaultDurMin?: number
  highlightKey?: string | null
  onAddDay?: (date: string) => void
}

const WEEKDAYS = ['Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa', 'So']
/** Breitenanteil des aufgeklappten Tages gegenüber den übrigen (Handy). */
const EXPANDED_GROW = 4
/** Farbe des Dauerbalkens je Typ. */
const DURATION_BAR = { heim: 'bg-brand-accent', 'auswärts': 'bg-brand-text-muted', generisch: 'bg-brand-blue', training: 'bg-brand-green' } as const
const TYPE_ICON = { heim: Home, 'auswärts': Plane, generisch: Calendar, training: Dumbbell } as const
/** Marker je Typ für die Variante matchday (Regeln in matchday.css, Abschnitt Kalender). */
const TILE_MARKER = { heim: 'ui-kal-heim', 'auswärts': 'ui-kal-aus', generisch: 'ui-kal-ev', training: 'ui-kal-tr' } as const

function endMinOf(e: WeekEvent, startMin: number, defaultDurMin: number): number {
  const end = toMinutes(e.end)
  return end != null && end > startMin ? end : startMin + defaultDurMin
}

/** Typfarbe aufgeteilt in Rahmen (an der Kachel) und Tönung (Ebene über weißem Grund). */
function splitPill(kind: WeekEventKind): { border: string; tint: string } {
  const parts = getEventColors(kind).pill.split(' ')
  return {
    border: parts.filter(p => p.startsWith('border-')).join(' '),
    tint: parts.filter(p => !p.startsWith('border-')).join(' '),
  }
}

function nowMinutes(): number {
  const d = new Date()
  return d.getHours() * 60 + d.getMinutes()
}

export default function KalenderWochenRaster({
  days, cascade, hourPx, minHeightPx, defaultDurMin = 120, highlightKey, onAddDay,
}: Props) {
  const pxPerMin = hourPx / 60
  const minDurMin = minHeightPx / pxPerMin

  const spansByDay = days.map(d => d.events.map(e => {
    const startMin = toMinutes(e.start) ?? 0
    return {
      key: e.key,
      startMin,
      endMin: endMinOf(e, startMin, defaultDurMin),
      // Treffen am Vortag liegt außerhalb der Tagesspalte: es steht in der Kachel.
      meetMin: e.meetPrevDay ? null : toMinutes(e.meetTime),
    } satisfies DaySpan
  }))
  const [startH, endH] = hourRange(spansByDay.flat())
  const rangeStart = startH * 60
  const height = (endH - startH) * hourPx
  const y = (min: number) => (Math.min(Math.max(min, rangeStart), endH * 60) - rangeStart) * pxPerMin

  const showNow = days.some(d => d.isToday)
  const [now, setNow] = useState(nowMinutes)
  useEffect(() => {
    if (!showNow) return
    const id = window.setInterval(() => setNow(nowMinutes()), 60_000)
    return () => window.clearInterval(id)
  }, [showNow])

  const hasAllDay = days.some(d => d.allDay.length > 0)
  const axisW = cascade ? 'w-7' : 'w-10'

  // Handy: aufgeklappter Tag (breiter) und vorderer Termin bei Überlappung.
  // Ein Wochenwechsel setzt beides über `key` am Aufrufer zurück.
  const [expanded, setExpanded] = useState<string | null>(null)
  const [front, setFront] = useState<string | null>(null)
  const isExpanded = (date: string) => cascade && expanded === date
  const colStyle = (date: string): React.CSSProperties => ({
    flexGrow: cascade && expanded ? (expanded === date ? EXPANDED_GROW : 1) : 1,
  })
  const toggleDay = (date: string) => setExpanded(x => (x === date ? null : date))

  return (
    <div>
      {/* Kopf: Wochentag + Datum, heute hervorgehoben */}
      <div className="flex bg-brand-surface-card border-b border-brand-border-subtle ui-kal-head">
        <div className={`${axisW} shrink-0`} />
        {days.map((d, i) => (
          <div key={d.date} style={colStyle(d.date)} className={`flex-1 min-w-0 flex items-center justify-center gap-1 py-2 text-xs font-semibold uppercase tracking-wide text-brand-text-muted transition-[flex-grow] duration-200 ui-kal-day${d.isToday ? ' ui-kal-today' : ''}`}>
            <button
              type="button"
              disabled={!cascade}
              onPointerDown={e => e.stopPropagation()}
              onClick={() => toggleDay(d.date)}
              aria-expanded={cascade ? isExpanded(d.date) : undefined}
              aria-label={cascade ? `${WEEKDAYS[i]} ${Number(d.date.slice(8, 10))} ${isExpanded(d.date) ? 'zuklappen' : 'aufklappen'}` : undefined}
              // Handy: Wochentag über dem Datum, sonst laufen die Köpfe schmaler Spalten ineinander.
              className={`inline-flex items-center uppercase disabled:cursor-default ${cascade ? 'flex-col gap-0.5 leading-none' : 'gap-1'}`}
            >
              <span className={`ui-kal-wd${d.isToday ? ' text-brand-ink' : ''}`}>{WEEKDAYS[i]}</span>
              <span className={`ui-kal-date${d.isToday
                ? ' inline-flex w-5 h-5 items-center justify-center rounded-full bg-brand-accent text-brand-ink'
                : ''}`}>{Number(d.date.slice(8, 10))}</span>
            </button>
            {onAddDay && (
              <button
                onPointerDown={e => e.stopPropagation()}
                onClick={() => onAddDay(d.date)}
                aria-label={`Termin am ${d.date} anlegen`}
                title="Termin anlegen"
                className="hidden sm:inline-flex p-0.5 rounded-sm text-brand-text-subtle hover:text-brand-text hover:bg-brand-border-subtle ui-kal-add"
              >
                <Plus className="w-3 h-3" />
              </button>
            )}
          </div>
        ))}
      </div>

      {/* Ganztagsband: mehrtägige Termine und Abwesenheiten */}
      {hasAllDay && (
        <div className="flex border-b border-brand-border-subtle ui-kal-allday">
          <div className={`${axisW} shrink-0 text-[9px] text-brand-text-subtle text-right pr-1 pt-1 ui-kal-axis-label`}>ganzt.</div>
          {days.map(d => (
            <div key={d.date} style={colStyle(d.date)} className="flex-1 min-w-0 p-0.5 space-y-0.5 border-l border-brand-border-subtle transition-[flex-grow] duration-200">
              {d.allDay.map(a => (
                <button
                  key={a.key}
                  onPointerDown={e => e.stopPropagation()}
                  onClick={a.onClick}
                  title={a.title}
                  className={`block w-full h-5 rounded-full border text-[10px] font-semibold px-1.5 truncate text-left leading-[18px] ui-kal-adi ${a.className}`}
                >
                  {a.label}
                </button>
              ))}
            </div>
          ))}
        </div>
      )}

      {/* Zeitraster */}
      <div className="flex">
        <div className={`${axisW} shrink-0 relative ui-kal-axis`} style={{ height }}>
          {Array.from({ length: endH - startH - 1 }, (_, i) => (
            <div key={i} className="absolute right-1 -translate-y-1/2 text-[10px] text-brand-text-subtle" style={{ top: (i + 1) * hourPx }}>
              {startH + i + 1}:00
            </div>
          ))}
        </div>
        {days.map((d, di) => {
          const placed = new Map(layoutDay(spansByDay[di], minDurMin).map(p => [p.key, p]))
          // Vorne liegt der vorgeholte Termin, sonst der sichtbar oberste (höchste
          // Spur, Abgesagtes zählt nicht).
          const z = (ev: WeekEvent) => (front === ev.key ? 40 : ev.cancelled ? 5 : 10 + (placed.get(ev.key)?.lane ?? 0))
          // Vorne = kein überlappender Termin liegt darüber.
          const isOnTop = (ev: WeekEvent) => {
            const a = placed.get(ev.key)
            return !a || d.events.every(o => {
              const b = placed.get(o.key)
              return o === ev || !b || b.bottom <= a.top || a.bottom <= b.top || z(o) < z(ev)
            })
          }
          return (
            <div
              key={d.date}
              data-testid={`kalender-tag-${d.date}`}
              className={`@container relative flex-1 min-w-0 border-l border-brand-border-subtle transition-[flex-grow] duration-200 ui-kal-col ${d.isToday ? 'bg-brand-accent/5 ui-kal-col-today' : ''}`}
              style={{ height, ...colStyle(d.date) }}
            >
              {Array.from({ length: endH - startH }, (_, i) => (
                <div key={`h${i}`}>
                  {i > 0 && <div className="absolute inset-x-0 border-t border-brand-border-subtle" style={{ top: i * hourPx }} />}
                  <div className="absolute inset-x-0 border-t border-dotted border-brand-border-subtle/70" style={{ top: i * hourPx + hourPx / 2 }} />
                </div>
              ))}
              {d.events.map(e => {
                const p = placed.get(e.key)
                if (!p) return null
                const lanes = p.lanes
                // Versatz je Spur: zugeklappt 8 px, aufgeklappt 28 px — dort muss
                // vom verdeckten Termin genug zum Antippen herausschauen.
                const step = isExpanded(d.date) ? 28 : 8
                const pos = cascade
                  ? { left: `${2 + p.lane * step}px`, width: `calc(100% - ${4 + (lanes - 1) * step}px)` }
                  : { left: `calc(${p.lane} * 100% / ${lanes} + 2px)`, width: `calc(100% / ${lanes} - 4px)` }
                const startTop = y(p.startMin)
                const blockH = Math.max(y(p.bottom) - startTop, Math.min(minHeightPx, height - startTop))
                const meetTop = p.meetMin != null && p.meetMin < p.startMin ? y(p.meetMin) : null
                // Echte Dauer in Pixeln; kleiner als die Kachel → Dauerbalken.
                const realH = y(p.endMin) - startTop
                // Handy: Tipp klappt den Tag auf und holt den Termin nach vorne;
                // ist er schon vorne (oder unverdeckt) im aufgeklappten Tag, öffnet er.
                const inFront = lanes === 1 || isOnTop(e)
                const activate = cascade && (!isExpanded(d.date) || !inFront)
                  ? () => { setExpanded(d.date); setFront(e.key) }
                  : e.onClick
                return (
                  <TerminBlock
                    key={e.key}
                    e={e}
                    // Vorgeholt liegt oben; Abgesagtes sonst hinten, damit es nichts verdeckt.
                    style={{ ...pos, zIndex: z(e) }}
                    top={startTop}
                    height={blockH}
                    meetTop={meetTop}
                    raised={p.lane > 0}
                    highlighted={highlightKey === e.key}
                    durationH={realH < blockH - 1 ? Math.max(realH, 2) : null}
                    onActivate={activate}
                  />
                )
              })}
              {d.isToday && now >= rangeStart && now <= endH * 60 && (
                <div aria-hidden="true" className="absolute inset-x-0 z-30 border-t-2 border-brand-danger pointer-events-none" style={{ top: y(now) }}>
                  <div className="absolute -left-1 -top-[5px] w-2 h-2 rounded-full bg-brand-danger" />
                </div>
              )}
            </div>
          )
        })}
      </div>
    </div>
  )
}

function TerminBlock({ e, style, top, height, meetTop, raised, highlighted, durationH, onActivate }: {
  e: WeekEvent
  style: React.CSSProperties
  top: number
  height: number
  meetTop: number | null
  raised: boolean
  highlighted: boolean
  /** Echte Höhe, wenn die Kachel wegen der Mindesthöhe größer ist; sonst null. */
  durationH: number | null
  onActivate: () => void
}) {
  const Icon = TYPE_ICON[e.kind]
  const { border, tint } = splitPill(e.kind)
  const time = e.end ? `${e.start}–${e.end}` : e.start
  const note = (e.note ?? '').trim()
  return (
    <>
      {/* Vorlauf vom Treffen bis zum Anwurf: hell, gestrichelt, über dem Block */}
      {meetTop != null && (
        <div
          className="absolute rounded-t-md border border-dashed border-b-0 border-brand-text-subtle/60 bg-brand-white/80 text-brand-text-muted overflow-hidden ui-kal-meet"
          style={{ ...style, top: meetTop, height: top - meetTop }}
          title={`Treff ${e.meetTime}`}
        >
          <div className="flex items-center gap-0.5 px-1 pt-0.5 text-[10px] tracking-tight @tile-sm:text-xs @tile-sm:tracking-normal">
            {/* In schmalen Spalten (Handy) nur die Uhrzeit: Flagge + Zeit passen dort nicht nebeneinander. */}
            <Flag className="hidden @tile-sm:block w-3 h-3 shrink-0" />
            <span className="truncate">{e.meetTime}</span>
          </div>
        </div>
      )}
      <button
        id={e.domId}
        onPointerDown={ev => ev.stopPropagation()}
        onClick={onActivate}
        title={e.title}
        className={`absolute text-left p-1 pl-1.5 @tile-sm:pl-2 rounded-b-md ${meetTop == null ? 'rounded-t-md' : ''} text-xs overflow-hidden border bg-brand-white ui-kal-tile ${TILE_MARKER[e.kind]}${e.cancelled ? ' ui-kal-cancelled' : ''} ${
          e.cancelled ? 'border-brand-border-subtle text-brand-text-subtle' : border
        } ${raised ? 'shadow-sm' : ''} ${highlighted ? FOCUS_FLASH_CLASS : ''}`}
        style={{ ...style, top, height }}
      >
        <div className={`absolute inset-0 ui-kal-tint ${e.cancelled ? 'bg-brand-surface-card' : tint}`} />
        {/* Dauerbalken: echte Dauer eines Termins, der kürzer als die Mindesthöhe ist. */}
        {durationH != null && (
          <>
            <div data-testid="dauerbalken" className={`absolute left-0 top-0 w-[3px] ui-kal-dur ${DURATION_BAR[e.kind]}`} style={{ height: durationH }} />
            <div className="absolute left-0 w-1.5 border-t-2 border-brand-text-muted" style={{ top: durationH }} />
          </>
        )}
        <div className={`relative ${e.cancelled ? 'opacity-60 line-through' : ''}`}>
          <div className="flex items-center gap-1">
            <Icon className={`w-3 h-3 shrink-0 ui-kal-icon ${e.kind === 'training' ? getEventColors('training').pillIcon : 'text-brand-text-muted'}`} />
            <span className="hidden @tile-sm:inline font-semibold truncate text-brand-text ui-kal-label">{e.label}</span>
          </div>
          <div className="@tile-sm:hidden font-semibold truncate text-brand-text text-[10px] leading-tight ui-kal-label">{e.label}</div>
          <div className="text-brand-text-subtle leading-tight text-[10px] @tile-sm:text-xs truncate ui-kal-time">
            {/* Schmal: Beginn und Ende untereinander, sonst passt das Ende nicht. */}
            <span className="@tile-sm:hidden">
              {e.start}
              {e.end && <span className="block text-[9px] tracking-tight">{e.end}</span>}
            </span>
            <span className="hidden @tile-sm:inline">{time}</span>
          </div>
          {e.opponent && (
            <div className="hidden @tile-md:block truncate text-brand-text-muted leading-tight ui-kal-sub">{e.opponent}</div>
          )}
          {e.meetPrevDay && e.meetTime && (
            <div className="flex items-center gap-0.5 text-brand-text-muted leading-tight text-[10px] @tile-sm:text-xs ui-kal-sub">
              <Flag className="w-2.5 h-2.5 @tile-sm:w-3 @tile-sm:h-3 shrink-0" />
              <span className="truncate">{e.meetTime} (Vortag)</span>
            </div>
          )}
          {((e.openSlots ?? 0) > 0 || e.slotsFilled || note !== '') && (
            <div className="flex flex-wrap items-center gap-x-1.5 gap-y-0.5 leading-tight mt-0.5">
              {(e.openSlots ?? 0) > 0 ? (
                <span className="inline-flex items-center gap-0.5 text-brand-danger font-semibold ui-kal-open" aria-label={`${e.openSlots} Dienste offen`}>
                  <ClipboardList className="w-3 h-3 shrink-0" />{e.openSlots}
                </span>
              ) : e.slotsFilled ? (
                <span className="inline-flex items-center text-brand-text-subtle ui-kal-sub" aria-label="Dienste besetzt">
                  <ClipboardCheck className="w-3 h-3 shrink-0" />
                </span>
              ) : null}
              {note !== '' && (
                <span className="inline-flex items-center text-brand-text-muted ui-kal-sub" aria-label="Hinweis vorhanden">
                  <StickyNote className="w-3 h-3 shrink-0" />
                </span>
              )}
            </div>
          )}
          {!e.cancelled && (
            <div className="hidden @tile-sm:flex items-center gap-1 leading-tight mt-0.5 ui-kal-counts">
              {e.rsvpLocked ? (
                <span className="inline-flex items-center gap-0.5 text-brand-danger ui-kal-mine" title="Durch Abwesenheit gesetzt">
                  <X className="w-2.5 h-2.5" />
                </span>
              ) : (
                <>
                  <span className="inline-flex items-center gap-0.5 text-brand-green ui-kal-yes"><Check className="w-2.5 h-2.5" />{e.confirmed ?? 0}</span>
                  <span className="inline-flex items-center gap-0.5 text-brand-danger ui-kal-no"><X className="w-2.5 h-2.5" />{e.declined ?? 0}</span>
                </>
              )}
            </div>
          )}
        </div>
      </button>
    </>
  )
}
