/**
 * Admin-Rolle auf Zeit (Change admin-rolle-auf-zeit): Eintrag im Kontoblock,
 * Balken bei aktiver Rolle, Dialog.
 */
import { describe, test, expect, vi, beforeAll } from 'vitest'
import { screen, fireEvent } from '@testing-library/react'
import AppShell from '../AppShell'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/usePushSubscription', () => ({ usePushSubscription: vi.fn() }))
vi.mock('../../hooks/useChatEvents', () => ({ useChatEvents: vi.fn() }))
vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../../contexts/VersionContext', () => ({
  useVersion: () => ({ version: null, updateAvailable: false, latestVersion: null }),
  VersionProvider: ({ children }: { children: React.ReactNode }) => children,
}))

beforeAll(() => {
  vi.spyOn(window.localStorage.__proto__, 'getItem').mockReturnValue(null)
  vi.spyOn(window.localStorage.__proto__, 'setItem').mockImplementation(() => {})
})

const adminUser = { id: 1, email: 'admin@test.local', role: 'standard', clubFunctions: [], isParent: false, canAdmin: true, adminUntil: null }

describe('AppShell — Admin-Rolle', () => {
  test('Admin ohne Rolle: Eintrag „Admin-Rolle annehmen“ öffnet den Dialog', async () => {
    const open = vi.fn()
    renderAsPersona(<AppShell />, 'spieler', { ctx: { user: adminUser, takeAdminRole: vi.fn(), openAdminRoleDialog: open } })
    await flushAsync()
    fireEvent.click(screen.getAllByRole('button', { name: 'Admin-Rolle annehmen' })[0])
    expect(open).toHaveBeenCalled()
    expect(screen.queryByRole('status')).toBeNull()
  })

  test('Standard-Nutzer: kein Eintrag', async () => {
    renderAsPersona(<AppShell />, 'spieler', { ctx: { takeAdminRole: vi.fn() } })
    await flushAsync()
    expect(screen.queryByRole('button', { name: 'Admin-Rolle annehmen' })).toBeNull()
  })

  test('aktive Rolle: Balken mit Endzeit, Verlassen ruft leaveAdminRole', async () => {
    const until = new Date(2026, 11, 7, 19, 40).getTime()
    const leave = vi.fn().mockResolvedValue(undefined)
    renderAsPersona(<AppShell />, 'admin', {
      ctx: { user: { ...adminUser, role: 'admin', adminUntil: until }, takeAdminRole: vi.fn(), leaveAdminRole: leave },
    })
    await flushAsync()
    const bar = screen.getAllByRole('status').find(el => el.textContent?.includes('Admin-Rolle aktiv bis'))
    expect(bar?.textContent).toContain('19:40')
    expect(screen.queryByRole('button', { name: 'Admin-Rolle annehmen' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Verlassen' }))
    expect(leave).toHaveBeenCalled()
  })

  test('offener Dialog wird gerendert', async () => {
    renderAsPersona(<AppShell />, 'spieler', {
      ctx: { user: adminUser, takeAdminRole: vi.fn(), adminRoleDialogOpen: true, adminRoleMinutes: 720 },
    })
    await flushAsync()
    expect(screen.getByRole('dialog')).toBeTruthy()
    expect(screen.getByText('12 Stunden')).toBeTruthy()
  })
})
