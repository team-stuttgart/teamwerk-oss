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
