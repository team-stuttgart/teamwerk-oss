import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import TerminePage from './TerminePage'

// Schnelles Umschalten von „Vergangene“: die Antwort des mittleren Abrufs kommt
// zuletzt und darf die Liste des jüngsten nicht überschreiben (useLatestRequest).

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, email: 't@example.com', role: 'standard', isParent: false }, hasCapability: () => false }),
}))

function session(id: number, teamName: string) {
  return {
    id, series_id: null, title: '', date: '2026-11-01', start_time: '18:00', end_time: '20:00', venue: null, note: '',
    status: 'active', cancel_reason: '', team_id: 1, team_name: teamName, confirmed_count: 0, declined_count: 0,
    maybe_count: 0, my_rsvp: null, am_i_participant: false, rsvp_default_players: 'none',
    rsvp_default_extended: 'none', rsvp_require_reason: 1,
  }
}

describe('TerminePage — überholte Antworten', () => {
  const signals: AbortSignal[] = []
  beforeEach(() => {
    signals.length = 0
    let call = 0
    mockGet.mockReset()
    mockGet.mockImplementation((url: string, opts?: { signal?: AbortSignal }) => {
      if (url.startsWith('/seasons/active')) return Promise.resolve({ data: { start_date: '2026-08-01', end_date: '2027-06-30' } })
      if (url.startsWith('/training-sessions')) {
        call++
        if (call === 2) {
          if (opts?.signal) signals.push(opts.signal)
          return new Promise(res => setTimeout(() => res({ data: { items: [session(2, 'Langsam')], total: 1 } }), 300))
        }
        return Promise.resolve({ data: { items: [session(call, call === 1 ? 'Erst' : 'Neu')], total: 1 } })
      }
      return Promise.resolve({ data: [] })
    })
  })

  test('die verspätete Antwort des mittleren Abrufs überschreibt die Liste nicht', async () => {
    render(<MemoryRouter initialEntries={['/termine']}><TerminePage /></MemoryRouter>)
    await waitFor(() => expect(screen.getAllByText(/Erst/).length).toBeGreaterThan(0))
    await userEvent.click(screen.getByLabelText('Vergangene anzeigen')) // Abruf 2: langsam
    await userEvent.click(screen.getByLabelText('Vergangene anzeigen')) // Abruf 3: schnell
    await waitFor(() => expect(screen.getAllByText(/Neu/).length).toBeGreaterThan(0))
    await new Promise(r => setTimeout(r, 400))
    expect(screen.queryByText(/Langsam/)).toBeNull()
    expect(screen.getAllByText(/Neu/).length).toBeGreaterThan(0)
    expect(signals[0]?.aborted).toBe(true)
  })

  test('ein echter Ladefehler zeigt einen Hinweis statt einer stillen leeren Liste', async () => {
    mockGet.mockImplementation((url: string) => {
      if (url.startsWith('/seasons/active')) return Promise.resolve({ data: { start_date: '2026-08-01', end_date: '2027-06-30' } })
      if (url.startsWith('/games/my')) return Promise.reject(new Error('400 date_range_too_large'))
      if (url.startsWith('/training-sessions')) return Promise.resolve({ data: { items: [], total: 0 } })
      return Promise.resolve({ data: [] })
    })
    render(<MemoryRouter initialEntries={['/termine']}><TerminePage /></MemoryRouter>)
    expect(await screen.findByText('Die Termine konnten nicht geladen werden.')).toBeTruthy()
  })

  test('fallen die Spiele aus, bleiben die Trainings sichtbar', async () => {
    mockGet.mockImplementation((url: string) => {
      if (url.startsWith('/seasons/active')) return Promise.resolve({ data: { start_date: '2026-08-01', end_date: '2027-06-30' } })
      if (url.startsWith('/games/my')) return Promise.reject(new Error('500'))
      if (url.startsWith('/training-sessions')) return Promise.resolve({ data: { items: [session(9, 'Bleibt')], total: 1 } })
      return Promise.resolve({ data: [] })
    })
    render(<MemoryRouter initialEntries={['/termine']}><TerminePage /></MemoryRouter>)
    expect(await screen.findByText('Die Termine konnten nicht geladen werden.')).toBeTruthy()
    expect(screen.getAllByText(/Bleibt/).length).toBeGreaterThan(0)
  })
})

