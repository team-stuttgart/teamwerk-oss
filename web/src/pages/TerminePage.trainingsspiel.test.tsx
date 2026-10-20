import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import TerminePage from './TerminePage'

// trainingsspiel-scoreboard: Stempel „Trainingsspiel“ auf der Spiel-Karte.

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: { id: 1, email: 'test@example.com', role: 'standard', isParent: false },
    hasCapability: () => false,
  }),
}))

const SEASON = { id: 7, name: '2026/27', start_date: '2026-05-01', end_date: '2027-06-30' }

const training = {
  id: 42, series_id: null, title: 'Training', date: '2026-10-14', start_time: '18:00', end_time: '20:00',
  venue: null, note: '', status: 'active', cancel_reason: '', team_id: 1, team_name: 'Team A',
  confirmed_count: 0, declined_count: 0, maybe_count: 0, my_rsvp: null, am_i_participant: false,
  rsvp_default_players: 'none', rsvp_default_extended: 'none', rsvp_require_reason: 0,
}
const game = {
  is_training: false,
  id: 17, date: '2026-10-11T00:00:00Z', time: '14:15', opponent: 'TSB Bergstadt', event_type: 'heim',
  team_names: 'gD', venue: null, note: '', confirmed_count: 0, declined_count: 0, maybe_count: 0,
  am_i_participant: false,
}

function renderPage(games: unknown[]) {
  mockGet.mockImplementation((raw?: string) => {
    const url = raw ?? ''
    if (url.startsWith('/seasons/active')) return Promise.resolve({ data: SEASON })
    if (url.startsWith('/training-sessions')) return Promise.resolve({ data: [training] })
    if (url.startsWith('/games/my')) return Promise.resolve({ data: games })
    return Promise.resolve({ data: [] })
  })
  const router = createMemoryRouter(
    [
      { path: '/termine', element: <TerminePage /> },
      { path: '/kalender', element: <div data-testid="kalender" /> },
      { path: '/termine/*', element: <div data-testid="detail" /> },
    ],
    { initialEntries: ['/termine'] },
  )
  render(<RouterProvider router={router} />)
  return router
}

describe('TerminePage — Trainingsspiel-Stempel', () => {
  beforeEach(() => mockGet.mockReset())

  test('Trainingsspiel trägt den Stempel, ein Verbandsspiel nicht', async () => {
    renderPage([
      { ...game, id: 17, is_training: true, opponent: 'Auswahl A-Jugend' },
      { ...game, id: 18, opponent: 'TSB Bergstadt' },
    ])
    await screen.findByText('Heim: Auswahl A-Jugend')
    const training = document.getElementById('termin-game-17')!
    const regular = document.getElementById('termin-game-18')!
    expect(training.textContent).toContain('Trainingsspiel')
    expect(regular.textContent).not.toContain('Trainingsspiel')
  })
})
