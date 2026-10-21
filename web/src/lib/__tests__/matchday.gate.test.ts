import { readFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import * as buttonStyles from '../buttonStyles'
import * as typography from '../typography'

/**
 * Gate der Oberflächen-Variante `matchday` (Change ui-matchday): Jede Klassen-
 * Konstante für ein Bedienelement oder eine Typografie-Rolle trägt einen
 * `ui-*`-Marker. Über ihn setzt `index.css` unter `[data-ui='matchday']` das neue
 * Aussehen; ohne Marker bliebe das Element in der Variante klassisch.
 *
 * Ausgenommen sind Bausteine, die kein eigenes Element beschreiben: Höhe,
 * Select-Padding und die Kachelform (die trägt den Marker `kachel`).
 */
const KEINE_ELEMENTE = new Set(['HEADER_H', 'SELECT_CHEVRON_ROOM', 'CARD_FRAME'])
const MARKER = /(^|\s)ui-[a-z-]+(\s|$)/

function constants(mod: Record<string, unknown>) {
  return Object.entries(mod).filter(([name, v]) => typeof v === 'string' && !KEINE_ELEMENTE.has(name)) as [string, string][]
}

describe('matchday.gate', () => {
  it.each([...constants(buttonStyles), ...constants(typography)])('%s trägt einen ui-Marker', (_name, value) => {
    expect(value).toMatch(MARKER)
  })

  it('Ausnahmen existieren noch (verwaiste Einträge fallen auf)', () => {
    for (const name of KEINE_ELEMENTE) expect(name in buttonStyles).toBe(true)
  })

  it('Poison: eine Konstante ohne Marker fällt auf', () => {
    expect('bg-brand-accent text-brand-ink rounded-md px-4').not.toMatch(MARKER)
    expect('bg-brand-accent ui-btn ui-btn-primary').toMatch(MARKER)
  })
})

/**
 * Gestaltungsregeln der Variante (Change ui-matchday-regeln) direkt an `matchday.css`:
 * 1. Rundungen nur an Avataren – jede Regel mit `border-radius` ≠ 0 muss einen Avatar-Selektor tragen.
 * 2. Grün trägt Ink – keine Regel setzt Grün als Fläche und zugleich Weiß als Schrift.
 */
const MATCHDAY_CSS = readFileSync(join(resolve(process.cwd(), 'src'), 'matchday.css'), 'utf8')

/** Innerste Regeln als [Selektor, Rumpf]; @media-Blöcke werden durchlaufen. */
export function cssRules(css: string): [string, string][] {
  const src = css.replace(/\/\*[\s\S]*?\*\//g, '')
  const out: [string, string][] = []
  const re = /([^{}]+)\{([^{}]*)\}/g
  let m: RegExpExecArray | null
  while ((m = re.exec(src))) {
    const sel = m[1].trim().split(/\n/).pop()!.trim()
    if (!sel.startsWith('@')) out.push([sel, m[2]])
  }
  return out
}

// Selektoren, an denen Rundungen erlaubt sind (Avatare). Jeder Eintrag muss in matchday.css vorkommen.
const RUNDUNG_ERLAUBT = ['.ui-avatar', '[data-initials]']

function rundungsVerstoesse(css: string): string[] {
  return cssRules(css)
    .filter(([, body]) => [...body.matchAll(/border-radius\s*:\s*([^;]+)/g)].some(m => !/^0(px)?$/.test(m[1].trim())))
    .filter(([sel]) => !RUNDUNG_ERLAUBT.some(a => sel.includes(a)))
    .map(([sel]) => sel)
}

function gruenVerstoesse(css: string): string[] {
  return cssRules(css)
    .filter(([sel, body]) => {
      const gruenFlaeche = /(background(-color)?|--_bg)\s*:\s*var\(--color-brand-green\)/.test(body) || /\.bg-brand-green\b/.test(sel)
      const weissSchrift = /(^|[;\s])(color|--_fg)\s*:\s*var\(--color-brand-white\)/.test(body)
      return gruenFlaeche && weissSchrift
    })
    .map(([sel]) => sel)
}

describe('matchday.gate – Gestaltungsregeln in matchday.css', () => {
  it('Rundungen nur an Avataren', () => {
    expect(rundungsVerstoesse(MATCHDAY_CSS)).toEqual([])
  })

  it('Grün trägt Ink: nie Weiß auf Grün', () => {
    expect(gruenVerstoesse(MATCHDAY_CSS)).toEqual([])
  })

  it('Ausnahmen der Rundung existieren noch (verwaiste Einträge fallen auf)', () => {
    for (const a of RUNDUNG_ERLAUBT) expect(MATCHDAY_CSS.includes(a)).toBe(true)
  })

  it('Poison: Rundung und Weiß auf Grün werden gemeldet', () => {
    const gift = "[data-ui='matchday'] .ui-x { border-radius: 6px; }\n[data-ui='matchday'] .ui-y { background: var(--color-brand-green); color: var(--color-brand-white); }\n@media (min-width: 640px) { [data-ui='matchday'] .ui-z { border-radius: 50%; } }"
    expect(rundungsVerstoesse(gift)).toEqual(["[data-ui='matchday'] .ui-x", "[data-ui='matchday'] .ui-z"])
    expect(gruenVerstoesse(gift)).toEqual(["[data-ui='matchday'] .ui-y"])
    expect(rundungsVerstoesse("[data-ui='matchday'] .ui-avatar { border-radius: 50%; } .ui-a { border-radius: 0; }")).toEqual([])
    expect(gruenVerstoesse(".ui-t { background: var(--color-brand-green); color: var(--color-brand-ink); }")).toEqual([])
  })
})
