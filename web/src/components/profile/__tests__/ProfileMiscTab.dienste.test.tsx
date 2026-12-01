/**
 * ProfileMiscTab — Dienst-Einladungen (Change dienst-motivation): Push und
 * Anzeige, Default an, Speichern schickt display mit.
 */
import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import ProfileMiscTab from '../ProfileMiscTab'
import { getApiMock, setupApiMock } from '../../../test/apiMock'

vi.mock('../../../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, isPlayer: false }, mapsProvider: 'auto', setMapsProvider: () => {} }),
}))

beforeEach(() => {
  setupApiMock([{ url: '/profile/notification-preferences', data: { games: { push: true, email: false } } }])
})

describe('ProfileMiscTab Dienst-Einladungen', () => {
  test('Default an, Anzeige abschalten speichert display:false', async () => {
    render(<ProfileMiscTab />)
    expect(await screen.findByLabelText('Push Dienst-Einladungen')).toHaveClass('bg-brand-accent')
    const display = screen.getByLabelText('Anzeige Dienst-Einladungen')
    expect(display).toHaveClass('bg-brand-accent')
    fireEvent.click(display)
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(getApiMock().history.put.length).toBeGreaterThan(0))
    const put = getApiMock().history.put.filter(r => r.url === '/profile/notification-preferences').pop()
    expect(JSON.parse(put!.data).dienst_einladungen).toEqual({ push: true, display: false })
  })
})
