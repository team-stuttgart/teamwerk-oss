import { beforeEach, describe, expect, test, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import ScoreboardPanel from '../ScoreboardPanel'
import { scoreboardState } from '../../test/scoreboardFixture'

const mockGet = vi.fn()
vi.mock('../../lib/api', () => ({ api: { get: (...a: unknown[]) => mockGet(...a), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }))
vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const renderPanel = () => render(<MemoryRouter><ScoreboardPanel gameId={7} /></MemoryRouter>)

beforeEach(() => mockGet.mockReset())

describe('ScoreboardPanel', () => {
  test('Lesesicht: Stand, Abschnitte und Verlauf, ohne Bedienknöpfe', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ can_operate: false, operator: { user_id: 5, name: 'Max Mustermann', mine: false, active: true } }) })
    renderPanel()
    expect(await screen.findByLabelText('Spielstand')).toHaveTextContent('2 : 1')
    expect(screen.getByText('Drittel 1 · 20 min')).toBeInTheDocument()
    expect(screen.getByText(/Zeitnehmer: Max Mustermann/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Tafel öffnen/ })).toBeNull()
    expect(screen.queryByRole('button', { name: /Abschnitte ändern/ })).toBeNull()
  })

  test('der Zeitnehmer sieht „Tafel öffnen“ und „Abschnitte ändern“', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState() })
    renderPanel()
    expect(await screen.findByRole('button', { name: /Tafel öffnen/ })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Abschnitte ändern/ })).toBeInTheDocument()
  })

  test('abgeschlossen: Stempel statt Bedienung, Endstand bleibt sichtbar', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ closed: true }) })
    renderPanel()
    expect(await screen.findByText('Abgeschlossen')).toBeInTheDocument()
    expect(screen.getByLabelText('Spielstand')).toHaveTextContent('2 : 1')
    expect(screen.queryByRole('button', { name: /Tafel öffnen/ })).toBeNull()
  })

  test('der Verlauf zeigt den Stand nach jedem Tor und lässt Zurückgenommenes weg', async () => {
    const s = scoreboardState()
    s.events[2] = { ...s.events[2], undone: true }
    mockGet.mockResolvedValue({ data: s })
    renderPanel()
    await screen.findByLabelText('Spielstand')
    expect(screen.getByText('1 : 0')).toBeInTheDocument()
    expect(screen.getByText('1 : 1')).toBeInTheDocument()
    // „2 : 1“ steht nur im Spielstand und in der Abschnittszeile, nicht im Verlauf.
    expect(screen.getAllByText('2 : 1')).toHaveLength(2)
  })

  test('ohne Tafel: Einrichten nur für Berechtigte, sonst keine Karte', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ exists: false, periods: [], events: [] }) })
    const { unmount } = renderPanel()
    expect(await screen.findByRole('button', { name: /Anzeigetafel einrichten/ })).toBeInTheDocument()
    unmount()

    mockGet.mockResolvedValue({ data: scoreboardState({ exists: false, can_operate: false, periods: [], events: [] }) })
    const { container } = renderPanel()
    await vi.waitFor(() => expect(mockGet).toHaveBeenCalledTimes(2))
    expect(container.textContent).toBe('')
  })
})
