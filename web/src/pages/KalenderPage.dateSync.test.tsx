import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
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

// Mock minimal API responses
function seedEmptyData() {
  mockGet.mockImplementation((url: string) => {
    if (url.includes('/games')) return Promise.resolve({ data: [] })
    if (url.includes('/training-sessions')) return Promise.resolve({ data: [] })
    if (url.includes('/training-series')) return Promise.resolve({ data: [] })
    if (url.includes('/absences')) return Promise.resolve({ data: [] })
    if (url.includes('/teams')) return Promise.resolve({ data: [] })
    if (url.includes('/teams/names')) return Promise.resolve({ data: [] })
    if (url.includes('/seasons')) return Promise.resolve({ data: [] })
    if (url.includes('/venues')) return Promise.resolve({ data: [] })
    if (url.includes('/duty-templates')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: [] })
  })
}

function renderKalender(initialEntry: string = '/kalender') {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <KalenderPage />
    </MemoryRouter>,
  )
}

// Der Kalender startet ohne ?date in der aktuellen Woche — die Erwartungen
// unten sind damit an die Wanduhr gebunden. Nur `Date` wird gefälscht, damit
// Timer, waitFor und userEvent weiter auf echten Timern laufen.
const NOW = new Date(2026, 7, 15, 10, 0, 0) // Sa 15.08.2026 → KW 33 (10.–16.08.)

function LocationProbe() {
  const loc = useLocation()
  return <div data-testid="loc">{loc.search}</div>
}

describe('KalenderPage — Woche und URL (kalender-date-param)', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(NOW)
    vi.clearAllMocks()
    seedEmptyData()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  test('zeigt beim ersten Öffnen die aktuelle Woche', async () => {
    renderKalender()
    await waitFor(() => expect(screen.getByText(/KW 33 · 10\.–16\. Aug/)).toBeTruthy())
  })

  test('nächste Woche', async () => {
    renderKalender('/kalender')
    await waitFor(() => screen.getByText(/KW 33/))
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await waitFor(() => expect(screen.getByText(/KW 34 · 17\.–23\. Aug/)).toBeTruthy())
  })

  test('vorige Woche', async () => {
    renderKalender('/kalender')
    await waitFor(() => screen.getByText(/KW 33/))
    await userEvent.click(screen.getByLabelText('Vorherige Woche'))
    await waitFor(() => expect(screen.getByText(/KW 32 · 3\.–9\. Aug/)).toBeTruthy())
  })

  test('über den Jahreswechsel zurück', async () => {
    renderKalender('/kalender?date=2026-01-07')
    await waitFor(() => screen.getByText(/KW 2 · 5\.–11\. Jan/))
    await userEvent.click(screen.getByLabelText('Vorherige Woche'))
    await waitFor(() => expect(screen.getByText(/KW 1 · 29\. Dez/)).toBeTruthy())
  })

  test('über den Jahreswechsel vor', async () => {
    renderKalender('/kalender?date=2026-12-30')
    await waitFor(() => screen.getByText(/KW 53 · 28\. Dez/))
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await waitFor(() => expect(screen.getByText(/KW 1 · 4\.–10\. Jan/)).toBeTruthy())
  })

  test('„Heute“ springt in die aktuelle Woche', async () => {
    renderKalender('/kalender?date=2025-06-01')
    await waitFor(() => screen.getByText(/KW 22/))
    await userEvent.click(screen.getByRole('button', { name: /Heute/ }))
    await waitFor(() => expect(screen.getByText(/KW 33/)).toBeTruthy())
  })

  test('?date= wählt die Woche, die das Datum enthält', async () => {
    renderKalender('/kalender?date=2026-10-21')
    await waitFor(() => expect(screen.getByText(/KW 43 · 19\.–25\. Okt/)).toBeTruthy())
  })

  test('ungültiges ?date= fällt auf die aktuelle Woche zurück', async () => {
    renderKalender('/kalender?date=foobar')
    await waitFor(() => expect(screen.getByText(/KW 33/)).toBeTruthy())
  })

  test('Wochenwechsel schreibt den Montag in die URL und lädt die Woche', async () => {
    render(
      <MemoryRouter initialEntries={['/kalender?date=2026-10-21']}>
        <KalenderPage />
        <LocationProbe />
      </MemoryRouter>,
    )
    await waitFor(() => screen.getByText(/KW 43/))
    expect(mockGet).toHaveBeenCalledWith('/games?from=2026-10-19&to=2026-10-25', expect.anything())
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await userEvent.click(screen.getByLabelText('Nächste Woche'))
    await waitFor(() => expect(screen.getByText(/KW 45/)).toBeTruthy())
    expect(screen.getByTestId('loc').textContent).toContain('date=2026-11-02')
    expect(mockGet).toHaveBeenCalledWith('/games?from=2026-11-02&to=2026-11-08', expect.anything())
  })
})
