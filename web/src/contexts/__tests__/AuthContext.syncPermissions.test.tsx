import { describe, test, expect, vi } from 'vitest'
import { useEffect } from 'react'
import { act, render, screen } from '@testing-library/react'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import { AuthProvider, useAuth } from '../AuthContext'
import { setupApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function token(payload: Record<string, unknown>): string {
  return `h.${btoa(JSON.stringify(payload))}.s`
}

let sync: (() => Promise<void>) | undefined

function Probe() {
  const { capabilities, navRoutes, syncPermissions, user } = useAuth()
  useEffect(() => { sync = syncPermissions }, [syncPermissions])
  return (
    <div>
      <p data-testid="caps">{capabilities.join(',')}</p>
      <p data-testid="nav">{navRoutes.join(',')}</p>
      <p data-testid="fns">{user?.clubFunctions.join(',')}</p>
    </div>
  )
}

// TestSyncPermissions: auf permissions-changed holt das Frontend ein neues
// Token und lädt Capabilities und Navigation aus GET /api/me neu
// (vereinsfunktionen-rechte, Task 5.3).
describe('AuthProvider — syncPermissions', () => {
  test('neues Token, dann neue Capabilities und Navigation', async () => {
    const auth = new MockAdapter(axios)
    let refreshes = 0
    auth.onPost('/api/auth/refresh').reply(() => {
      refreshes++
      const fns = refreshes === 1 ? ['spieler'] : ['spieler', 'jugendleitung']
      return [200, { access_token: token({ uid: 7, email: 'x@test.local', role: 'standard', fk: fns }) }]
    })
    const api = setupApiMock()
    api.reset()
    let meCalls = 0
    api.onGet('/me').reply(() => {
      meCalls++
      return meCalls === 1
        ? [200, { capabilities: [], nav: [{ route: '/' }] }]
        : [200, { capabilities: ['manage_members'], nav: [{ route: '/' }, { route: '/mitglieder' }] }]
    })
    api.onAny().reply(200, {})

    render(<AuthProvider><Probe /></AuthProvider>)
    await act(async () => { await new Promise(r => setTimeout(r, 0)) })
    expect(screen.getByTestId('fns').textContent).toBe('spieler')
    expect(screen.getByTestId('caps').textContent).toBe('')

    await act(async () => { await sync?.() })
    expect(refreshes).toBe(2)
    expect(screen.getByTestId('fns').textContent).toBe('spieler,jugendleitung')
    expect(screen.getByTestId('caps').textContent).toBe('manage_members')
    expect(screen.getByTestId('nav').textContent).toBe('/,/mitglieder')
    auth.restore()
  })
})
