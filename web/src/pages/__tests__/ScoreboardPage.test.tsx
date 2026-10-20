import { beforeEach, describe, expect, test, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import ScoreboardPage from '../ScoreboardPage'
import { scoreboardState } from '../../test/scoreboardFixture'

const mockGet = vi.fn()
const mockPost = vi.fn()
const mockPut = vi.fn()
vi.mock('../../lib/api', () => ({
  api: { get: (...a: unknown[]) => mockGet(...a), post: (...a: unknown[]) => mockPost(...a), put: (...a: unknown[]) => mockPut(...a), delete: vi.fn() },
}))
vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const renderPage = (search = '') => render(
  <MemoryRouter initialEntries={[`/termine/spiel/7/tafel${search}`]}>
    <Routes><Route path="/termine/spiel/:id/tafel" element={<ScoreboardPage />} /></Routes>
  </MemoryRouter>,
)

beforeEach(() => {
  mockGet.mockReset(); mockPost.mockReset(); mockPut.mockReset()
  mockGet.mockResolvedValue({ data: scoreboardState() })
})

describe('ScoreboardPage', () => {
  test('zeigt Abschnitt, Uhr und beide Mannschaften mit allen Tasten', async () => {
    renderPage()
    expect(await screen.findByLabelText('Spielzeit')).toHaveTextContent('12:34')
    expect(screen.getByText(/Drittel 1 \(1 von 3\) · Ende 20:00/)).toBeInTheDocument()
    expect(screen.getByLabelText('Stand Herren 1')).toHaveTextContent('2')
    for (const label of ['Tor', 'Gelb', '2 min', 'Rot', 'Blau', 'Timeout']) {
      expect(screen.getAllByRole('button', { name: new RegExp(label) })).toHaveLength(2)
    }
    expect(screen.getAllByRole('button', { name: '7m getroffen' })).toHaveLength(2)
    expect(screen.getAllByRole('button', { name: '7m nicht getroffen' })).toHaveLength(2)
  })

  test('Tor und 7m schicken Seite, Art und Uhrzeit', async () => {
    mockPost.mockResolvedValue({ data: scoreboardState() })
    renderPage()
    await screen.findByLabelText('Spielzeit')
    const away = document.querySelector('[data-side="away"]') as HTMLElement
    fireEvent.click(away.querySelector('button[aria-label="7m nicht getroffen"]')!)
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith(
      '/games/7/scoreboard/events', { side: 'away', kind: 'seven_m_miss', clock_sec: 754 }))

    const home = document.querySelector('[data-side="home"]') as HTMLElement
    fireEvent.click(Array.from(home.querySelectorAll('button')).find(b => b.textContent?.includes('Tor'))!)
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith(
      '/games/7/scoreboard/events', { side: 'home', kind: 'goal', clock_sec: 754 }))
  })

  test('Start/Stopp wechseln je nach Uhr, Abschnitt weiter ruft die Uhr-Route', async () => {
    mockPost.mockResolvedValue({ data: scoreboardState({ clock_running: true, clock_started_at: new Date().toISOString() }) })
    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: /Start/ }))
    expect(await screen.findByRole('button', { name: /Stopp/ })).toBeInTheDocument()
    expect(mockPost).toHaveBeenCalledWith('/games/7/scoreboard/clock', { action: 'start', clock_sec: 754 })

    fireEvent.click(screen.getByRole('button', { name: 'Abschnitt' }))
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith('/games/7/scoreboard/clock', { action: 'next', clock_sec: undefined }))
  })

  test('ein anderer Bediener: Hinweis mit Übernehmen, danach hält die Sperre der Nutzer', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({
      can_take_over: true,
      operator: { user_id: 9, name: 'Erika Beispiel', mine: false, active: true },
    }) })
    mockPost.mockResolvedValue({ data: scoreboardState() })
    renderPage()
    expect(await screen.findByText(/Erika Beispiel bedient die Tafel/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Übernehmen' }))
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith('/games/7/scoreboard/claim'))
    await waitFor(() => expect(screen.queryByText(/Erika Beispiel bedient/)).toBeNull())
  })

  test('409 operator_busy zeigt die Meldung', async () => {
    mockPost.mockRejectedValue(Object.assign(new Error('x'), {
      isAxiosError: true, response: { status: 409, data: { error: 'operator_busy' } },
    }))
    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: /Start/ }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Ein anderer Zeitnehmer bedient die Tafel gerade')
  })

  test('Lesen ohne Bedienrecht: Stand ja, Tasten nein', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ can_operate: false }) })
    renderPage()
    expect(await screen.findByLabelText('Stand Herren 1')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Start/ })).toBeNull()
    expect(screen.queryByRole('button', { name: '7m getroffen' })).toBeNull()
  })

  test('abgeschlossen: keine Tasten, Stempel „Abgeschlossen“', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ closed: true }) })
    renderPage()
    expect(await screen.findByText('Abgeschlossen')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Start/ })).toBeNull()
  })

  test('ohne Tafel führt „Abschnitte einstellen“ ins Konfig-Blatt und legt sie an', async () => {
    mockGet.mockResolvedValue({ data: scoreboardState({ exists: false, periods: [], events: [], current_period_id: null }) })
    mockPut.mockResolvedValue({ data: scoreboardState() })
    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'Abschnitte einstellen' }))
    expect(await screen.findByRole('dialog')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(mockPut).toHaveBeenCalled())
    const body = mockPut.mock.calls[0][1]
    expect(body.periods).toHaveLength(3) // Vorlage „3 Drittel“ ist vorgewählt
    expect(body.home_name).toBe('Herren 1')
  })
})
