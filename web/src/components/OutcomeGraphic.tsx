/**
 * Bild zum Ausgang eines Spiels im Ergebnis-Modal (Change ergebnis-meldung):
 * Sieg = Handball mit Strahlenkranz und Stern, Unentschieden = zwei Bälle mit
 * Gleichheitszeichen, Niederlage = Ball mit Pfeil nach oben („Kopf hoch").
 * Inline-SVG mit Farb-Tokens wie PlacementGraphic, folgt Instanz und Variante.
 */
export type Outcome = 'win' | 'draw' | 'loss'

function Ball({ cx, cy, r, fill, seam }: { cx: number; cy: number; r: number; fill: string; seam: string }) {
  // Handball: Kugel mit den typischen Nähten (zwei Bögen und ein Mittelband)
  return (
    <g>
      <circle cx={cx} cy={cy} r={r} fill={fill} />
      <path d={`M${cx - r} ${cy} Q${cx} ${cy - r * 0.35} ${cx + r} ${cy}`} fill="none" stroke={seam} strokeWidth={r * 0.09} />
      <path d={`M${cx - r * 0.55} ${cy - r * 0.83} Q${cx - r * 0.15} ${cy} ${cx - r * 0.55} ${cy + r * 0.83}`} fill="none" stroke={seam} strokeWidth={r * 0.09} />
      <path d={`M${cx + r * 0.55} ${cy - r * 0.83} Q${cx + r * 0.15} ${cy} ${cx + r * 0.55} ${cy + r * 0.83}`} fill="none" stroke={seam} strokeWidth={r * 0.09} />
      <circle cx={cx - r * 0.38} cy={cy - r * 0.42} r={r * 0.16} fill="var(--color-brand-white)" opacity="0.55" />
    </g>
  )
}

export default function OutcomeGraphic({ outcome, className = '' }: { outcome: Outcome; className?: string }) {
  // --outcome-ball: matchday setzt Weiß, weil der Ball auf dem Akzent-Hallenboden sonst verschwände
  const ball = 'var(--outcome-ball, var(--color-brand-accent))'
  const seam = 'var(--color-brand-ink)'
  return (
    <svg viewBox="0 0 120 120" className={`ui-outcome-graphic ${className}`.trim()} aria-hidden="true" focusable="false">
      {outcome === 'win' && (
        <g>
          <g className="ui-placement-rays" style={{ transformOrigin: '60px 64px' }}>
            {Array.from({ length: 10 }, (_, i) => (
              <path key={i} d="M60 64 L56 10 L64 10 Z" fill="var(--color-brand-medal-gold)" opacity="0.3" transform={`rotate(${i * 36} 60 64)`} />
            ))}
          </g>
          <Ball cx={60} cy={66} r={32} fill={ball} seam={seam} />
          <path d="M60 6 L64.5 16.5 L75.5 17.3 L67 24.4 L69.8 35.2 L60 29.3 L50.2 35.2 L53 24.4 L44.5 17.3 L55.5 16.5 Z"
            fill="var(--color-brand-medal-gold)" stroke="var(--color-brand-ink)" strokeWidth="2" strokeLinejoin="round" />
        </g>
      )}
      {outcome === 'draw' && (
        <g>
          <Ball cx={34} cy={62} r={24} fill={ball} seam={seam} />
          <Ball cx={86} cy={62} r={24} fill={ball} seam={seam} />
          <rect x="52" y="52" width="16" height="6" rx="1.5" fill="var(--color-brand-white)" stroke="var(--color-brand-ink)" strokeWidth="2" />
          <rect x="52" y="64" width="16" height="6" rx="1.5" fill="var(--color-brand-white)" stroke="var(--color-brand-ink)" strokeWidth="2" />
        </g>
      )}
      {outcome === 'loss' && (
        <g>
          <Ball cx={60} cy={74} r={30} fill={`color-mix(in srgb, ${ball} 55%, var(--color-brand-border))`} seam={seam} />
          <path d="M60 6 L78 26 H67 V40 H53 V26 H42 Z" fill="var(--color-brand-white)" stroke="var(--color-brand-ink)" strokeWidth="2.5" strokeLinejoin="round" />
        </g>
      )}
    </svg>
  )
}
