import { describe, test, expect, afterEach, vi } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'
import WartungsmodusPage from './WartungsmodusPage'

const mockGet = vi.fn()
const mockPost = vi.fn()
vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
const mockPut = vi.fn()
vi.mock('../../lib/api', () => ({
  api: {
    get: (...args: unknown[]) => mockGet(...args),
    post: (...args: unknown[]) => mockPost(...args),
    put: (...args: unknown[]) => mockPut(...args),
  },
}))

const ROTATION = { max_age_days: 365, warn_days: 7, history: 3, last: null }

// Die Seite lädt Wartungsmodus und Passwort-Rotation; die Mocks unten betreffen
// nur den Wartungsmodus, die Rotation antwortet immer mit ROTATION.
function routeGet(maintenance: (url: string) => Promise<unknown>) {
  mockGet.mockImplementation((url: string) =>
    url === '/admin/password-rotation' ? Promise.resolve({ data: ROTATION }) : maintenance(url))
}

afterEach(() => {
  cleanup()
  mockGet.mockReset()
  mockPost.mockReset()
})

describe('WartungsmodusPage', () => {
  test('rendert den Ist-Zustand aus der API', async () => {
    routeGet(() => Promise.resolve({
      data: { enabled: true, updated_at: '2026-07-05T10:00:00Z', updated_by_name: 'admin@example.org' },
    }))
    render(<WartungsmodusPage />)
    await waitFor(() => expect(screen.getByText(/Zustand:/i)).toBeTruthy())
    expect(screen.getByText(/Zustand: Ein/)).toBeTruthy()
    expect(screen.getByText(/admin@example\.org/)).toBeTruthy()
  })

  test('Toggle-Klick sendet POST mit invertiertem Wert und lädt neu', async () => {
    let enabled = false
    routeGet(() => Promise.resolve({ data: { enabled } }))
    mockPost.mockImplementation(() => { enabled = true; return Promise.resolve({ data: {} }) })

    render(<WartungsmodusPage />)
    const button = await screen.findByRole('button', { name: /Wartungsmodus/i })
    expect(button.textContent).toMatch(/einschalten/i)
    fireEvent.click(button)

    await waitFor(() => {
      expect(mockPost).toHaveBeenCalledWith('/admin/maintenance-mode', { enabled: true })
    })
    await waitFor(() => {
      expect(screen.getByText(/Zustand: Ein/)).toBeTruthy()
    })
  })

  test('Fehler beim Laden wird angezeigt', async () => {
    routeGet(() => Promise.reject(new Error('boom')))
    render(<WartungsmodusPage />)
    await waitFor(() =>
      expect(screen.getByText(/Zustand konnte nicht geladen werden/i)).toBeTruthy(),
    )
  })

  test('Passwort-Rotation: Auslösen erst nach Bestätigung, mit Kommentar und Frist', async () => {
    routeGet(() => Promise.resolve({ data: { enabled: false } }))
    mockPost.mockResolvedValue({ data: {} })
    render(<WartungsmodusPage />)

    fireEvent.change(await screen.findByLabelText(/Kommentar/), { target: { value: 'Vorsorge' } })
    fireEvent.click(screen.getByLabelText(/Sperre ab jetzt/))
    fireEvent.click(screen.getByRole('button', { name: 'Rotation auslösen' }))
    expect(mockPost).not.toHaveBeenCalledWith('/admin/password-rotation', expect.anything())
    expect(screen.getByText(/Betrifft/)).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Ja, für alle auslösen' }))
    await waitFor(() =>
      expect(mockPost).toHaveBeenCalledWith('/admin/password-rotation', { comment: 'Vorsorge', mode: 'lock' }),
    )
    expect(await screen.findByText('Rotation ausgelöst.')).toBeTruthy()
  })

  test('Passwort-Rotation: Fälligkeit und Puffer speichern', async () => {
    routeGet(() => Promise.resolve({ data: { enabled: false } }))
    mockPut.mockResolvedValue({ data: {} })
    render(<WartungsmodusPage />)

    const maxAge = await screen.findByLabelText(/Fällig nach/)
    expect((maxAge as HTMLInputElement).value).toBe('365')
    expect((screen.getByLabelText(/Vorwarnzeit/) as HTMLInputElement).value).toBe('7')
    const save = screen.getByRole('button', { name: 'Einstellungen speichern' }) as HTMLButtonElement
    expect(save.disabled).toBe(true) // unverändert

    fireEvent.change(maxAge, { target: { value: '180' } })
    fireEvent.change(screen.getByLabelText(/Vorwarnzeit/), { target: { value: '14' } })
    fireEvent.click(save)
    await waitFor(() =>
      expect(mockPut).toHaveBeenCalledWith('/admin/password-rotation/settings', { max_age_days: 180, warn_days: 14 }),
    )
  })

  test('Passwort-Rotation: „Sofort mit Puffer“ sendet mode warn und nennt die Folgen', async () => {
    routeGet(() => Promise.resolve({ data: { enabled: false } }))
    mockPost.mockResolvedValue({ data: {} })
    render(<WartungsmodusPage />)

    fireEvent.click(await screen.findByLabelText(/Sofort mit Puffer/))
    fireEvent.click(screen.getByRole('button', { name: 'Rotation auslösen' }))
    expect(screen.getByText(/bei der Anmeldung ändern, vorher geht nichts anderes/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Ja, für alle auslösen' }))
    await waitFor(() =>
      expect(mockPost).toHaveBeenCalledWith('/admin/password-rotation', { comment: '', mode: 'warn' }),
    )
  })
})
