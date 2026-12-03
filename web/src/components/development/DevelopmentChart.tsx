import { formatAverage, formatDay, type SeriesPoint } from '../../lib/playerDevelopment'

const W = 600
const H = 220
const LEFT = 40
const RIGHT = 560
const TOP = 20
const BOTTOM = 180

/** y-Position eines Werts auf der Skala 1–10. */
function y(v: number) {
  return BOTTOM - ((v - 1) / 9) * (BOTTOM - TOP)
}

/**
 * Verlauf des Gesamtdurchschnitts über die Runden (schlichtes SVG, Farben nur
 * über Marken-Tokens). Offene Runden sind vorläufig: hohler Punkt.
 */
export default function DevelopmentChart({ series }: { series: SeriesPoint[] }) {
  if (series.length === 0) {
    return <p className="text-sm text-brand-text-muted">Noch keine Bewertung vorhanden.</p>
  }
  const x = (i: number) => (series.length === 1 ? (LEFT + RIGHT) / 2 : LEFT + (i * (RIGHT - LEFT)) / (series.length - 1))
  const points = series.map((p, i) => ({ x: x(i), y: y(p.average), p }))
  return (
    <svg viewBox={`0 0 ${W} ${H}`} className="w-full h-auto" role="img" aria-label="Entwicklungsverlauf des Durchschnitts">
      {[1, 4, 7, 10].map(n => (
        <g key={n}>
          <line x1={LEFT} x2={RIGHT} y1={y(n)} y2={y(n)} stroke="var(--color-brand-border-subtle)" />
          <text x={LEFT - 12} y={y(n) + 4} fontSize="12" textAnchor="end" fill="var(--color-brand-text-muted)">{n}</text>
        </g>
      ))}
      {points.length > 1 && (
        <polyline
          fill="none"
          stroke="var(--color-brand-ink)"
          strokeWidth="3"
          points={points.map(pt => `${pt.x},${pt.y}`).join(' ')}
        />
      )}
      {points.map(pt => (
        <g key={pt.p.round_id} data-testid="chart-point" data-status={pt.p.status}>
          <circle
            cx={pt.x} cy={pt.y} r="6"
            fill={pt.p.status === 'closed' ? 'var(--color-brand-accent)' : 'var(--color-brand-surface-card)'}
            stroke="var(--color-brand-ink)" strokeWidth="2"
          >
            <title>{`${pt.p.title} (${formatDay(pt.p.held_on)}${pt.p.status === 'open' ? ', vorläufig' : ''}): ${formatAverage(pt.p.average)}`}</title>
          </circle>
          <text x={pt.x} y={pt.y - 12} fontSize="12" textAnchor="middle" fill="var(--color-brand-text)">{formatAverage(pt.p.average)}</text>
        </g>
      ))}
      <text x={LEFT} y={H - 10} fontSize="12" fill="var(--color-brand-text-muted)">{formatDay(series[0].held_on)}</text>
      {series.length > 1 && (
        <text x={RIGHT} y={H - 10} fontSize="12" textAnchor="end" fill="var(--color-brand-text-muted)">{formatDay(series[series.length - 1].held_on)}</text>
      )}
    </svg>
  )
}
