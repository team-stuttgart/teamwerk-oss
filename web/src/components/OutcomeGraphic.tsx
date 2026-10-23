import { useId } from 'react'

/**
 * Bild zum Ausgang eines Spiels im Ergebnis-Modal (Change ergebnis-meldung):
 * Sieg = Handball im Lorbeerkranz mit Stern, Unentschieden = Ball auf der
 * Mittellinie, Niederlage = gedämpfter Ball mit Doppelpfeil nach vorn („Kopf hoch").
 * Inline-SVG mit Farb-Tokens wie PlacementGraphic, folgt Instanz und Variante;
 * Linien und Pfeile nehmen die Schriftfarbe der Karte (currentColor).
 */
export type Outcome = 'win' | 'draw' | 'loss'

type Pt = [number, number]
const pol = (cx: number, cy: number, r: number, deg: number): Pt => [cx + r * Math.cos((deg * Math.PI) / 180), cy + r * Math.sin((deg * Math.PI) / 180)]
const fmt = (p: Pt) => `${p[0].toFixed(3)} ${p[1].toFixed(3)}`
const poly = (pts: Pt[]) => `M${pts.map(fmt).join(' L')} Z`
const pent = (o: Pt, r: number, rot: number) => Array.from({ length: 5 }, (_, j) => pol(o[0], o[1], r, rot + 72 * j))

// Handball-Paneele im Einheitskreis (Radius 1), einmal berechnet: Fünfeck in der
// Mitte, angeschnittene Fünfecke am Rand, Sechseck-Nähte dazwischen. Der Ball
// skaliert per transform, deshalb sind auch die Strichstärken in Einheiten.
const SEAM = 0.06
const BALL = (() => {
  const c: Pt = [-0.06, -0.06] // leicht nach links oben versetzt, wirkt räumlich
  const center = pent(c, 0.27, -90)
  const edges = Array.from({ length: 5 }, (_, k) => {
    const b = -90 + 72 * k + 36
    return pent(pol(c[0], c[1], 1.02, b), 0.2835, b + 216)
  })
  const dist = (p: Pt, q: Pt) => (p[0] - q[0]) ** 2 + (p[1] - q[1]) ** 2
  const seams: string[] = []
  center.forEach((v, k) => {
    const w = pol(c[0], c[1], 0.6, -90 + 72 * k)
    seams.push(`M${fmt(v)} L${fmt(w)}`)
    for (const ev of [edges[k], edges[(k + 4) % 5]]) {
      const near = ev.reduce((a, q) => (dist(q, w) < dist(a, w) ? q : a))
      seams.push(`M${fmt(w)} L${fmt(near)}`)
    }
  })
  for (const ev of edges) {
    for (const q of [...ev].sort((a, b) => dist(a, [0, 0]) - dist(b, [0, 0])).slice(-2)) {
      seams.push(`M${fmt(q)} L${fmt(pol(0, 0, 1.3, (Math.atan2(q[1], q[0]) * 180) / Math.PI))}`)
    }
  }
  return { panels: [center, ...edges].map(poly), seams: seams.join(' ') }
})()

// Lorbeer um den Siegerball: zwei Zweige von unten nach oben, Blattpaare entlang der Tangente
const LAUREL = (() => {
  const [cx, cy, R] = [60, 62, 46]
  const stems: string[] = []
  const leaves: string[] = []
  for (const side of [-1, 1]) {
    const degs = Array.from({ length: 7 }, (_, i) => 90 + side * (28 + i * 18))
    stems.push(`M${fmt(pol(cx, cy, R, degs[0]))} A${R} ${R} 0 0 ${side > 0 ? 1 : 0} ${fmt(pol(cx, cy, R, degs[6]))}`)
    degs.forEach((deg, i) => {
      const [x, y] = pol(cx, cy, R, deg)
      for (const lean of [-35, 35]) {
        const a = ((deg + side * 90 + lean) * Math.PI) / 180
        const [len, wid] = [11 - i * 0.4, 3.6]
        const tip: Pt = [x + len * Math.cos(a), y + len * Math.sin(a)]
        const mid: Pt = [x + (len / 2) * Math.cos(a), y + (len / 2) * Math.sin(a)]
        const nrm: Pt = [-Math.sin(a) * wid, Math.cos(a) * wid]
        leaves.push(`M${fmt([x, y])} Q${fmt([mid[0] + nrm[0], mid[1] + nrm[1]])} ${fmt(tip)} Q${fmt([mid[0] - nrm[0], mid[1] - nrm[1]])} ${fmt([x, y])} Z`)
      }
    })
  }
  return { stems: stems.join(' '), leaves: leaves.join(' ') }
})()

function Ball({ cx, cy, r, fill, muted = false }: { cx: number; cy: number; r: number; fill: string; muted?: boolean }) {
  // useId liefert Sonderzeichen (« » :), die in url(#…) nicht sicher sind
  const clip = `ball${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`
  const ink = 'var(--color-brand-ink)'
  return (
    <g transform={`translate(${cx} ${cy}) scale(${r})`}>
      <clipPath id={clip}><circle r="1" /></clipPath>
      <circle r="1" fill={fill} />
      <g clipPath={`url(#${clip})`}>
        <path d={BALL.seams} fill="none" stroke={ink} strokeWidth={SEAM} strokeLinecap="round" />
        {BALL.panels.map((d, i) => <path key={i} d={d} fill={ink} stroke={ink} strokeWidth={SEAM} strokeLinejoin="round" />)}
        <path d="M-1 0 A1 1 0 0 0 1 0 A1 0.75 0 0 1 -1 0 Z" transform="rotate(-30)" fill={ink} opacity="0.12" />
      </g>
      <ellipse cx="-0.45" cy="-0.52" rx="0.17" ry="0.09" transform="rotate(-40 -0.45 -0.52)" fill="var(--color-brand-white)" opacity="0.8" />
      <circle r={1 - SEAM / 2} fill="none" stroke={ink} strokeWidth={SEAM * 1.3} />
      {muted && <circle r="1" fill="var(--color-brand-white)" opacity="0.45" />}
    </g>
  )
}

export default function OutcomeGraphic({ outcome, className = '' }: { outcome: Outcome; className?: string }) {
  // --outcome-ball/--outcome-trophy: matchday setzt Weiß bzw. Ink, weil Ball und Gold auf dem Akzent-Hallenboden sonst verschwänden
  const ball = 'var(--outcome-ball, var(--color-brand-accent))'
  const trophy = 'var(--outcome-trophy, var(--color-brand-medal-gold))'
  return (
    <svg viewBox="0 0 120 120" className={`ui-outcome-graphic ${className}`.trim()} aria-hidden="true" focusable="false">
      {outcome === 'win' && (
        <g>
          <path d={LAUREL.stems} fill="none" stroke={trophy} strokeWidth="2.2" strokeLinecap="round" />
          <path d={LAUREL.leaves} fill={trophy} />
          <Ball cx={60} cy={60} r={30} fill={ball} />
          <path d="M60 6 L63.6 14.3 L72.6 15 L65.8 20.8 L67.9 29.6 L60 24.8 L52.1 29.6 L54.2 20.8 L47.4 15 L56.4 14.3 Z" fill={trophy} />
        </g>
      )}
      {outcome === 'draw' && (
        <g>
          {/* Mittellinie, der Ball liegt genau darauf; eine Hälfte abgedunkelt */}
          <rect x="58" y="6" width="4" height="108" fill="currentColor" opacity="0.55" />
          <Ball cx={60} cy={60} r={32} fill={ball} />
          <path d="M60 28 A32 32 0 0 1 60 92 Z" fill="var(--color-brand-ink)" opacity="0.18" />
          <rect x="58" y="22" width="4" height="76" fill="currentColor" />
        </g>
      )}
      {outcome === 'loss' && (
        <g>
          <Ball cx={48} cy={62} r={30} fill={ball} muted />
          {[[86, 0.55], [100, 1]].map(([x, op]) => (
            <path key={x} d={`M${x} 46 L${x + 14} 62 L${x} 78`} fill="none" stroke="currentColor" strokeWidth="7" strokeLinecap="round" strokeLinejoin="round" opacity={op} />
          ))}
        </g>
      )}
    </svg>
  )
}
