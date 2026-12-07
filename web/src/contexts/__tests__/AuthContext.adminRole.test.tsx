import { describe, test, expect, vi, afterEach } from 'vitest'
import { useEffect } from 'react'
import { act, render, screen } from '@testing-library/react'
import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import { AuthProvider, useAuth, type AuthCtx } from '../AuthContext'
import { api as apiClient } from '../../lib/api'
import { setupApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function token(payload: Record<string, unknown>): string {
  return `h.${btoa(JSON.stringify(payload))}.s`
}

let ctx: AuthCtx | undefined

function Probe() {
  const c = useAuth()
  useEffect(() => { ctx = c })
  return (
    <div>
      <p data-testid="role">{c.user?.role}</p>
      <p data-testid="can">{String(c.user?.canAdmin)}</p>
      <p data-testid="until">{String(c.user?.adminUntil ?? '')}</p>
      <p data-testid="dialog">{String(c.adminRoleDialogOpen)}</p>
    </div>
  )
}

const flush = () => act(async () => { await new Promise(r => setTimeout(r, 0)) })

afterEach(() => { vi.useRealTimers() })

// Change admin-rolle-auf-zeit, Aufgabe 4.1.
describe('AuthProvider — Admin-Rolle', () => {
  test('annehmen, verlassen, Dialog bei admin_role_required', async () => {
    const until = Math.floor(Date.now() / 1000) + 3600
    const auth = new MockAdapter(axios)
    auth.onPost('/api/auth/refresh').reply(200, { access_token: token({ uid: 1, email: 'a@test.local', role: 'standard', can_admin: true }) })
    const api = setupApiMock()
    api.reset()
    api.onGet('/me').reply(200, { capabilities: [], nav: [], admin_role: { available: true, minutes: 720 } })
    api.onPost('/auth/admin-role').reply(200, { access_token: token({ uid: 1, email: 'a@test.local', role: 'admin', can_admin: true, adm: until }) })
    api.onDelete('/auth/admin-role').reply(200, { access_token: token({ uid: 1, email: 'a@test.local', role: 'standard', can_admin: true }) })
    api.onGet('/admin/audit-log').reply(403, { error: 'admin_role_required' })
    api.onAny().reply(200, {})

    render(<AuthProvider><Probe /></AuthProvider>)
    await flush()
    expect(screen.getByTestId('role').textContent).toBe('standard')
    expect(screen.getByTestId('can').textContent).toBe('true')

    await act(async () => { await apiClient.get('/admin/audit-log').catch(() => {}) })
    expect(screen.getByTestId('dialog').textContent).toBe('true')

    await act(async () => { await ctx?.takeAdminRole?.('test') })
    expect(screen.getByTestId('role').textContent).toBe('admin')
    expect(screen.getByTestId('until').textContent).toBe(String(until * 1000))
    expect(screen.getByTestId('dialog').textContent).toBe('false')

    await act(async () => { await ctx?.leaveAdminRole?.() })
    expect(screen.getByTestId('role').textContent).toBe('standard')
    expect(screen.getByTestId('until').textContent).toBe('')
    auth.restore()
  })

  test('zur Endzeit holt die Oberfläche ein neues Token', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const until = Math.floor(Date.now() / 1000) + 60
    const auth = new MockAdapter(axios)
    let refreshes = 0
    auth.onPost('/api/auth/refresh').reply(() => {
      refreshes++
      return [200, { access_token: token(refreshes === 1
        ? { uid: 1, email: 'a@test.local', role: 'admin', can_admin: true, adm: until }
        : { uid: 1, email: 'a@test.local', role: 'standard', can_admin: true }) }]
    })
    const api = setupApiMock()
    api.reset()
    api.onAny().reply(200, {})

    render(<AuthProvider><Probe /></AuthProvider>)
    await flush()
    expect(screen.getByTestId('role').textContent).toBe('admin')
    await act(async () => { await vi.advanceTimersByTimeAsync(62_000) })
    await flush()
    expect(refreshes).toBe(2)
    expect(screen.getByTestId('role').textContent).toBe('standard')
    auth.restore()
  })
})
