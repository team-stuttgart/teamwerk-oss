import { Chip, ChipGroup } from '../ui'
import { raterStyles, type RaterStat, type RaterStyle } from '../../lib/playerDevelopment'

/** Kurzes Linienmuster als Farbmarke eines Chips. */
export function LineSwatch({ style, thick = false }: { style: RaterStyle; thick?: boolean }) {
  return (
    <svg width="18" height="8" viewBox="0 0 18 8" aria-hidden="true" className="shrink-0">
      <line x1="1" x2="17" y1="4" y2="4" stroke={style.color} strokeWidth={thick ? 3 : 2} strokeDasharray={style.dash} />
    </svg>
  )
}

/**
 * Legende der Kurven, zugleich Filter: ein Chip je Bewertendem und einer für
 * den Durchschnitt. Ausgeblendete Bewertende verschwinden aus allen
 * Diagrammen der Seite; der Durchschnitt rechnet weiter mit allen.
 */
export default function RaterLegend({ raters, hidden, onToggle, showAverage, onToggleAverage }: {
  raters: RaterStat[]
  hidden: Set<number>
  onToggle: (userId: number) => void
  showAverage: boolean
  onToggleAverage: () => void
}) {
  const styles = raterStyles(raters)
  return (
    <ChipGroup label="Bewertende ein- und ausblenden">
      <Chip selected={showAverage} onToggle={onToggleAverage}
        icon={<LineSwatch style={{ color: 'var(--color-brand-ink)' }} thick />}>
        Ø alle Trainer
      </Chip>
      {raters.map(r => (
        <Chip key={r.user_id} selected={!hidden.has(r.user_id)} onToggle={() => onToggle(r.user_id)}
          icon={<LineSwatch style={styles.get(r.user_id)!} />}>
          {r.name}
        </Chip>
      ))}
    </ChipGroup>
  )
}
