import { useState } from 'react'
import { SUBSECTION_TITLE } from '../../lib/typography'
import { BTN_SECONDARY } from '../../lib/buttonStyles'
import { Stamp } from '../ui'
import TrendChart from './TrendChart'
import {
  alignedAverage, changeSinceFirst, competencyLines, deviationOf, formatDelta,
  type CompetencySeries, type RaterStat, type SeriesPoint,
} from '../../lib/playerDevelopment'

/** Ohne „n weitere“ sichtbare Kompetenzen. */
const INITIAL = 3

/**
 * Kompetenzen im Verlauf: je Kompetenz ein kleines Diagramm (eine Linie je
 * Bewertendem, Durchschnitt hervorgehoben), die Veränderung seit der ersten
 * Runde und ein Hinweis, wenn die Werte der jüngsten Runde mindestens zwei
 * Punkte auseinanderliegen. Klick öffnet das Detail (`onOpen`).
 */
export default function CompetencyTrends({ rounds, series, raters, hidden, showAverage, onOpen }: {
  rounds: SeriesPoint[]
  series: CompetencySeries[]
  raters: RaterStat[]
  hidden: Set<number>
  showAverage: boolean
  onOpen: (competencyId: number) => void
}) {
  const [all, setAll] = useState(false)
  if (series.length === 0) {
    return <p className="text-sm text-brand-text-muted">Noch keine Bewertung vorhanden.</p>
  }
  const visible = all ? series : series.slice(0, INITIAL)
  const more = series.length - visible.length
  return (
    <>
      <ul className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
        {visible.map(c => {
          const change = changeSinceFirst(c.points)
          const deviation = deviationOf(c.points)
          return (
            <li key={c.competency_id} data-testid="competency-trend" className="rounded-lg border border-brand-border-subtle p-3">
              <div className="flex items-start justify-between gap-2">
                <h3 className={SUBSECTION_TITLE}>
                  <button type="button" className="text-left hover:underline" onClick={() => onOpen(c.competency_id)}>
                    {c.label}
                  </button>
                </h3>
                {change != null && (
                  <span className="text-sm tabular-nums text-brand-text-muted whitespace-nowrap" title="Veränderung des Durchschnitts seit der ersten Runde">
                    {formatDelta(change)}
                  </span>
                )}
              </div>
              {(c.archived || deviation != null) && (
                <div className="flex flex-wrap gap-1 mt-1">
                  {c.archived && <Stamp tone="neutral">archiviert</Stamp>}
                  {deviation != null && <Stamp tone="warn">Abweichung {deviation} Pkt.</Stamp>}
                </div>
              )}
              <div className="cursor-pointer" onClick={() => onOpen(c.competency_id)}>
                <TrendChart
                  size="small"
                  label={`Verlauf ${c.label}`}
                  rounds={rounds}
                  average={alignedAverage(rounds, c.points)}
                  lines={competencyLines(rounds, c, raters, hidden)}
                  showAverage={showAverage}
                />
              </div>
            </li>
          )
        })}
      </ul>
      {(more > 0 || all) && series.length > INITIAL && (
        <button type="button" className={`${BTN_SECONDARY} mt-3`} onClick={() => setAll(v => !v)}>
          {all ? 'Weniger anzeigen' : `${more} weitere`}
        </button>
      )}
    </>
  )
}
