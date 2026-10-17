/**
 * Begrüßungs-Anhänge: der Vorstand markiert Dateien im Dokumente-Bereich, die
 * der Begrüßungsmail beiliegen.
 *
 * Quelle: openspec/changes/opensource-2-entbranding/specs/welcome-attachments/spec.md
 */
import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor, within } from '@testing-library/react'
import { MemoryRouter, Routes, Route } from 'react-router-dom'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import { AuthContext, type AuthCtx, type User } from '../../contexts/AuthContext'
import { PersonContactProvider } from '../../contexts/PersonContactContext'
import DocumentsPage from '../DocumentsPage'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function ctx(caps: string[]): AuthCtx {
  const user: User = { id: 1, email: 'v@b.de', role: 'standard', clubFunctions: [], isParent: false }
  return {
    user, loading: false, impersonating: null, mapsProvider: 'auto', setMapsProvider: () => {},
    capabilities: caps, hasCapability: (c: string) => caps.includes(c), navRoutes: ['/dokumente'],
    passwordChangeRecommended: false, dismissPasswordChangeHint: () => {}, keepAlive: () => {},
    login: async () => {}, logout: async () => {}, startImpersonation: async () => {}, stopImpersonation: async () => {},
  }
}

let mock: MockAdapter

beforeEach(() => {
  mock = new MockAdapter(api, { onNoMatch: 'passthrough' })
  mock.onGet('/folders').reply(200, [])
  mock.onGet('/folders/5/contents').reply(200, {
    folders: [], can_read: true, can_write: false,
    files: [{ id: 9, name: 'Satzung.pdf', size: 10, mime_type: 'application/pdf', uploaded_by_name: 'Max Mustermann', created_at: '2026-10-01T10:00:00Z', welcome_attachment: false }],
  })
  mock.onPut('/files/9/welcome-attachment').reply(200, { id: 9, welcome_attachment: true })
})

afterEach(() => mock.restore())

function renderFolder(caps: string[]) {
  render(
    <AuthContext.Provider value={ctx(caps)}>
      <PersonContactProvider>
        <MemoryRouter initialEntries={['/dokumente/5']}>
          <Routes>
            <Route path="/dokumente/:folderId" element={<DocumentsPage />} />
          </Routes>
        </MemoryRouter>
      </PersonContactProvider>
    </AuthContext.Provider>,
  )
}

async function openDesktopMenu() {
  const matches = await screen.findAllByText('Satzung.pdf')
  const row = matches[matches.length - 1].closest('tr')!
  fireEvent.click(within(row).getByRole('button', { name: /Aktionen|Menü|Mehr/i }))
}

describe('DocumentsPage — Begrüßungs-Anhang', () => {
  test('Vorstand markiert eine Datei', async () => {
    renderFolder(['manage_members'])
    await openDesktopMenu()
    fireEvent.click(await screen.findByText('Als Begrüßungs-Anhang'))
    await waitFor(() => expect(mock.history.put.length).toBe(1))
    expect(JSON.parse(mock.history.put[0].data)).toEqual({ enabled: true })
  })

  test('ohne Vorstandsrecht kein Menüeintrag', async () => {
    renderFolder(['manage_games'])
    await openDesktopMenu()
    expect(screen.queryByText('Als Begrüßungs-Anhang')).not.toBeInTheDocument()
  })
})
