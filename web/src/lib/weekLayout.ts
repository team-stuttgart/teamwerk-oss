/**
 * Anordnung der Termine eines Tages im Zeitraster (kalender-wochensicht).
 *
 * Ein Termin belegt sichtbar die Spanne vom Treffen (falls vorhanden) bis zu
 * seinem Ende, mindestens aber `minDurMin` ab Beginn — die Mindesthöhe der
 * Kachel. Überlappende Spannen bilden eine Gruppe und teilen sich deren Spuren
 * (`lane` von `lanes`), wie Outlook es tut; bei gleichem Beginn steht der
 * längere Termin links.
 */

export interface DaySpan {
  key: string
  startMin: number
  endMin: number
  meetMin?: number | null
}

export interface PlacedSpan extends DaySpan {
  top: number
  bottom: number
  lane: number
  lanes: number
}

/** "18:30" → 1110. Ungültiges → null. */
export function toMinutes(hhmm: string | null | undefined): number | null {
  const m = /^(\d{1,2}):(\d{2})/.exec(hhmm ?? '')
  if (!m) return null
  return Number(m[1]) * 60 + Number(m[2])
}

export function layoutDay(spans: DaySpan[], minDurMin: number): PlacedSpan[] {
  const items = spans
    .map(s => ({
      ...s,
      top: Math.min(s.meetMin ?? s.startMin, s.startMin),
      bottom: Math.max(s.endMin, s.startMin + minDurMin),
      lane: 0,
      lanes: 1,
    }))
    .sort((a, b) => a.top - b.top || b.bottom - a.bottom || a.key.localeCompare(b.key))

  let group: typeof items = []
  let groupEnd = -Infinity
  const laneEnds: number[] = []
  const closeGroup = () => {
    const lanes = Math.max(1, ...group.map(g => g.lane + 1))
    for (const g of group) g.lanes = lanes
    group = []
    laneEnds.length = 0
  }
  for (const it of items) {
    if (it.top >= groupEnd && group.length) closeGroup()
    let lane = laneEnds.findIndex(end => end <= it.top)
    if (lane === -1) lane = laneEnds.length
    laneEnds[lane] = it.bottom
    it.lane = lane
    group.push(it)
    groupEnd = Math.max(groupEnd === -Infinity ? it.bottom : groupEnd, it.bottom)
  }
  if (group.length) closeGroup()
  return items
}

/**
 * Sichtbarer Stundenbereich: mindestens `defStart`–`defEnd` Uhr (der übliche
 * Trainings- und Spielabend), erweitert auf den frühesten Beginn bzw. das
 * späteste Ende der Woche.
 */
export function hourRange(spans: DaySpan[], defStart = 16, defEnd = 21): [number, number] {
  let start = defStart
  let end = defEnd
  for (const s of spans) {
    start = Math.min(start, Math.floor(Math.min(s.meetMin ?? s.startMin, s.startMin) / 60))
    end = Math.max(end, Math.ceil(s.endMin / 60))
  }
  return [Math.max(0, start), Math.min(24, end)]
}
