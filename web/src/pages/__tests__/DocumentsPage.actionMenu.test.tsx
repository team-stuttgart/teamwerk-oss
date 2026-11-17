/**
 * DocumentsPage — Aktionsmenü einer Ordnerzeile.
 *
 * Das Menü rendert per Portal; dessen Klicks bubblen im React-Baum zur Zeile
 * (onClick = navigateTo). „Berechtigungen" muss den Dialog öffnen, nicht den Ordner.
 */
import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import { AuthContext, type AuthCtx, type User } from '../../contexts/AuthContext'
import DocumentsPage from '../DocumentsPage'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function ctxWithCaps(caps: string[], clubFunctions: string[]): AuthCtx {
  const user: User = { id: 1, email: 'v@b.de', role: 'standard', clubFunctions, isParent: false }
  return {
    user,
    loading: false,
    impersonating: null,
    mapsProvider: 'auto',
    setMapsProvider: () => {},
    capabilities: caps,
    hasCapability: (cap: string) => caps.includes(cap),
    navRoutes: ['/dokumente'],
    passwordChangeRecommended: false,
    dismissPasswordChangeHint: () => {},
    keepAlive: () => {},
    login: async () => {},
    logout: async () => {},
    startImpersonation: async () => {},
    stopImpersonation: async () => {},
  }
}

let mock: MockAdapter

beforeEach(() => {
  mock = new MockAdapter(api, { onNoMatch: 'passthrough' })
  mock.onGet('/folders').reply(200, [
    { id: 5, name: 'Vorstand', parent_id: null, has_children: false, can_read: true, can_write: true, created_at: '2026-01-01T00:00:00Z', created_by_name: 'Max Mustermann' },
  ])
  mock.onGet('/folders/5/permissions').reply(200, [])
  mock.onGet('/teams/names').reply(200, [])
})

afterEach(() => {
  mock.restore()
})

describe('DocumentsPage — Ordner-Aktionsmenü', () => {
  test('„Berechtigungen" öffnet den Dialog und navigiert nicht in den Ordner', async () => {
    render(
      <AuthContext.Provider value={ctxWithCaps([], ['vorstand'])}>
        <MemoryRouter initialEntries={['/dokumente']}>
          <Routes>
            <Route path="/dokumente" element={<DocumentsPage />} />
          </Routes>
        </MemoryRouter>
      </AuthContext.Provider>,
    )
    await screen.findAllByText('Vorstand')
    const buttons = screen.getAllByLabelText('Aktionen')
    fireEvent.click(buttons[buttons.length - 1]) // Desktop-Tabelle (Zeile mit onClick)
    fireEvent.click(await screen.findByText('Berechtigungen'))
    expect(await screen.findByText('Berechtigung hinzufügen')).toBeInTheDocument()
    await new Promise(r => setTimeout(r, 100)) // Navigation lädt asynchron nach
    expect(mock.history.get.some(r => r.url?.includes('/folders/5/contents'))).toBe(false)
  })
})
