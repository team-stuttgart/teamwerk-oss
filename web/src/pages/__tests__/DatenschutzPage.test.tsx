import { describe, test, expect, vi, afterEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter, Routes, Route, Navigate } from 'react-router-dom'
import DatenschutzPage from '../DatenschutzPage'
import LoginPage from '../LoginPage'
import { AuthContext, type AuthCtx } from '../../contexts/AuthContext'

// Minimaler Ctx ohne eingeloggten User — simuliert öffentlichen Zugriff.
const anonymousCtx: AuthCtx = {
  user: null,
  loading: false,
  impersonating: null,
  mapsProvider: 'auto',
  setMapsProvider: () => {},
  capabilities: [],
  hasCapability: () => false,
  navRoutes: [],
  passwordChangeRecommended: false,
  dismissPasswordChangeHint: () => {},
  keepAlive: () => {},
  login: async () => {},
  logout: async () => {},
  startImpersonation: async () => {},
  stopImpersonation: async () => {},
}

function stubPrivacy(body: { markdown: string; configured: boolean } | null) {
  vi.stubGlobal('fetch', vi.fn(async () =>
    body
      ? new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
      : new Response('', { status: 500 }),
  ))
}

function renderPage() {
  render(
    <AuthContext.Provider value={anonymousCtx}>
      <MemoryRouter initialEntries={['/datenschutz']}>
        <DatenschutzPage />
      </MemoryRouter>
    </AuthContext.Provider>,
  )
}

describe('DatenschutzPage', () => {
  afterEach(() => vi.unstubAllGlobals())

  test('rendert auch ohne eingeloggten User (Public-Route)', () => {
    stubPrivacy({ markdown: '', configured: false })
    renderPage()
    expect(screen.getByRole('heading', { level: 1, name: /Datenschutzerklärung/i })).toBeInTheDocument()
  })

  test('zeigt den gepflegten Text der Instanz', async () => {
    stubPrivacy({ markdown: '## Verantwortlicher\n\nBeispielverein e. V.', configured: true })
    renderPage()
    expect(await screen.findByRole('heading', { name: 'Verantwortlicher' })).toBeInTheDocument()
    expect(screen.getByText('Beispielverein e. V.')).toBeInTheDocument()
    expect(fetch).toHaveBeenCalledWith('/api/privacy')
  })

  test('ungepflegt zeigt die Vorlage mit Hinweis', async () => {
    stubPrivacy({
      markdown: '> **Hinweis:** Diese Datenschutzerklärung ist eine Vorlage und wurde vom Verein noch nicht ausgefüllt.',
      configured: false,
    })
    renderPage()
    expect(await screen.findByText(/vom Verein noch nicht ausgefüllt/)).toBeInTheDocument()
  })

  test('Ladefehler zeigt eine Meldung statt einer leeren Seite', async () => {
    stubPrivacy(null)
    renderPage()
    expect(await screen.findByText(/konnte nicht geladen werden/)).toBeInTheDocument()
  })

  test('Route /datenschutz ist ohne Auth erreichbar (kein Redirect auf /login)', () => {
    stubPrivacy({ markdown: '', configured: false })
    // Simuliert Route-Konfig: /datenschutz ist Public, /login auch. Wir bestätigen,
    // dass auf /datenschutz die DatenschutzPage gerendert wird, nicht LoginPage.
    render(
      <AuthContext.Provider value={anonymousCtx}>
        <MemoryRouter initialEntries={['/datenschutz']}>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/datenschutz" element={<DatenschutzPage />} />
            <Route path="*" element={<Navigate to="/login" replace />} />
          </Routes>
        </MemoryRouter>
      </AuthContext.Provider>,
    )
    expect(screen.queryByRole('heading', { level: 1, name: /Datenschutzerklärung/i })).toBeInTheDocument()
    expect(screen.queryByText('Anmelden')).not.toBeInTheDocument()
  })
})
