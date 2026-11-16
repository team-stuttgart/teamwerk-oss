import { useState } from 'react'
import { verlaufPunkte } from '../../lib/staffeln'
import type { ProgressionDay } from '../../lib/staffeln'
import { isOwnTeam } from '../../lib/staffelHighlight'
import { CARD } from '../../lib/buttonStyles'

// Die Palette sind die brand-Tokens aus dem @theme-Block in index.css als
// CSS-Variablen, damit sie einer Instanz-theme.css folgen. Sie gehen als
// Inline-Style an die SVG-Elemente (je Mannschaft wechselnd, deshalb keine
// zur Bauzeit erzeugbare Klasse). Acht Farbtöne mit deutlichem Abstand
// (kein zweites Blau neben `blue`, kein helles Gelb); aufeinanderfolgende
// Einträge unterscheiden sich stark, weil Nachbarn im Diagramm oft dicht liegen.
const COLORS = [
  'var(--color-brand-ink)', 'var(--color-brand-danger)', 'var(--color-brand-green)',
  'var(--color-brand-warning)', 'var(--color-brand-blue)', 'var(--color-brand-accent)',
  'var(--color-brand-medal-bronze)', 'var(--color-brand-text-muted)',
]
// brand-border-subtle (Gitterlinien) und brand-text-muted (Achsenbeschriftung).
const GRID = 'var(--color-brand-border-subtle)'
const AXIS_TEXT = 'var(--color-brand-text-muted)'

// Bei mehr Mannschaften als Farben wird rotiert — und zusätzlich die
// Strichführung variiert, damit die Zuordnung ohne Farbsehen möglich bleibt.
// Linie und Legende ziehen ihren Stil aus derselben Funktion, sonst fehlt der
// Legende die Strichführung, an der man die Linie erkennt.
const DASHES = ['', '8 4', '2 3']

function seriesStyle(index: number): { color: string; dash: string } {
  return { color: COLORS[index % COLORS.length], dash: DASHES[Math.floor(index / COLORS.length) % DASHES.length] }
}

// Feste Pixelmaße statt viewBox-Skalierung: der Zeilenabstand entspricht einer
// Tabellenzeile (px-2 py-2 text-sm ≈ 36 px, siehe Spielmatrix), der
// Spaltenabstand demselben Wert — so bleibt die Kurve so dicht wie die Tabelle
// darunter, statt mit der Fensterbreite aufzublähen. Viele Spieltage scrollen
// waagerecht.
const STEP = 36
const PAD = { top: 12, right: 16, bottom: 30, left: 28 }

/**
 * Platzierungsverlauf als Inline-SVG — eine Polyline je Mannschaft.
 *
 * Bewusst ohne Chart-Bibliothek: ein Rang-Verlauf ist eine Polyline, und
 * recharts wären ~95 kB gzip im PWA-Cache für eine Abhängigkeit, die sonst
 * niemand im Projekt nutzt (design.md §8). Legende und Hervorhebung bei Hover
 * sind selbst gebaut.
 *
 * Die Y-Achse ist INVERTIERT: Rang 1 steht oben. Ein Verlauf, in dem der
 * Tabellenführer unten läuft, liest sich falsch herum.
 */
export default function StandingsChart({
  days, ownTeams, onTeamClick,
}: { days: ProgressionDay[]; ownTeams: string[]; onTeamClick?: (team: string) => void }) {
  const [hover, setHover] = useState<string | null>(null)
  // Per Klick oder Tippen gewählte Mannschaft (Touch kennt kein Hover); ein
  // zweiter Klick auf dieselbe Mannschaft oder ein Klick ins Leere hebt sie auf.
  const [selected, setSelected] = useState<string | null>(null)
  const toggle = (team: string) => setSelected((cur) => (cur === team ? null : team))
  const active = selected ?? hover

  if (days.length === 0) {
    return (
      <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
        Noch keine gespielte Begegnung — der Verlauf beginnt mit dem ersten Ergebnis.
      </div>
    )
  }

  const teams = Array.from(new Set(days.flatMap((d) => d.entries.map((e) => e.team)))).sort()
  const maxRank = Math.max(...days.flatMap((d) => d.entries.map((e) => e.rank)))
  const W = PAD.left + (days.length - 1) * STEP + PAD.right
  const H = PAD.top + (maxRank - 1) * STEP + PAD.bottom

  const x = (i: number) => PAD.left + i * STEP
  const y = (rank: number) => PAD.top + (rank - 1) * STEP

  return (
    <div className={`${CARD} p-4`}>
      <div className="overflow-x-auto">
        <svg
          width={W}
          height={H}
          viewBox={`0 0 ${W} ${H}`}
          className="block"
          role="img"
          aria-label="Platzierungsverlauf über die Spieltage, beste Platzierung oben"
        >
          {/* Fläche hinter allem: ein Klick ins Leere hebt die Auswahl auf. */}
          <rect x={0} y={0} width={W} height={H} fill="transparent" onClick={() => setSelected(null)} />
          {Array.from({ length: maxRank }, (_, i) => i + 1).map((rank) => (
            <g key={rank}>
              <line
                x1={PAD.left} x2={W - PAD.right} y1={y(rank)} y2={y(rank)}
                style={{ stroke: GRID }} strokeWidth={1}
              />
              <text x={PAD.left - 10} y={y(rank) + 4} textAnchor="end" className="text-[10px]" style={{ fill: AXIS_TEXT }}>{rank}</text>
            </g>
          ))}
          {days.map((d, i) => (
            <text
              key={d.date} x={x(i)} y={H - 8}
              textAnchor="middle" className="text-[10px]" style={{ fill: AXIS_TEXT }}
            >
              {kurzDatum(d.date)}
            </text>
          ))}
          {teams.map((team, ti) => ({ team, ti })).sort((a, b) => Number(a.team === selected) - Number(b.team === selected)).map(({ team, ti }) => {
            const own = isOwnTeam(ownTeams, team)
            const punkte = verlaufPunkte(days, team)
            if (punkte.length === 0) return null
            const { color, dash } = seriesStyle(ti)
            const isSel = selected === team
            const faded = active !== null && active !== team && !own
            // Die eigene Linie trägt die doppelte Strichstärke — dieselbe
            // Auszeichnung wie die Zeilenmarkierung in den Tabellen, nur in
            // der Form, die eine Grafik dafür hat.
            const width = isSel ? 5 : own ? 4 : active === team ? 3.5 : 2
            return (
              <g key={team} data-team={team} data-own={own || undefined} data-selected={isSel || undefined} opacity={faded ? 0.25 : 1}>
                {/* Die Linie läuft durch jeden Spieltag (auch spielfrei), die
                    Kreise markieren nur Tage mit eigenem Spiel. Eine Polyline
                    aus einem Punkt zeichnet nichts. */}
                {punkte.length > 1 && (
                  <polyline
                    points={punkte.map((p) => `${x(p.day)},${y(p.rank)}`).join(' ')}
                    fill="none"
                    style={{ stroke: color }}
                    strokeDasharray={dash}
                    strokeWidth={width}
                    strokeLinejoin="round"
                    pointerEvents="none"
                  />
                )}
                {/* Breite, unsichtbare Trefferfläche: eine 2 px dünne Linie trifft
                    kein Finger. */}
                {punkte.length > 1 && (
                  <path
                    data-hit
                    d={punkte.map((p, i) => `${i === 0 ? 'M' : 'L'}${x(p.day)},${y(p.rank)}`).join(' ')}
                    fill="none"
                    stroke="transparent"
                    strokeWidth={18}
                    strokeLinejoin="round"
                    pointerEvents="stroke"
                    className="cursor-pointer"
                    onClick={() => toggle(team)}
                    onMouseEnter={() => setHover(team)}
                    onMouseLeave={() => setHover(null)}
                  />
                )}
                {punkte.filter((p) => p.played).map((p) => (
                  <circle
                    key={p.day}
                    cx={x(p.day)}
                    cy={y(p.rank)}
                    r={own ? 4.5 : 3.5}
                    style={{ fill: color }}
                    className="cursor-pointer"
                    onClick={() => toggle(team)}
                    onMouseEnter={() => setHover(team)}
                    onMouseLeave={() => setHover(null)}
                  >
                    <title>{`${team} · ${kurzDatum(days[p.day].date)} · Platz ${p.rank}`}</title>
                  </circle>
                ))}
                {isSel && (
                  <text
                    data-label
                    x={x(punkte[punkte.length - 1].day)}
                    y={y(punkte[punkte.length - 1].rank) - 9}
                    textAnchor="end"
                    className="text-[11px] font-semibold"
                    style={{ fill: color, stroke: 'var(--color-brand-white)', strokeWidth: 3, paintOrder: 'stroke' }}
                    pointerEvents="none"
                  >
                    {team}
                  </text>
                )}
              </g>
            )
          })}
        </svg>
      </div>
      <ul className="flex flex-wrap gap-x-4 gap-y-1 mt-3">
        {teams.map((team, ti) => {
          const own = isOwnTeam(ownTeams, team)
          return (
            <li
              key={team}
              onMouseEnter={() => setHover(team)}
              onMouseLeave={() => setHover(null)}
              onClick={() => toggle(team)}
              aria-current={own || undefined}
              data-selected={selected === team || undefined}
              className={`inline-flex items-center gap-1 text-xs cursor-pointer px-1 rounded-sm ${
                selected === team ? 'bg-brand-table-select font-semibold text-brand-text ring-1 ring-brand-ink'
                  : own ? 'bg-brand-table-select font-semibold' : 'text-brand-text-muted'
              }`}
            >
              <LegendSwatch index={ti} own={own} />
              {onTeamClick ? (
                <button
                  type="button"
                  // Erster Tipp wählt die Mannschaft (auf Touch gibt es kein Hover),
                  // der Tipp auf den Namen einer gewählten öffnet die Spielerübersicht.
                  onClick={(ev) => {
                    if (selected === team) onTeamClick(team)
                    else { ev.stopPropagation(); setSelected(team) }
                  }}
                  className="hover:underline"
                  title="Mannschaft hervorheben; erneut tippen: Spielerübersicht"
                >
                  {team}
                </button>
              ) : team}
            </li>
          )
        })}
      </ul>
    </div>
  )
}

/** Muster der Linie im Diagramm (Farbe und Strichführung) als kurzes Linienstück. */
function LegendSwatch({ index, own }: { index: number; own: boolean }) {
  const { color, dash } = seriesStyle(index)
  return (
    <svg width="28" height="8" viewBox="0 0 28 8" className="shrink-0" aria-hidden="true" data-legend-swatch>
      <line x1="1" x2="27" y1="4" y2="4" style={{ stroke: color }} strokeWidth={own ? 4 : 2} strokeDasharray={dash} />
    </svg>
  )
}

function kurzDatum(date: string): string {
  return `${date.slice(8, 10)}.${date.slice(5, 7)}.`
}
