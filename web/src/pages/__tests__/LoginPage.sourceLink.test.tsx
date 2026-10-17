/**
 * AGPL-3.0 §13: Die Login-Seite verlinkt den Quellcode der Instanz
 * (SOURCE_URL, ausgeliefert über GET /api/instance).
 *
 * Quelle: openspec/changes/opensource-4-contribution-infra/specs/contribution-infrastructure/spec.md
 */
import { describe, test, expect, vi, afterEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import LoginPage from '../LoginPage'
import { AuthContext, type AuthCtx } from '../../contexts/AuthContext'
import { __resetInstanceForTests } from '../../lib/instance'

const anonymousCtx = {
  user: null, loading: false, impersonating: null, mapsProvider: 'auto', setMapsProvider: () => {},
  capabilities: [], hasCapability: () => false, navRoutes: [], passwordChangeRecommended: false,
  dismissPasswordChangeHint: () => {}, keepAlive: () => {}, login: async () => {}, logout: async () => {},
  startImpersonation: async () => {}, stopImpersonation: async () => {},
} as AuthCtx

function renderLogin() {
  render(
    <AuthContext.Provider value={anonymousCtx}>
      <MemoryRouter><LoginPage /></MemoryRouter>
    </AuthContext.Provider>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
  __resetInstanceForTests()
})

describe('LoginPage — Quellcode-Link (AGPL §13)', () => {
  test('verlinkt die konfigurierte Quellcode-Adresse', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
      name: 'SV Musterstadt', source_url: 'https://git.example.org/teamwerk',
    }), { status: 200 })))
    renderLogin()
    // Name steht in Seitenleiste und Mobil-Kopf: erst nach der Antwort sichtbar.
    expect(await screen.findAllByText('SV Musterstadt')).toHaveLength(2)
    expect(screen.getByRole('link', { name: /Quellcode/ })).toHaveAttribute('href', 'https://git.example.org/teamwerk')
  })

  test('ohne Antwort verweist er auf das öffentliche Repository', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})))
    renderLogin()
    expect(screen.getByRole('link', { name: /Quellcode/ }).getAttribute('href')).toMatch(/^https:\/\/github\.com\//)
  })
})
