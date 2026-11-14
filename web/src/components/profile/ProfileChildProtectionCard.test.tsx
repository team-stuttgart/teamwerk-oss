import { describe, test, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import ProfileChildProtectionCard from './ProfileChildProtectionCard'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

describe('ProfileChildProtectionCard', () => {
  test('pflichtiger Trainer sieht seine vier Nachweise ohne Bearbeiten', async () => {
    renderAsPersona(<ProfileChildProtectionCard />, 'trainer', {
      mocks: [{
        url: '/me/child-protection', data: {
          required: true,
          items: [
            { kind: 'ehrenkodex', status: 'valid', base_date: '2026-01-10' },
            { kind: 'selbstverpflichtung', status: 'missing' },
            { kind: 'fuehrungszeugnis', status: 'valid', base_date: '2026-01-02', valid_until: '2031-01-02' },
            { kind: 'schulung', status: 'expired', base_date: '2022-01-01', valid_until: '2026-01-01' },
          ],
        },
      }],
    })
    expect(await screen.findByText('Kinderschutz')).toBeTruthy()
    expect(screen.getByText('bis 02.01.2031')).toBeTruthy()
    expect(screen.getByText('abgelaufen')).toBeTruthy()
    expect(screen.queryByRole('button')).toBeNull()
    await flushAsync()
  })

  test('ohne Pflicht und ohne Einträge keine Karte', async () => {
    renderAsPersona(<ProfileChildProtectionCard />, 'spieler', {
      mocks: [{ url: '/me/child-protection', data: { required: false, items: [] } }],
    })
    await flushAsync()
    expect(screen.queryByText('Kinderschutz')).toBeNull()
  })
})
