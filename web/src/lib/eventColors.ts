type EventType = 'training' | 'heim' | 'auswärts' | 'generisch'

const EVENT_COLORS: Record<EventType, {
  card: { border: string; bg: string; icon: string }
  filter: string
  pill: string
  pillIcon: string
}> = {
  training: {
    card: { border: 'border-brand-green fahne-brand-green', bg: 'bg-brand-green/10', icon: 'text-brand-green' },
    filter: 'bg-brand-green text-white border-brand-green',
    pill: 'bg-brand-green/10 hover:bg-brand-green/20 border-brand-green/30',
    pillIcon: 'text-brand-green',
  },
  heim: {
    card: { border: 'border-brand-accent fahne-brand-accent', bg: 'bg-brand-accent/15', icon: 'text-brand-accent' },
    filter: 'bg-brand-accent text-brand-ink border-brand-accent',
    pill: 'bg-brand-accent/15 hover:bg-brand-accent/25 border-brand-accent/40',
    pillIcon: 'text-brand-accent',
  },
  'auswärts': {
    card: { border: 'border-brand-text-muted fahne-brand-text-muted', bg: 'bg-brand-gray/40', icon: 'text-brand-text-muted' },
    filter: 'bg-brand-gray text-brand-ink border-brand-gray',
    pill: 'bg-brand-gray/60 hover:bg-brand-gray border-brand-border',
    pillIcon: 'text-brand-text-muted',
  },
  generisch: {
    card: { border: 'border-brand-blue fahne-brand-blue', bg: 'bg-brand-blue-light', icon: 'text-brand-blue' },
    filter: 'bg-brand-blue text-white border-brand-blue',
    pill: 'bg-brand-blue-light hover:bg-brand-blue-light-hover border-brand-blue/50',
    pillIcon: 'text-brand-blue',
  },
}

/** Wert für das Attribut data-type einer Termin-, Dienst- oder Mitfahrt-Karte (Typstreifen in matchday). */
export function eventTypeAttr(type: string | null | undefined): 'heim' | 'auswaerts' | 'training' | 'generisch' {
  if (type === 'heim' || type === 'training') return type
  return type === 'auswärts' ? 'auswaerts' : 'generisch'
}

export function getEventColors(type: string) {
  return EVENT_COLORS[type as EventType] ?? EVENT_COLORS.generisch
}

export { EVENT_COLORS }
export type { EventType }
