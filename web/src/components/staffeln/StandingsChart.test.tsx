import { describe, test, expect } from 'vitest'
import { fireEvent, render } from '@testing-library/react'
import StandingsChart from './StandingsChart'
import { gespieltePunkte, verlaufPunkte } from '../../lib/staffeln'
import type { ProgressionDay, ProgressionEntry } from '../../lib/staffeln'

const e = (team: string, rank: number, games: number): ProgressionEntry =>
  ({ team, rank, games, points: 0, goalsFor: 0, goalDiff: 0 })

// A spielt an beiden Tagen, B nur am ersten (am zweiten spielfrei, aber mit Platz).
const DAYS: ProgressionDay[] = [
  { date: '2026-09-20', entries: [e('A', 1, 1), e('B', 2, 1)] },
  { date: '2026-09-27', entries: [e('A', 2, 2), e('B', 1, 1), e('C', 3, 1)] },
]

describe('StandingsChart', () => {
  test('Punkt nur an Spieltagen, an denen die Mannschaft gespielt hat', () => {
    expect(gespieltePunkte(DAYS, 'A')).toEqual([{ day: 0, rank: 1 }, { day: 1, rank: 2 }])
    expect(gespieltePunkte(DAYS, 'B')).toEqual([{ day: 0, rank: 2 }])
    expect(gespieltePunkte(DAYS, 'C')).toEqual([{ day: 1, rank: 3 }])
  })

  test('Platzierung an jedem Datum, gespielt nur wo die Spielzahl steigt', () => {
    expect(verlaufPunkte(DAYS, 'B')).toEqual([
      { day: 0, rank: 2, played: true }, { day: 1, rank: 1, played: false },
    ])
  })

  test('Linie durch alle Tage, Kreis nur an Spieltagen der Mannschaft', () => {
    const { container } = render(<StandingsChart days={DAYS} ownTeams={[]} />)
    const linie = (t: string) => container.querySelector(`g[data-team="${t}"] polyline`)
    const punkte = (t: string) => container.querySelectorAll(`g[data-team="${t}"] circle`)
    expect(linie('A')).not.toBeNull()
    expect(punkte('A')).toHaveLength(2)
    expect(linie('B')).not.toBeNull()
    expect(punkte('B')).toHaveLength(1)
    expect(linie('C')).toBeNull()
    expect(punkte('C')).toHaveLength(1)
  })

  test('jedes Spieldatum steht an der Achse, Abstände fest', () => {
    const { container, getByText } = render(<StandingsChart days={DAYS} ownTeams={[]} />)
    expect(getByText('20.09.')).toBeInTheDocument()
    expect(getByText('27.09.')).toBeInTheDocument()
    const svg = container.querySelector('svg')!
    // 1 Spaltenschritt + Ränder, 2 Zeilenschritte + Ränder.
    expect(svg.getAttribute('width')).toBe(String(28 + 36 + 16))
    expect(svg.getAttribute('height')).toBe(String(12 + 2 * 36 + 30))
  })

  test('Legende zeigt dieselbe Farbe und Strichführung wie die Linie, auch nach einer Farbrunde', () => {
    const teams = Array.from({ length: 17 }, (_, i) => `T${String(i + 1).padStart(2, '0')}`)
    const days: ProgressionDay[] = [
      { date: '2026-09-20', entries: teams.map((t, i) => e(t, i + 1, 1)) },
      { date: '2026-09-27', entries: teams.map((t, i) => e(t, i + 1, 2)) },
    ]
    const { container } = render(<StandingsChart days={days} ownTeams={[]} />)
    const swatches = container.querySelectorAll('[data-legend-swatch] line')
    expect(swatches).toHaveLength(17)
    teams.forEach((t, i) => {
      const linie = container.querySelector(`g[data-team="${t}"] polyline`) as SVGElement
      const marke = swatches[i] as SVGElement
      expect(marke.getAttribute('stroke-dasharray') ?? '').toBe(linie.getAttribute('stroke-dasharray') ?? '')
      expect(marke.getAttribute('style')).toContain(linie.getAttribute('style') ?? '')
    })
    // Erste Runde durchgezogen, danach gestrichelt, danach gepunktet.
    expect(swatches[0].getAttribute('stroke-dasharray')).toBe('')
    expect(swatches[8].getAttribute('stroke-dasharray')).toBe('8 4')
    expect(swatches[16].getAttribute('stroke-dasharray')).toBe('2 3')
  })

  test('die acht Farben der ersten Runde sind paarweise verschieden', () => {
    const teams = Array.from({ length: 8 }, (_, i) => `T${i + 1}`)
    const days: ProgressionDay[] = [{ date: '2026-09-20', entries: teams.map((t, i) => e(t, i + 1, 1)) }]
    const { container } = render(<StandingsChart days={days} ownTeams={[]} />)
    const farben = Array.from(container.querySelectorAll('[data-legend-swatch] line')).map((l) => l.getAttribute('style'))
    expect(new Set(farben).size).toBe(8)
  })

  describe('Auswahl per Klick (auch auf Touch-Geräten)', () => {
    const teams = ['A', 'B', 'C']
    const days: ProgressionDay[] = [
      { date: '2026-09-20', entries: teams.map((t, i) => e(t, i + 1, 1)) },
      { date: '2026-09-27', entries: teams.map((t, i) => e(t, i + 1, 2)) },
    ]
    const opacity = (c: HTMLElement, t: string) => c.querySelector(`g[data-team="${t}"]`)!.getAttribute('opacity')

    test('Klick auf die Linie hebt Linie und Legendeneintrag hervor, die anderen treten zurück', () => {
      const { container } = render(<StandingsChart days={days} ownTeams={[]} />)
      fireEvent.click(container.querySelector('g[data-team="B"] path[data-hit]')!)
      expect(container.querySelector('g[data-team="B"]')!.getAttribute('data-selected')).toBe('true')
      expect(opacity(container, 'A')).toBe('0.25')
      expect(opacity(container, 'B')).toBe('1')
      expect(container.querySelector('li[data-selected]')!.textContent).toContain('B')
      expect(container.querySelector('g[data-team="B"] text[data-label]')!.textContent).toBe('B')
    })

    test('zweiter Klick und Klick ins Leere heben die Auswahl auf', () => {
      const { container } = render(<StandingsChart days={days} ownTeams={[]} />)
      const hit = container.querySelector('g[data-team="B"] path[data-hit]')!
      fireEvent.click(hit)
      fireEvent.click(hit)
      expect(container.querySelector('[data-selected]')).toBeNull()
      fireEvent.click(hit)
      fireEvent.click(container.querySelector('svg > rect')!)
      expect(container.querySelector('[data-selected]')).toBeNull()
      expect(container.querySelector('text[data-label]')).toBeNull()
    })

    test('Klick auf Legende oder Punkt wählt ebenfalls, die Auswahl bleibt ohne Hover bestehen', () => {
      const { container } = render(<StandingsChart days={days} ownTeams={[]} />)
      fireEvent.click(container.querySelector('li')!)
      expect(container.querySelector('g[data-team="A"]')!.getAttribute('data-selected')).toBe('true')
      fireEvent.mouseLeave(container.querySelector('li')!)
      expect(opacity(container, 'B')).toBe('0.25')
      fireEvent.click(container.querySelector('g[data-team="C"] circle')!)
      expect(container.querySelector('g[data-team="C"]')!.getAttribute('data-selected')).toBe('true')
      expect(container.querySelector('g[data-team="A"]')!.getAttribute('data-selected')).toBeNull()
    })
  })
})
