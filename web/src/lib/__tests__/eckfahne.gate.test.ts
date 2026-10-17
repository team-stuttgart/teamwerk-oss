import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'

/**
 * Gate für die umschaltbare Kachelform (Change `kachel-eckfahne`): Kacheln und
 * Modals beziehen ihre Form aus `CARD`/`MODAL`/`CARD_FRAME` (`lib/buttonStyles.ts`).
 * Nur dort steht der Marker `kachel`, an dem `index.css` mit
 * `UI_VARIANT=eckfahne` die Eckfahne zeichnet. Eine abgetippte Kachel
 * (`rounded-xl … border-t-4`) bliebe auf der Beta klassisch. Textuell, eine
 * Bremse, kein Beweis (wie `designTokens.gate`).
 */

const SRC = resolve(process.cwd(), 'src')
const SCAN_DIRS = ['pages', 'components']

function tsxFiles(dir: string): string[] {
  const out: string[] = []
  const walk = (d: string) => {
    for (const entry of readdirSync(d)) {
      const p = join(d, entry)
      if (statSync(p).isDirectory()) walk(p)
      else if (entry.endsWith('.tsx') && !entry.includes('.test.')) out.push(p)
    }
  }
  walk(join(SRC, dir))
  return out
}

const FRAME_CONST = /\$\{(?:CARD|MODAL|CARD_FRAME)\}/
const POSITIONED = /(?:^|[\s"'`])(?:sticky|fixed|absolute)(?=[\s"'`]|$)/

function findViolations(entries: { rel: string; src: string }[]): string[] {
  const out: string[] = []
  for (const { rel, src } of entries) {
    src.split('\n').forEach((line, i) => {
      const at = `${rel}:${i + 1}`
      if (/(?<![\w-])border-t-4(?![\w-])/.test(line)) {
        out.push(`${at}: abgetippte Kachel-Oberkante — CARD, MODAL oder CARD_FRAME aus lib/buttonStyles verwenden`)
      }
      if (/(?<![\w-])kachel(?![\w-])/.test(line) && !/^\s*(?:\/\/|\*|\{\/\*)/.test(line)) {
        out.push(`${at}: Marker kachel von Hand gesetzt — CARD_FRAME verwenden`)
      }
      // Die Eckfahne setzt position: relative für ihr ::before — eine anders
      // positionierte Kachel verlöre auf der Beta ihre Positionierung.
      if (FRAME_CONST.test(line) && POSITIONED.test(line)) {
        out.push(`${at}: Kachel auf sticky/fixed/absolute-Element — Eckfahne braucht position: relative`)
      }
      if (/sm:rounded-(?:l|tl)-3xl\b/.test(line) && !/\binhalt-rahmen\b/.test(line)) {
        out.push(`${at}: Abgrenzung des Inhaltsbereichs ohne inhalt-rahmen — auf der Beta bliebe sie rund`)
      }
    })
  }
  return out
}

describe('Eckfahne-Gate', () => {
  it('alle Kacheln und Modals in pages/ und components/ nutzen die Form-Konstanten', () => {
    const entries = SCAN_DIRS.flatMap(tsxFiles).map(p => ({
      rel: relative(SRC, p),
      src: readFileSync(p, 'utf8'),
    }))
    expect(entries.length).toBeGreaterThan(50)
    expect(findViolations(entries)).toEqual([])
  })

  it('Poison: abgetippte Kachel wird erkannt', () => {
    const src = '<div className="bg-brand-surface-card rounded-xl shadow-sm border-t-4 border-brand-accent p-6" />'
    expect(findViolations([{ rel: 'x.tsx', src }])).toHaveLength(1)
  })

  it('Poison: handgesetzter Marker wird erkannt', () => {
    const src = '<div className="rounded-xs border-t-2 kachel border-brand-accent" />'
    expect(findViolations([{ rel: 'x.tsx', src }])).toHaveLength(1)
  })

  it('Poison: Kachel auf positioniertem Element wird erkannt', () => {
    const src = '<div className={`sticky top-0 ${CARD} p-4`} />'
    expect(findViolations([{ rel: 'x.tsx', src }])).toHaveLength(1)
  })

  it('Poison: Inhaltsbereich ohne inhalt-rahmen wird erkannt', () => {
    const src = '<div className="flex-1 bg-brand-white sm:rounded-l-3xl sm:border-l-4 sm:border-brand-accent" />'
    expect(findViolations([{ rel: 'x.tsx', src }])).toHaveLength(1)
  })

  it('korrekte Kachel ist kein Befund', () => {
    const src = '<div className={`${CARD} p-6`} />\n<div className={`relative ${MODAL} w-full`} />'
    expect(findViolations([{ rel: 'x.tsx', src }])).toEqual([])
  })
})
