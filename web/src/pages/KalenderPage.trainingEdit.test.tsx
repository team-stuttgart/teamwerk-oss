import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import KalenderPage from './KalenderPage'

// Der Bearbeiten-Stift eines Trainings hängt an manage_trainings (training: write),
// nicht an manage_games: der reine Vorstand hat manage_games, aber nur
// training: read und bekam beim Speichern ein 403 ("Speichern fehlgeschlagen.").

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn(), put: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../hooks/useCompactHeader', () => ({ useCompactHeader: () => false }))

let caps: string[] = []
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: { id: 1, email: 'test@example.com', role: 'standard', isParent: false, clubFunctions: [] },
    hasCapability: (c: string) => caps.includes(c),
    logout: vi.fn(),
  }),
}))

const training = {
  id: 42, title: 'Athletik', date: '2026-10-14', start_time: '18:00', end_time: '20:00', status: 'active',
  confirmed_count: 0, declined_count: 0, maybe_count: 0, my_rsvp: null, team_id: 5, kader_id: 3,
  season_id: 7, note: '', team_name: 'gD',
}

const game = {
  id: 17, date: '2026-10-14T00:00:00Z', time: '14:15', opponent: 'TSB Bergstadt', event_type: 'auswärts',
  teams: [{ id: 5, name: 'gD' }], slot_count: 0, filled_count: 0, total_count: 0,
  confirmed_count: 0, declined_count: 0, maybe_count: 0, note: '',
}

function seed() {
  mockGet.mockImplementation((raw?: string) => {
    const url = raw ?? ''
    if (url.startsWith('/games')) return Promise.resolve({ data: { items: [game], total: 1 } })
    if (url.startsWith('/training-sessions')) return Promise.resolve({ data: { items: [training], total: 1 } })
    return Promise.resolve({ data: [] })
  })
}

function renderAt(entry: string) {
  const router = createMemoryRouter([{ path: '/kalender', element: <KalenderPage /> }], { initialEntries: [entry] })
  render(<RouterProvider router={router} />)
}

describe('KalenderPage — Bearbeiten im Termin-Dialog', () => {
  beforeEach(() => { mockGet.mockReset(); seed() })

  test('Vorstand (manage_games ohne manage_trainings) sieht beim Training keinen Bearbeiten-Stift', async () => {
    caps = ['manage_games']
    renderAt('/kalender?date=2026-10-14&focus=training-42')
    await screen.findByRole('dialog')
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).toBeNull()
  })

  test('Vorstand bearbeitet weiterhin Spiele', async () => {
    caps = ['manage_games']
    renderAt('/kalender?date=2026-10-14&focus=game-17')
    await screen.findByRole('dialog')
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).not.toBeNull()
  })

  test('mit manage_trainings erscheint der Bearbeiten-Stift beim Training', async () => {
    caps = ['manage_games', 'manage_trainings']
    renderAt('/kalender?date=2026-10-14&focus=training-42')
    await screen.findByRole('dialog')
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).not.toBeNull()
  })
})
