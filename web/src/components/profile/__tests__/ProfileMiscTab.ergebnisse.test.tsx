/**
 * ProfileMiscTab — Ergebnis-Schalter (Change ergebnis-meldung): Push und Anzeige
 * je Zielgruppe, Default an, Speichern schickt display mit.
 */
import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import ProfileMiscTab from '../ProfileMiscTab'
import { getApiMock, setupApiMock } from '../../../test/apiMock'

vi.mock('../../../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, isPlayer: false }, mapsProvider: 'auto', setMapsProvider: () => {} }),
}))

type Body = Record<string, { push: boolean; display?: boolean; email?: boolean }>

beforeEach(() => {
  setupApiMock([{ url: '/profile/notification-preferences', data: { games: { push: true, email: false } } }])
})

function lastPut(): Body | null {
  const puts = getApiMock().history.put.filter(r => r.url === '/profile/notification-preferences')
  const put = puts[puts.length - 1]
  return put ? JSON.parse(put.data) : null
}

describe('ProfileMiscTab Ergebnisse', () => {
  test('zeigt beide Zielgruppen mit Push und Anzeige, Default an', async () => {
    render(<ProfileMiscTab />)
    for (const label of ['Meine Mannschaft', 'Alle Mannschaften']) {
      expect(await screen.findByLabelText(`Push Ergebnisse ${label}`)).toHaveClass('bg-brand-accent')
      expect(screen.getByLabelText(`Anzeige Ergebnisse ${label}`)).toHaveClass('bg-brand-accent')
    }
  })

  test('Anzeige abschalten und speichern sendet display:false', async () => {
    render(<ProfileMiscTab />)
    fireEvent.click(await screen.findByLabelText('Anzeige Ergebnisse Alle Mannschaften'))
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(lastPut()).not.toBeNull())
    const putBody = lastPut()
    expect(putBody?.ergebnisse_verein).toEqual({ push: true, display: false })
    expect(putBody?.ergebnisse_eigene).toEqual({ push: true, display: true })
    expect(putBody?.games).toEqual({ push: true, email: false })
  })
})
