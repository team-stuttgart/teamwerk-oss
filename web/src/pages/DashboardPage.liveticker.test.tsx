import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, act } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import DashboardPage from './DashboardPage'

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn(), delete: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../hooks/useChatEvents', () => ({ useChatEvents: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: { id: 1, email: 'test@example.com', role: 'standard', clubFunctions: [] },
    hasCapability: () => false,
  }),
}))

const base = { currentSeason: null, meineTermine: [], carpoolingConfirmed: [], carpoolingOpenGroups: [], events: [] }

const LIVE = [
  { id: 7, title: 'Team Stuttgart – HSG Konstanz', teamName: 'mA-RL', isHome: true, time: '15:30', url: 'https://example.org/liveticker?token=abc' },
  { id: 8, title: 'SG Weinstadt – Team Stuttgart 2', teamName: 'mB-OL-3', isHome: false, time: '14:00', url: 'https://example.org/liveticker?token=def' },
]

function mockDashboard(extra: Record<string, unknown>) {
  mockGet.mockImplementation((url: string) => {
    if (url.startsWith('/dashboard')) return Promise.resolve({ data: { ...base, ...extra } })
    return Promise.resolve({ data: [] })
  })
}

describe('DashboardPage — Karte Live-Ticker', () => {
  beforeEach(() => { mockGet.mockReset() })

  test('zeigt laufende Spiele mit Link auf die Homepage in neuem Tab', async () => {
    mockDashboard({ liveGames: LIVE })
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    const link = (await screen.findByText('Team Stuttgart – HSG Konstanz')).closest('a')
    expect(link).toHaveAttribute('href', 'https://example.org/liveticker?token=abc')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', expect.stringContaining('noopener'))
    expect(screen.getByText('Heimspiel · Anwurf 15:30')).toBeInTheDocument()
    expect(screen.getByText('Auswärts · Anwurf 14:00')).toBeInTheDocument()
    expect(screen.getAllByText('LIVE')).toHaveLength(2)
  })

  test('steht über „Ereignisse" und trägt die Zahl der laufenden Spiele', async () => {
    mockDashboard({ liveGames: LIVE })
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    const live = await screen.findByRole('button', { name: /Live-Ticker/ })
    const ereignisse = screen.getByRole('button', { name: /Ereignisse/ })
    expect(live).toHaveTextContent('2')
    expect(live.compareDocumentPosition(ereignisse) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  test('ist ausklappbar', async () => {
    mockDashboard({ liveGames: LIVE })
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    const head = await screen.findByRole('button', { name: /Live-Ticker/ })
    expect(head).toHaveAttribute('aria-expanded', 'true')
    fireEvent.click(head)
    expect(head).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText('Team Stuttgart – HSG Konstanz')).not.toBeInTheDocument()
  })

  test('steht ohne laufendes Spiel da und sagt, dass keines läuft', async () => {
    mockDashboard({ liveTicker: true, liveGames: [] })
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    const head = await screen.findByRole('button', { name: /Live-Ticker/ })
    expect(head).not.toHaveTextContent(/\d/)
    expect(screen.getByText('Gerade läuft kein Spiel deiner Mannschaften.')).toBeInTheDocument()
    expect(screen.queryByText('LIVE')).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /Live-Ticker/ })).not.toBeInTheDocument()
  })

  test.each([
    ['ohne Vereins-Homepage', { liveTicker: false, liveGames: [] }],
    ['von einem älteren Server ohne liveTicker', {}],
  ])('fehlt die Karte %s', async (_name, extra) => {
    mockDashboard(extra)
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    await screen.findByRole('button', { name: /Ereignisse/ })
    expect(screen.queryByRole('button', { name: /Live-Ticker/ })).not.toBeInTheDocument()
  })

  describe('Minuten-Takt', () => {
    const dashboardCalls = () => mockGet.mock.calls.filter(c => String(c[0]).startsWith('/dashboard')).length

    beforeEach(() => { vi.useFakeTimers({ shouldAdvanceTime: true }) })
    afterEach(() => { vi.useRealTimers() })

    test('lädt jede Minute still nach: Spiel beginnt, Spiel endet', async () => {
      mockDashboard({ liveTicker: true, liveGames: [] })
      render(<MemoryRouter><DashboardPage /></MemoryRouter>)
      await screen.findByText('Gerade läuft kein Spiel deiner Mannschaften.')
      const before = dashboardCalls()

      mockDashboard({ liveTicker: true, liveGames: LIVE })
      await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })

      expect(dashboardCalls()).toBe(before + 1)
      expect(await screen.findByText('Team Stuttgart – HSG Konstanz')).toBeInTheDocument()
      expect(screen.queryByText('Gerade läuft kein Spiel deiner Mannschaften.')).not.toBeInTheDocument()
      // still: das Dashboard springt nicht in den Ladezustand zurück
      expect(screen.queryByText('Dashboard konnte nicht geladen werden.')).not.toBeInTheDocument()

      // Abpfiff erkannt (Ergebnis-Meldung): der Link verschwindet, die Karte bleibt.
      mockDashboard({ liveTicker: true, liveGames: [] })
      await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })
      expect(await screen.findByText('Gerade läuft kein Spiel deiner Mannschaften.')).toBeInTheDocument()
      expect(screen.queryByText('Team Stuttgart – HSG Konstanz')).not.toBeInTheDocument()
      expect(screen.getByRole('button', { name: /Live-Ticker/ })).toBeInTheDocument()
    })

    test('lädt nicht nach, solange die Seite verborgen ist', async () => {
      mockDashboard({ liveGames: [] })
      render(<MemoryRouter><DashboardPage /></MemoryRouter>)
      await screen.findByRole('button', { name: /Ereignisse/ })
      const before = dashboardCalls()

      const vis = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden')
      await act(async () => { await vi.advanceTimersByTimeAsync(180_000) })
      expect(dashboardCalls()).toBe(before)
      vis.mockRestore()
    })
  })
})
