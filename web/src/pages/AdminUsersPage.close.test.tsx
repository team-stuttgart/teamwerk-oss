import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import AdminUsersPage from './AdminUsersPage'
import { renderAsPersona, flushAsync } from '../test/renderAsPersona'
import { api } from '../lib/api'

vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const open = { id: 11, first_name: 'Erika', last_name: 'Beispiel', email: 'erika@test.local', role: 'standard', closed_at: null, anonymization: 'none' }
const closed = { id: 12, first_name: 'Max', last_name: 'Mustermann', email: '', role: 'standard', closed_at: '2026-11-01 10:00:00', anonymization: 'pseudonym' }

const mocks = [
  { url: /^\/users\?/, data: { items: [open, closed], total: 2 } },
  { url: '/invitations', data: [] },
  { url: '/membership-requests', data: [] },
]

async function openMenuFor(name: string) {
  const row = (await screen.findByText(new RegExp(name))).closest('tr') as HTMLElement
  fireEvent.click(row.querySelector('button[aria-label="Aktionen"]') as HTMLButtonElement)
}

describe('AdminUsersPage — Konto schließen', () => {
  test('mit Capability close_users: „Konto schließen…“ im Menü eines offenen Kontos', async () => {
    renderAsPersona(<AdminUsersPage />, 'vorstand', { mocks })
    await openMenuFor('Erika')
    expect(await screen.findByRole('menuitem', { name: 'Konto schließen…' })).toBeTruthy()
    await flushAsync()
  })

  test('ohne Capability keine Schließen- und Reduzier-Aktion', async () => {
    renderAsPersona(<AdminUsersPage />, 'kassierer', { mocks })
    await openMenuFor('Erika')
    expect(screen.queryByRole('menuitem', { name: 'Konto schließen…' })).toBeNull()
    await flushAsync()
  })

  test('geschlossenes Konto: Badge und nur „Daten reduzieren…“', async () => {
    renderAsPersona(<AdminUsersPage />, 'vorstand', { mocks })
    await screen.findByText('pseudonymisiert')
    await openMenuFor('Max')
    expect(await screen.findByRole('menuitem', { name: 'Daten reduzieren…' })).toBeTruthy()
    expect(screen.queryByRole('menuitem', { name: 'Konto schließen…' })).toBeNull()
    expect(screen.queryByRole('menuitem', { name: 'Löschen' })).toBeNull()
    await flushAsync()
  })

  test('Filter „Geschlossene Konten“ sendet status=closed', async () => {
    const spy = vi.spyOn(api, 'get')
    renderAsPersona(<AdminUsersPage />, 'vorstand', { mocks })
    await screen.findByText(/Erika/)
    fireEvent.change(screen.getByLabelText('Konten filtern'), { target: { value: 'closed' } })
    await waitFor(() => {
      expect(spy.mock.calls.some(c => String(c[0]).startsWith('/users?') && String(c[0]).includes('status=closed'))).toBe(true)
    })
    spy.mockRestore()
    await flushAsync()
  })
})
