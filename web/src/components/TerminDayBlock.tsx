export type TerminDayKind = 'heim' | 'auswaerts' | 'training' | 'generisch'

const WEEKDAYS_SHORT = ['SO', 'MO', 'DI', 'MI', 'DO', 'FR', 'SA']

/** Typ eines Spiels (`event_type`) als Kürzel für den Datumsblock. */
export function dayKindOf(eventType: string | null | undefined): TerminDayKind {
  return eventType === 'heim' ? 'heim' : eventType === 'auswärts' ? 'auswaerts' : 'generisch'
}

/** Datumsblock (nur Variante matchday), gefärbt nach Typ: Heim schwarz auf gelb, Auswärts gelb auf schwarz, Training weiß auf grün. */
export default function TerminDayBlock({ iso, kind, muted }: { iso: string; kind: TerminDayKind; muted?: boolean }) {
  const d = new Date(iso.slice(0, 10) + 'T12:00:00')
  return (
    <div className={`ui-termin-day ui-termin-day-${kind}${muted ? ' ui-termin-day-muted' : ''}`} aria-hidden="true">
      <small>{WEEKDAYS_SHORT[d.getDay()]}</small>
      <span>{d.getDate()}</span>
    </div>
  )
}
