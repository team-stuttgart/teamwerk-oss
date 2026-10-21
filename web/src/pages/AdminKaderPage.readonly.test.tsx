import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import AdminKaderPage from './AdminKaderPage'
import { WithCapabilities } from '../test/authCtx'

// Recht „Kader: Lesen“: Kaderlisten sind sichtbar, aber nicht änderbar. Ob eine
// Karte änderbar ist, entscheidet can.edit des Servers (je Kader).

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...a: unknown[]) => mockGet(...a), post: vi.fn(), put: vi.fn(), patch: vi.fn(), delete: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../hooks/useClubFunctions', () => ({ useClubFunctions: () => ({ selectable: [] }) }))
vi.mock('../components/PersonChip', () => ({ default: ({ name }: { name: string }) => <span>{name}</span> }))

function kader(edit: boolean) {
  return {
    id: 4, season_id: 1, age_class: 'C', gender: 'm', team_number: 1, team_id: 3,
    dedicated_birth_year: null, games_per_season: 12, staffel: 'mC-BL', birth_years: [2012, 2013], bracket_years: [2012, 2013],
    members: [{ id: 1, name: 'Max Mustermann', birth_year: 2012, gender: 'm' }], member_count: 1,
    trainers: [{ id: 2, name: 'Erika Beispiel' }], staff: [], extended_members: [],
    can: { edit, delete: edit },
  }
}

function seed(edit: boolean) {
  mockGet.mockImplementation((url: string = '') => {
    if (url === '/seasons') return Promise.resolve({ data: [{ id: 1, name: '2026/27', start_date: '2026-07-01', is_active: true }] })
    if (url === '/age-class-rules') return Promise.resolve({ data: [{ age_class: 'C' }] })
    if (url.startsWith('/kader')) return Promise.resolve({ data: { items: [kader(edit)], total: 1 } })
    return Promise.resolve({ data: [] })
  })
}

function renderWith(caps: string[]) {
  render(
    <MemoryRouter>
      <WithCapabilities caps={caps}><AdminKaderPage /></WithCapabilities>
    </MemoryRouter>,
  )
}

beforeEach(() => mockGet.mockReset())

describe('AdminKaderPage Rechte', () => {
  test('Lesen: Kader sichtbar, keine Änderungs-Bedienelemente', async () => {
    seed(false)
    renderWith([])
    expect(await screen.findByText('Max Mustermann')).toBeTruthy()
    expect(screen.getByText('Erika Beispiel')).toBeTruthy()
    expect(screen.queryByText('Mannschaft')).toBeNull()
    expect(screen.queryByText('Auto-Assign')).toBeNull()
    expect(screen.queryByText('Aus vorheriger Saison kopieren')).toBeNull()
    expect(screen.queryByLabelText('Staffel zuordnen')).toBeNull()
    expect(screen.queryByLabelText('Spiele pro Saison')).toBeNull()
    expect(screen.queryByPlaceholderText('Trainer suchen…')).toBeNull()
    expect(screen.queryByLabelText('Erika Beispiel entfernen')).toBeNull()
  })

  test('Schreiben: Bedienelemente vorhanden', async () => {
    seed(true)
    renderWith(['manage_kader'])
    expect(await screen.findByText('Auto-Assign')).toBeTruthy()
    expect(screen.getByLabelText('Staffel zuordnen')).toBeTruthy()
    expect(screen.getByLabelText('Spiele pro Saison')).toBeTruthy()
    expect(screen.getByPlaceholderText('Trainer suchen…')).toBeTruthy()
  })
})
