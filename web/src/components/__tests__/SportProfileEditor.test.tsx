import { describe, test, expect, vi, afterEach, beforeEach } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import SportProfileEditor from '../SportProfileEditor'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'
import { resetPositionCatalog } from '../../lib/sportProfile'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

beforeEach(() => resetPositionCatalog())
afterEach(() => vi.restoreAllMocks())

const CATALOG = {
  positions: [
    { name: 'Torwart', short: 'TW' }, { name: 'Rückraum Mitte', short: 'RM' }, { name: 'Kreisläufer', short: 'KL' },
  ],
  throwing_hands: ['', 'rechts', 'links', 'beidseitig'],
}

function render(profile: object) {
  return renderAsPersona(<SportProfileEditor memberId={7} />, 'trainer', {
    mocks: [
      { url: '/members/positions', data: CATALOG },
      { url: '/members/7/sport-profile', data: profile },
    ],
  })
}

describe('SportProfileEditor', () => {
  test('ordnet Positionen um, Hauptposition zuerst, und speichert die Reihenfolge', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: { positions: ['Kreisläufer', 'Rückraum Mitte'], throwing_hand: 'links', can_edit: true } })
    render({ positions: ['Rückraum Mitte', 'Kreisläufer'], throwing_hand: '', can_edit: true })
    fireEvent.click(await screen.findByRole('button', { name: 'Bearbeiten' }))
    fireEvent.click(screen.getByRole('button', { name: 'Kreisläufer nach oben' }))
    fireEvent.change(screen.getByLabelText('Wurfhand'), { target: { value: 'links' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/members/7/sport-profile', {
      positions: ['Kreisläufer', 'Rückraum Mitte'], throwing_hand: 'links',
    }))
    await flushAsync()
  })

  test('nur Katalogwerte wählbar, keine Doppelten; Unbekanntes wird markiert', async () => {
    render({ positions: ['Spielmacher', 'Torwart'], throwing_hand: '', can_edit: true })
    expect(await screen.findByText(/Nicht im Katalog: Spielmacher/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }))
    // Torwart ist schon gewählt und steht nicht noch einmal zur Auswahl.
    const add = screen.getByRole('group', { name: 'Position hinzufügen' })
    expect(add.textContent).not.toContain('Torwart')
    expect(add.textContent).toContain('Kreisläufer')
    expect(screen.queryByText('Spielmacher')).toBeNull()
    await flushAsync()
  })

  test('ohne Schreibrecht kein Bearbeiten', async () => {
    render({ positions: ['Torwart'], throwing_hand: 'rechts', can_edit: false })
    expect(await screen.findByText('Torwart')).toBeTruthy()
    expect(screen.getByText('Wurfhand: Rechts')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).toBeNull()
    await flushAsync()
  })
})
