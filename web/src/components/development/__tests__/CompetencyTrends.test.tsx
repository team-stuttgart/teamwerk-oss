import { describe, test, expect } from 'vitest'
import { render, screen, fireEvent, within } from '@testing-library/react'
import CompetencyTrends from '../CompetencyTrends'
import { COMPETENCY_SERIES, RATERS, ROUNDS } from './fixtures'

function renderTrends(hidden = new Set<number>(), onOpen = (_id: number) => {}) {
  return render(
    <CompetencyTrends rounds={ROUNDS} series={COMPETENCY_SERIES} raters={RATERS} hidden={hidden} showAverage onOpen={onOpen} />,
  )
}

function card(label: string) {
  return screen.getAllByTestId('competency-trend').find(c => within(c).queryByRole('button', { name: label }))!
}

describe('CompetencyTrends', () => {
  test('ein Diagramm je Kompetenz, nach drei „n weitere“', () => {
    renderTrends()
    expect(screen.getAllByTestId('competency-trend')).toHaveLength(3)
    fireEvent.click(screen.getByRole('button', { name: '1 weitere' }))
    expect(screen.getAllByTestId('competency-trend')).toHaveLength(4)
    expect(within(card('Spielverständnis')).getByText('archiviert')).toBeTruthy()
  })

  test('je Bewertendem eine Linie, Lücke statt 0, Veränderung seit der ersten Runde', () => {
    renderTrends()
    const pass = card('Passqualität')
    expect(within(pass).getAllByTestId('rater-line').map(l => l.getAttribute('data-rater'))).toEqual(['1', '2', '3'])
    // Carla Probe bewertet nur Runde 3: ein Marker, keine Linie.
    const carla = within(pass).getAllByTestId('rater-line')[2]
    expect(carla.querySelectorAll('circle')).toHaveLength(1)
    expect(carla.querySelectorAll('polyline')).toHaveLength(0)
    // 4,5 → 7,67
    expect(within(pass).getByText('+3,2')).toBeTruthy()
    // Offene Runde vorläufig: hinterlegt, Schnitt als hohler Punkt.
    expect(within(pass).getAllByTestId('open-round')).toHaveLength(1)
    expect(within(pass).getAllByTestId('chart-point').map(p => p.getAttribute('data-status'))).toEqual(['closed', 'closed', 'open'])
    // Wurftechnik fehlt in Runde 2: zwei Punkte, der Schnitt zerfällt in Abschnitte ohne Verbindung.
    const wurf = card('Wurftechnik')
    expect(within(wurf).getAllByTestId('chart-point')).toHaveLength(2)
    expect(within(wurf).getByTestId('average-line').querySelectorAll('polyline')).toHaveLength(0)
  })

  test('Hinweis Abweichung ab 2 Punkten in der jüngsten Runde', () => {
    renderTrends()
    expect(within(card('Abwehrverhalten')).getByText('Abweichung 2 Pkt.')).toBeTruthy()
    expect(within(card('Passqualität')).queryByText(/Abweichung/)).toBeNull()
  })

  test('ausgeblendete Bewertende fehlen, der Schnitt bleibt', () => {
    renderTrends(new Set([2]))
    const pass = card('Passqualität')
    expect(within(pass).getAllByTestId('rater-line').map(l => l.getAttribute('data-rater'))).toEqual(['1', '3'])
    expect(within(pass).getAllByTestId('chart-point')).toHaveLength(3)
  })

  test('Klick auf die Kompetenz öffnet das Detail', () => {
    const opened: number[] = []
    renderTrends(new Set(), id => opened.push(id))
    fireEvent.click(screen.getByRole('button', { name: 'Abwehrverhalten' }))
    expect(opened).toEqual([2])
  })
})
