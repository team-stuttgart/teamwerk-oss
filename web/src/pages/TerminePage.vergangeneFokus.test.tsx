import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter, RouterProvider } from 'react-router-dom'
import TerminePage from './TerminePage'

// Aus /kalender geöffnet (`?focus=…`), danach „Vergangene": die Liste springt
// zur „heute"-Trennlinie, nicht an den Anfang.

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: { id: 1, email: 'test@example.com', role: 'standard', isParent: false },
    hasCapability: () => false,
  }),
}))

const day = (offset: number) => {
  const d = new Date()
  d.setDate(d.getDate() + offset)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const game = (id: number, date: string, opponent: string) => ({
  id, date: `${date}T00:00:00Z`, time: '14:15', opponent, event_type: 'heim',
  team_names: 'gD', venue: null, note: '', confirmed_count: 0, declined_count: 0, maybe_count: 0,
  am_i_participant: false,
})

function renderPage() {
  mockGet.mockImplementation((raw?: string) => {
    const url = raw ?? ''
    if (url.startsWith('/seasons/active')) return Promise.resolve({ data: { id: 7, name: 'S', start_date: day(-200), end_date: day(200) } })
    if (url.startsWith('/training-sessions')) return Promise.resolve({ data: [] })
    if (url.startsWith('/games/my')) {
      const past = url.includes(`from=${day(0)}`) ? [] : [game(1, day(-10), 'TSV Altdorf')]
      return Promise.resolve({ data: [...past, game(17, day(5), 'TSB Bergstadt')] })
    }
    return Promise.resolve({ data: [] })
  })
  const router = createMemoryRouter([{ path: '/termine', element: <TerminePage /> }], { initialEntries: ['/termine?focus=game-17'] })
  render(<RouterProvider router={router} />)
  return router
}

describe('TerminePage — Vergangene nach Kalendersprung', () => {
  const scrolled: Element[] = []
  beforeEach(() => {
    mockGet.mockReset()
    scrolled.length = 0
    Element.prototype.scrollIntoView = function (this: Element) { scrolled.push(this) }
  })
  afterEach(() => { delete (Element.prototype as { scrollIntoView?: unknown }).scrollIntoView })

  test('springt zur „heute"-Trennlinie, der Fokus bleibt in der URL', async () => {
    const user = userEvent.setup()
    const router = renderPage()
    await screen.findByText('Heim: TSB Bergstadt')
    await waitFor(() => expect(scrolled.some(el => el.id === 'termin-game-17')).toBe(true))

    await user.click(screen.getByLabelText('Vergangene anzeigen'))
    await screen.findByText('Heim: TSV Altdorf')

    await waitFor(() => expect(scrolled.some(el => el.id === 'today-divider')).toBe(true))
    expect(router.state.location.search).toContain('focus=game-17')
  })
})
