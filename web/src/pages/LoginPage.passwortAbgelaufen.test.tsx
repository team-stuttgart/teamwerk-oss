import { describe, test, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { AxiosError, AxiosHeaders } from 'axios'
import LoginPage from './LoginPage'

// Passwort-Rotation „Sofort“ (lock): der Login antwortet mit
// 403 password_expired; die Seite verweist auf „Passwort vergessen" und zeigt
// den Kommentar einer manuellen Rotation.

const mockLogin = vi.fn()
vi.mock('../contexts/AuthContext', () => ({ useAuth: () => ({ login: mockLogin }) }))

function axiosError(status: number, data: unknown) {
  return new AxiosError('fail', String(status), undefined, undefined, {
    status, statusText: '', data, headers: {}, config: { headers: new AxiosHeaders() },
  })
}

function submit() {
  fireEvent.submit(screen.getByRole('button', { name: /Anmelden/ }).closest('form')!)
}

describe('LoginPage — abgelaufenes Passwort', () => {
  test('zeigt den Weg über „Passwort vergessen" und den Kommentar', async () => {
    mockLogin.mockRejectedValueOnce(axiosError(403, { error: 'password_expired', comment: 'Vorsorge nach Vorfall' }))
    render(<MemoryRouter><LoginPage /></MemoryRouter>)
    submit()

    expect(await screen.findByText(/Dein Zugang ist gesperrt/)).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Passwort vergessen' }).getAttribute('href')).toBe('/passwort-vergessen')
    // Begründung ausklappbar wie in der Hilfe: eingeklappt, Kommentar statt Standardtext.
    const details = screen.getByText('Warum?').closest('details')!
    expect(details.open).toBe(false)
    expect(details.textContent).toMatch(/Vorsorge nach Vorfall/)
    expect(details.textContent).not.toMatch(/falsche Hände/)
    expect(screen.queryByText(/Passwort ungültig/)).toBeNull()
  })

  test('ohne Kommentar steht die Standardbegründung im Ausklappbereich', async () => {
    mockLogin.mockRejectedValueOnce(axiosError(403, { error: 'password_expired', comment: '' }))
    render(<MemoryRouter><LoginPage /></MemoryRouter>)
    submit()

    const summary = await screen.findByText('Warum?')
    expect(summary.closest('details')!.textContent).toMatch(/unbemerkt in falsche Hände geraten/)
  })

  test('falsche Zugangsdaten bleiben die bekannte Meldung', async () => {
    mockLogin.mockRejectedValueOnce(axiosError(401, 'invalid credentials'))
    render(<MemoryRouter><LoginPage /></MemoryRouter>)
    submit()

    expect(await screen.findByText(/Passwort ungültig/)).toBeTruthy()
    expect(screen.queryByText(/Zugang ist gesperrt/)).toBeNull()
  })
})
