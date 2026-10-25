import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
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

  test.each([
    ['ohne laufendes Spiel', { liveGames: [] }],
    ['von einem älteren Server ohne liveGames', {}],
  ])('fehlt die Karte %s', async (_name, extra) => {
    mockDashboard(extra)
    render(<MemoryRouter><DashboardPage /></MemoryRouter>)

    await screen.findByRole('button', { name: /Ereignisse/ })
    expect(screen.queryByRole('button', { name: /Live-Ticker/ })).not.toBeInTheDocument()
  })
})
