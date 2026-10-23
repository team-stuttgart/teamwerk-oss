import { describe, test, expect, vi, afterEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import GameResultsModal from './GameResultsModal'
import type { GameResultItem } from '../lib/gameResults'

const navigate = vi.fn()
vi.mock('react-router-dom', async orig => ({ ...(await orig<typeof import('react-router-dom')>()), useNavigate: () => navigate }))

afterEach(() => { cleanup(); navigate.mockReset() })

const result = (over: Partial<GameResultItem>): GameResultItem => ({
  id: 1, kind: 'result', scope: 'own', team: 'Männer 2', url: '/termine/spiel/1', isHome: false,
  date: '2026-09-20', opponent: 'TV Musterbach', goalsFor: 28, goalsAgainst: 24, outcome: 'win', ...over,
})

function renderModal(items: GameResultItem[], onClose = vi.fn()) {
  render(<MemoryRouter><GameResultsModal items={items} onClose={onClose} /></MemoryRouter>)
  return onClose
}

describe('GameResultsModal', () => {
  test('ohne Meldungen nichts', () => {
    const { container } = render(<MemoryRouter><GameResultsModal items={[]} onClose={() => {}} /></MemoryRouter>)
    expect(container).toBeEmptyDOMElement()
  })

  test('gruppiert eigene vor weiteren Mannschaften, Endstand mit Ausgang', () => {
    renderModal([result({ id: 2, scope: 'club', team: 'Männer 1', outcome: 'loss', goalsFor: 20, goalsAgainst: 22 }), result({})])
    expect(screen.getByRole('dialog', { name: 'Neue Ergebnisse' })).toBeInTheDocument()
    const labels = screen.getAllByText(/Meine Mannschaft|Weitere Mannschaften/).map(e => e.textContent)
    expect(labels).toEqual(['Meine Mannschaft', 'Weitere Mannschaften'])
    const win = screen.getByRole('button', { name: 'Sieg 28:24: Männer 2 gegen TV Musterbach' })
    expect(win).toHaveAttribute('data-outcome', 'win')
    expect(win).toHaveTextContent('Auswärtsspiel')
    // Auswärts: Gegner links (Heim), eigene Mannschaft rechts und markiert
    const sides = Array.from(win.querySelectorAll('.ui-result-side')).map(e => e.textContent)
    expect(sides).toEqual(['TV Musterbach', 'Männer 2'])
    expect(win.querySelector('.ui-result-own')).toHaveTextContent('Männer 2')
    expect(win.querySelector('.ui-result-board')).toHaveTextContent('24:28')
    const loss = screen.getByRole('button', { name: 'Niederlage 20:22: Männer 1 gegen TV Musterbach' })
    expect(loss).toHaveAttribute('data-outcome', 'loss')
    expect(loss).toHaveTextContent('Kopf hoch')
  })

  test('Meisterschaft steht oben mit Pokal, der Titel gratuliert', () => {
    renderModal([
      result({}),
      { id: 9, kind: 'placement', scope: 'own', team: 'Männer 2', url: '/staffeln?staffel=4', isHome: true, place: 1, staffel: 'Bezirksliga', pointsPlus: 30, pointsMinus: 6 },
    ])
    expect(screen.getByRole('dialog', { name: 'Glückwunsch!' })).toBeInTheDocument()
    const card = screen.getByRole('region', { name: 'Meister: Männer 2' })
    expect(card).toHaveTextContent('Bezirksliga · 30:6 Punkte')
    expect(card.querySelector('[data-place="1"]') ?? card).toHaveAttribute('data-place', '1')
    // Reihenfolge: Platzierung vor der Ergebnisliste.
    const order = Array.from(document.querySelectorAll('[data-place], .ui-result-card')).map(e => e.hasAttribute('data-place'))
    expect(order[0]).toBe(true)
  })

  test('Platz 2 heißt Vizemeister, Platz 3 Platz 3', () => {
    renderModal([
      { id: 5, kind: 'placement', scope: 'club', team: 'mB1', url: '/staffeln', isHome: true, place: 3, staffel: 'RL' },
      { id: 6, kind: 'placement', scope: 'club', team: 'wA1', url: '/staffeln', isHome: true, place: 2, staffel: 'OL' },
    ])
    expect(screen.getByRole('region', { name: 'Platz 3: mB1' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Vizemeister: wA1' })).toBeInTheDocument()
  })

  test('ab Platz 4 Holzmedaille mit Nummer, ohne Konfetti und ohne Glückwunsch', () => {
    renderModal([{ id: 7, kind: 'placement', scope: 'own', team: 'Männer 3', url: '/staffeln', isHome: true, place: 11, staffel: 'KL' }])
    const card = screen.getByRole('region', { name: 'Platz 11: Männer 3' })
    expect(card.querySelector('svg.ui-placement-graphic text')).toHaveTextContent('11')
    expect(card.querySelector('.ui-confetti')).toBeNull()
    expect(screen.getByText('Saisonabschluss')).toBeInTheDocument()
    expect(screen.queryByText('Glückwunsch!')).toBeNull()
  })

  test('Zeile springt zum Termin und schließt (bestätigt)', () => {
    const onClose = renderModal([result({})])
    fireEvent.click(screen.getByRole('button', { name: /^Sieg 28:24/ }))
    expect(onClose).toHaveBeenCalled()
    expect(navigate).toHaveBeenCalledWith('/termine/spiel/1')
  })

  test('Unentschieden zeigt das Remis-Bild', () => {
    renderModal([result({ outcome: 'draw', goalsFor: 25, goalsAgainst: 25 })])
    const card = screen.getByRole('button', { name: /^Unentschieden 25:25/ })
    expect(card).toHaveAttribute('data-outcome', 'draw')
    expect(card.querySelector('svg.ui-outcome-graphic')).not.toBeNull()
  })

  test('Weiter schließt', () => {
    const onClose = renderModal([result({})])
    fireEvent.click(screen.getByRole('button', { name: 'Weiter' }))
    expect(onClose).toHaveBeenCalled()
  })
})
