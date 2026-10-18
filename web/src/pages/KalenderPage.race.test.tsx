import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import KalenderPage from './KalenderPage'

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../hooks/useCompactHeader', () => ({ useCompactHeader: () => false }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: { id: 1, email: 'test@example.com', role: 'standard', isParent: false, clubFunctions: [] },
    hasCapability: () => false,
    logout: vi.fn(),
  }),
}))
vi.mock('../lib/useEscapeKey', () => ({ useEscapeKey: vi.fn() }))

function game(id: number, date: string, opponent: string) {
  return {
    id, date, time: '18:00', opponent, event_type: 'heim', teams: [],
    slot_count: 0, filled_count: 0, total_count: 0, confirmed_count: 0, declined_count: 0, maybe_count: 0,
  }
}

describe('KalenderPage — schneller Wochenwechsel (Wettlauf der Antworten)', () => {
  const signals: AbortSignal[] = []

  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 9, 14, 10, 0, 0))
    signals.length = 0
    mockGet.mockReset()
    mockGet.mockImplementation((url: string, opts?: { signal?: AbortSignal }) => {
      if (url.startsWith('/games?from=2026-10-19')) {
        if (opts?.signal) signals.push(opts.signal)
        // Antwort der Zwischenwoche kommt erst, nachdem schon weitergeschaltet wurde.
        return new Promise(res => setTimeout(() => res({ data: { items: [game(1, '2026-10-20', 'Langsam')], total: 1 } }), 300))
      }
      if (url.startsWith('/games?from=2026-10-26')) {
        return Promise.resolve({ data: { items: [game(2, '2026-10-27', 'Schnell')], total: 1 } })
      }
      if (url.startsWith('/games') || url.startsWith('/training-sessions')) return Promise.resolve({ data: { items: [], total: 0 } })
      return Promise.resolve({ data: [] })
    })
  })

  afterEach(() => vi.useRealTimers())

  test('eine verspätete Antwort der vorigen Woche überschreibt die angezeigte nicht', async () => {
    render(<MemoryRouter initialEntries={['/kalender?date=2026-10-14']}><KalenderPage /></MemoryRouter>)
    await waitFor(() => screen.getByText(/KW 42/))
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await waitFor(() => screen.getByText(/KW 44/))
    await waitFor(() => expect(document.getElementById('kalender-game-2')).not.toBeNull())
    // Nach Ablauf der langsamen Antwort steht weiter die angezeigte Woche da.
    await new Promise(r => setTimeout(r, 400))
    expect(document.getElementById('kalender-game-2')).not.toBeNull()
    expect(document.getElementById('kalender-game-1')).toBeNull()
    expect(signals).toHaveLength(1)
    expect(signals[0].aborted).toBe(true)
  })
})
