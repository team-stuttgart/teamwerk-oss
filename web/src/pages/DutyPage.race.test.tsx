import { describe, test, expect, vi, beforeAll, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import DutyPage from './DutyPage'
import { PersonContactProvider } from '../contexts/PersonContactContext'

// Schnelles Umschalten von „Vergangene“: die Antwort des mittleren Abrufs kommt
// zuletzt und darf die Dienstbörse des jüngsten nicht überschreiben.

beforeAll(() => { Element.prototype.scrollIntoView = vi.fn() })

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn(), delete: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, email: 't@example.com', role: 'standard', clubFunctions: [] }, hasCapability: () => false }),
}))

function group(gameId: number, opponent: string) {
  return {
    game_id: gameId, team_ids: [1], team_names: ['Team A'], date: '2026-11-14', event_time: '10:00', opponent,
    event_type: 'heim', venue: 'Halle', label: null, past: false,
    slots: [{ id: gameId * 10, duty_type: 'Kasse', duty_type_id: 42, has_instruction: false, event_time: '10:00',
      hours_value: 1, slots_total: 2, vacancies: 1, claimed_by_me: false, assignees: [] }],
  }
}

describe('DutyPage — überholte Antworten', () => {
  const signals: AbortSignal[] = []
  beforeEach(() => {
    signals.length = 0
    let call = 0
    mockGet.mockReset()
    mockGet.mockImplementation((url: string, opts?: { signal?: AbortSignal }) => {
      if (url.startsWith('/duty-board')) {
        call++
        if (call === 2) {
          if (opts?.signal) signals.push(opts.signal)
          return new Promise(res => setTimeout(() => res({ data: [group(2, 'Langsam')] }), 300))
        }
        return Promise.resolve({ data: [group(call, call === 1 ? 'Erst' : 'Neu')] })
      }
      return Promise.resolve({ data: [] })
    })
  })

  test('die verspätete Antwort des mittleren Abrufs überschreibt die Börse nicht', async () => {
    render(<MemoryRouter initialEntries={['/dienste']}><PersonContactProvider><DutyPage /></PersonContactProvider></MemoryRouter>)
    await waitFor(() => expect(screen.getAllByText(/Erst/).length).toBeGreaterThan(0))
    await userEvent.click(screen.getByLabelText('Vergangene anzeigen'))
    await userEvent.click(screen.getByLabelText('Vergangene anzeigen'))
    await waitFor(() => expect(screen.getAllByText(/Neu/).length).toBeGreaterThan(0))
    await new Promise(r => setTimeout(r, 400))
    expect(screen.queryByText(/Langsam/)).toBeNull()
    expect(signals[0]?.aborted).toBe(true)
  })

  test('ein echter Ladefehler zeigt einen Hinweis statt einer stillen leeren Börse', async () => {
    mockGet.mockImplementation((url: string) =>
      url.startsWith('/duty-board') ? Promise.reject(new Error('500')) : Promise.resolve({ data: [] }))
    render(<MemoryRouter initialEntries={['/dienste']}><PersonContactProvider><DutyPage /></PersonContactProvider></MemoryRouter>)
    expect(await screen.findByText('Die Dienste konnten nicht geladen werden.')).toBeTruthy()
  })
})

