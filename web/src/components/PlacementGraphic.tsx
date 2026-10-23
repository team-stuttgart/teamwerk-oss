import { useId } from 'react'

const METAL: Record<number, string> = {
  1: 'var(--color-brand-medal-gold)',
  2: 'var(--color-brand-medal-silver)',
  3: 'var(--color-brand-medal-bronze)',
}

/**
 * Pokal (Platz 1), Medaille (Platz 2, 3) bzw. Holzmedaille (ab Platz 4) für das
 * Ergebnis-Modal (Change ergebnis-meldung). Inline-SVG mit Farb-Tokens statt
 * Bilddatei, damit die Grafik dem Instanz-Branding und der Variante folgt
 * (matchday setzt Gold auf Ink, siehe matchday.css).
 */
export default function PlacementGraphic({ place, className = '' }: { place: number; className?: string }) {
  const wood = place > 3
  const metal = METAL[place] ?? 'var(--color-brand-medal-wood)'
  // useId liefert Sonderzeichen (« » :), die in url(#…) nicht sicher sind
  const grainClip = `grain${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`
  const shine = `color-mix(in srgb, ${metal} 55%, var(--color-brand-white))`
  const shade = `color-mix(in srgb, ${metal} 70%, var(--color-brand-ink))`
  return (
    <svg viewBox="0 0 120 120" className={`ui-placement-graphic ${className}`.trim()} aria-hidden="true" focusable="false">
      {/* Strahlenkranz: zwölf Keile, dreht sich langsam (aus bei reduzierter Bewegung); Holz bleibt ohne */}
      {!wood && (
        <g className="ui-placement-rays" style={{ transformOrigin: '60px 54px' }}>
          {Array.from({ length: 12 }, (_, i) => (
            <path key={i} d="M60 54 L56 4 L64 4 Z" fill={metal} opacity="0.22" transform={`rotate(${i * 30} 60 54)`} />
          ))}
        </g>
      )}
      {place === 1 ? (
        <g>
          {/* Henkel */}
          <path d="M33 30 H20 C11 30 11 52 34 56" fill="none" stroke={shade} strokeWidth="6" strokeLinecap="round" />
          <path d="M87 30 H100 C109 30 109 52 86 56" fill="none" stroke={shade} strokeWidth="6" strokeLinecap="round" />
          {/* Kelch */}
          <path d="M30 20 H90 V40 C90 63 76 77 60 79 C44 77 30 63 30 40 Z" fill={metal} />
          <path d="M38 24 H48 V42 C48 58 54 68 60 71 C48 70 38 58 38 42 Z" fill={shine} opacity="0.85" />
          <rect x="28" y="16" width="64" height="7" rx="2" fill={shade} />
          {/* Stern */}
          <path d="M60 33 L63.5 41.5 L72.5 42 L65.5 47.8 L67.8 56.5 L60 51.6 L52.2 56.5 L54.5 47.8 L47.5 42 L56.5 41.5 Z" fill="var(--color-brand-white)" />
          {/* Fuß */}
          <rect x="54" y="79" width="12" height="13" fill={shade} />
          <rect x="40" y="91" width="40" height="8" rx="2" fill={metal} />
          <rect x="33" y="99" width="54" height="12" rx="2" fill={shade} />
          <rect x="45" y="102.5" width="30" height="5" rx="1" fill={shine} opacity="0.9" />
        </g>
      ) : (
        <g>
          {/* Band in den Vereinsfarben: Akzent mit Ink-Mittelstreifen. Die weiße
              Kante trennt es vom Hintergrund, der klassisch Ink und in matchday
              Akzent ist, also immer eine der beiden Bandfarben trägt. */}
          <path d="M80 6 H62 L54 46 H70 Z" fill="var(--color-brand-accent)" stroke="var(--color-brand-white)" strokeWidth="2" strokeLinejoin="round" />
          <path d="M74 6 H68 L59.3 46 H64.7 Z" fill="var(--color-brand-ink)" />
          <path d="M40 6 H58 L66 46 H50 Z" fill="var(--color-brand-accent)" stroke="var(--color-brand-white)" strokeWidth="2" strokeLinejoin="round" />
          <path d="M46 6 H52 L60.7 46 H55.3 Z" fill="var(--color-brand-ink)" />
          {/* Medaille */}
          <circle cx="60" cy="74" r="34" fill={shade} />
          <circle cx="60" cy="72" r="32" fill={metal} />
          {wood && <clipPath id={grainClip}><circle cx="60" cy="72" r="32" /></clipPath>}
          {wood && (
            <g clipPath={`url(#${grainClip})`} fill="none" stroke={shade} strokeWidth="1.6" strokeLinecap="round" opacity="0.55">
              {/* Maserung: Jahresringe um einen Ast unten links, dazu Längsfasern */}
              <ellipse cx="44" cy="90" rx="5" ry="3" />
              <ellipse cx="44" cy="90" rx="11" ry="6.5" />
              <path d="M24 60 C44 54 56 70 96 58" />
              <path d="M28 50 C48 44 62 58 92 46" />
              <path d="M30 80 C40 76 50 82 60 96 C66 104 80 100 94 94" />
              <path d="M36 40 C54 36 66 46 86 38" />
            </g>
          )}
          <circle cx="60" cy="72" r="24" fill="none" stroke={shine} strokeWidth="3" />
          <path d="M42 56 A24 24 0 0 1 60 48" fill="none" stroke="var(--color-brand-white)" strokeWidth="3" strokeLinecap="round" opacity="0.7" />
          <text x="60" y={place > 9 ? 82 : 84} textAnchor="middle" fontSize={place > 9 ? 28 : 34} fontWeight="900" fill="var(--color-brand-ink)" fontFamily="inherit">{place}</text>
        </g>
      )}
    </svg>
  )
}
