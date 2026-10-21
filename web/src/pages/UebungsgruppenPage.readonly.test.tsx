import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import UebungsgruppenPage from './UebungsgruppenPage'
import { WithCapabilities } from '../test/authCtx'

// Recht „Kader: Lesen“: die Gruppen sind sichtbar, aber nichts davon ist
// änderbar. Mit „Schreiben“ (manage_kader) erscheinen die Bedienelemente.

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...a: unknown[]) => mockGet(...a), post: vi.fn(), put: vi.fn(), delete: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../components/PersonChip', () => ({ default: ({ name }: { name: string }) => <span>{name}</span> }))

beforeEach(() => {
  mockGet.mockReset()
  mockGet.mockResolvedValue({
    data: { items: [{ id: 9, season_id: 1, name: 'Torwarttraining', trainers: [{ id: 2, name: 'Erika Beispiel' }], members: [{ id: 1, name: 'Max Mustermann' }] }] },
  })
})

function renderWith(caps: string[]) {
  render(
    <MemoryRouter>
      <WithCapabilities caps={caps}><UebungsgruppenPage /></WithCapabilities>
    </MemoryRouter>,
  )
}

describe('UebungsgruppenPage Rechte', () => {
  test('Lesen: Gruppe sichtbar, keine Änderungs-Bedienelemente', async () => {
    renderWith([])
    expect(await screen.findByText('Torwarttraining')).toBeTruthy()
    expect(screen.getByText('Max Mustermann')).toBeTruthy()
    expect(screen.queryByText('Neue Gruppe')).toBeNull()
    expect(screen.queryByTitle('Umbenennen')).toBeNull()
    expect(screen.queryByPlaceholderText('Trainer suchen…')).toBeNull()
    expect(screen.queryByLabelText('Erika Beispiel entfernen')).toBeNull()
  })

  test('Schreiben: Bedienelemente vorhanden', async () => {
    renderWith(['manage_kader'])
    expect(await screen.findByText('Neue Gruppe')).toBeTruthy()
    expect(screen.getByTitle('Umbenennen')).toBeTruthy()
    expect(screen.getByPlaceholderText('Trainer suchen…')).toBeTruthy()
  })
})
