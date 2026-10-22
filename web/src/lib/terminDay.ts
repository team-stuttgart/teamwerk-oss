export type TerminDayKind = 'heim' | 'auswaerts' | 'training' | 'generisch'

/** Typ eines Spiels (`event_type`) als Kürzel für den Datumsblock (TerminDayBlock). */
export function dayKindOf(eventType: string | null | undefined): TerminDayKind {
  return eventType === 'heim' ? 'heim' : eventType === 'auswärts' ? 'auswaerts' : 'generisch'
}
