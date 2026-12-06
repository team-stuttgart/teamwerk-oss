import { formatAverage, formatDay, type AlignedLine, type SeriesPoint } from '../../lib/playerDevelopment'

const SIZES = {
  large: { W: 600, H: 220, LEFT: 40, RIGHT: 570, TOP: 22, BOTTOM: 180, avgR: 6, lineR: 3 },
  small: { W: 320, H: 150, LEFT: 26, RIGHT: 310, TOP: 12, BOTTOM: 122, avgR: 4.5, lineR: 2.5 },
}

/** Zerlegt eine Reihe an Lücken in zusammenhängende Abschnitte. */
function segments(pts: ({ x: number; y: number } | null)[]): { x: number; y: number }[][] {
  const out: { x: number; y: number }[][] = []
  let cur: { x: number; y: number }[] = []
  for (const p of pts) {
    if (p) cur.push(p)
    else if (cur.length) { out.push(cur); cur = [] }
  }
  if (cur.length) out.push(cur)
  return out
}

/**
 * Verlauf über die Runden (schlichtes SVG, Farben nur über Marken-Tokens):
 * Skala 1–10, x = Runden in zeitlicher Folge. Je Bewertendem eine dünne Linie
 * mit Kreis-Markern, der Durchschnitt als dicke Linie in `brand-ink`. Ein
 * fehlender Wert ist eine Lücke, nie 0. Offene Runden sind grau hinterlegt,
 * der Durchschnitt dort ein hohler Punkt (vorläufig). Gleiche Werte mehrerer
 * Linien werden leicht versetzt, damit jede sichtbar bleibt.
 */
export default function TrendChart({ rounds, average, lines = [], size = 'large', label, showAverage = true }: {
  rounds: SeriesPoint[]
  /** Durchschnitt je Runde (gleiche Länge wie `rounds`), null = kein Wert. */
  average: (number | null)[]
  lines?: AlignedLine[]
  size?: 'large' | 'small'
  label: string
  showAverage?: boolean
}) {
  const S = SIZES[size]
  if (rounds.length === 0) {
    return <p className="text-sm text-brand-text-muted">Noch keine Bewertung vorhanden.</p>
  }
  const y = (v: number) => S.BOTTOM - ((v - 1) / 9) * (S.BOTTOM - S.TOP)
  const x = (i: number) => (rounds.length === 1 ? (S.LEFT + S.RIGHT) / 2 : S.LEFT + (i * (S.RIGHT - S.LEFT)) / (rounds.length - 1))
  const halfStep = rounds.length === 1 ? (S.RIGHT - S.LEFT) / 4 : (S.RIGHT - S.LEFT) / (rounds.length - 1) / 2
  // Versatz bei gleichen Werten: je Linie um 1,5 Einheiten, zentriert.
  const offset = (i: number) => (i - (lines.length - 1) / 2) * 1.5
  const ticks = size === 'large' ? [1, 4, 7, 10] : [1, 5, 10]

  return (
    <svg viewBox={`0 0 ${S.W} ${S.H}`} className="w-full h-auto" role="img" aria-label={label}>
      {rounds.map((r, i) => r.status === 'open' && (
        <rect key={`open-${r.round_id}`} data-testid="open-round" x={Math.max(S.LEFT - 10, x(i) - halfStep)} y={S.TOP - 8}
          width={Math.min(halfStep * 2, S.RIGHT + 10 - Math.max(S.LEFT - 10, x(i) - halfStep))} height={S.BOTTOM - S.TOP + 16}
          fill="var(--color-brand-gray)" fillOpacity="0.5" />
      ))}
      {ticks.map(n => (
        <g key={n}>
          <line x1={S.LEFT} x2={S.RIGHT} y1={y(n)} y2={y(n)} stroke="var(--color-brand-border-subtle)" />
          <text x={S.LEFT - 8} y={y(n) + 4} fontSize="12" textAnchor="end" fill="var(--color-brand-text-muted)">{n}</text>
        </g>
      ))}
      {showAverage && (() => {
        const pts = average.map((v, i) => (v == null ? null : { x: x(i), y: y(v) }))
        return (
          <g data-testid="average-line">
            {segments(pts).filter(seg => seg.length > 1).map((seg, si) => (
              <polyline key={si} fill="none" stroke="var(--color-brand-ink)" strokeWidth="3"
                points={seg.map(p => `${p.x},${p.y}`).join(' ')} />
            ))}
            {pts.map((p, i) => p && (
              <g key={rounds[i].round_id} data-testid="chart-point" data-status={rounds[i].status}>
                <circle cx={p.x} cy={p.y} r={S.avgR}
                  fill={rounds[i].status === 'closed' ? 'var(--color-brand-accent)' : 'var(--color-brand-white)'}
                  stroke="var(--color-brand-ink)" strokeWidth="2">
                  <title>{`${rounds[i].title} (${formatDay(rounds[i].held_on)}${rounds[i].status === 'open' ? ', vorläufig' : ''}): Ø ${formatAverage(average[i])}`}</title>
                </circle>
                {size === 'large' && (
                  <text x={p.x} y={p.y - 12} fontSize="12" textAnchor="middle" fill="var(--color-brand-text)">{formatAverage(average[i])}</text>
                )}
              </g>
            ))}
          </g>
        )
      })()}
      {/* Trainer-Linien über dem Durchschnitt: ein Wert gleich dem Schnitt bleibt als Punkt im Schnitt-Marker sichtbar. */}
      {lines.map((ln, li) => {
        const pts = ln.values.map((v, i) => (v == null ? null : { x: x(i), y: y(v) + offset(li) }))
        return (
          <g key={ln.key} data-testid="rater-line" data-rater={ln.key}>
            {segments(pts).filter(seg => seg.length > 1).map((seg, si) => (
              <polyline key={si} fill="none" stroke={ln.style.color} strokeWidth="1.6" strokeDasharray={ln.style.dash}
                points={seg.map(p => `${p.x},${p.y}`).join(' ')} />
            ))}
            {pts.map((p, i) => p && (
              <circle key={i} cx={p.x} cy={p.y} r={S.lineR} fill={ln.style.color}>
                <title>{`${ln.label} · ${rounds[i].title}: ${ln.values[i]}`}</title>
              </circle>
            ))}
          </g>
        )
      })}
      <text x={S.LEFT} y={S.H - 8} fontSize="12" fill="var(--color-brand-text-muted)">{formatDay(rounds[0].held_on)}</text>
      {rounds.length > 1 && (
        <text x={S.RIGHT} y={S.H - 8} fontSize="12" textAnchor="end" fill="var(--color-brand-text-muted)">{formatDay(rounds[rounds.length - 1].held_on)}</text>
      )}
    </svg>
  )
}
