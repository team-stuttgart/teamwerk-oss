import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import TeamAnwesenheitPage from './TeamAnwesenheitPage'

// Übungsgruppen auf /anwesenheit: eigene Statistik über
// /practice-groups/{id}/attendance-*, nur Trainings, im Selektor neben den
// Mannschaften.

const mockGet = vi.fn()
vi.mock('../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args), post: vi.fn(), delete: vi.fn() } }))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../components/PersonChip', () => ({ default: ({ name }: { name: string }) => <span>{name}</span> }))

const ZERO = { training_present: 0, training_missed: 0, training_excused: 0, game_present: 0, game_missed: 0, game_excused: 0 }
const TEAM = { id: 5, name: 'mC1', age_class: 'C', gender: 'm', team_number: 1, group_count: 1, is_active: true }

function seed() {
  mockGet.mockImplementation((url: string) => {
    if (url.startsWith('/teams?scope')) return Promise.resolve({ data: [TEAM] })
    if (url.startsWith('/practice-groups/my')) return Promise.resolve({ data: [{ id: 9, name: 'Torwarttraining' }] })
    if (url === '/practice-groups/9/attendance-stats') {
      return Promise.resolve({
        data: {
          group_id: 9, group_name: 'Torwarttraining',
          members: [{ ...ZERO, member_id: 1, member_name: 'Max Mustermann', training_present: 3, training_missed: 1 }],
          averages: { ...ZERO, training_present: 3, training_missed: 1 },
        },
      })
    }
    if (url === '/practice-groups/9/attendance-open') {
      return Promise.resolve({ data: { open: [{ event_type: 'training', event_id: 77, date: '2026-05-20', title: 'Torwarttraining' }], excluded: [] } })
    }
    return Promise.reject(new Error(`unerwartet: ${url}`))
  })
}

function renderAt(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/team/:id/anwesenheit" element={<TeamAnwesenheitPage />} />
        <Route path="/uebungsgruppe/:id/anwesenheit" element={<TeamAnwesenheitPage kind="group" />} />
      </Routes>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  mockGet.mockReset()
  seed()
})

describe('TeamAnwesenheitPage — Übungsgruppen', () => {
  test('Gruppen-Ansicht lädt die Gruppen-Routen und zeigt nur Trainings', async () => {
    renderAt('/uebungsgruppe/9/anwesenheit')

    expect(await screen.findByRole('heading', { level: 1, name: 'Anwesenheit — Torwarttraining' })).toBeTruthy()
    expect(screen.getByText('1 offene Erfassung')).toBeTruthy()
    const table = screen.getByRole('table')
    expect(within(table).getByText('Trainings')).toBeTruthy()
    expect(within(table).queryByText('Spiele')).toBeNull()
    expect(within(table).getByText('Ø Gruppe')).toBeTruthy()
    expect(mockGet).not.toHaveBeenCalledWith(expect.stringMatching(/^\/teams\/\d+\/attendance/))
  })

  test('Selektor führt Mannschaften und Übungsgruppen getrennt', async () => {
    renderAt('/uebungsgruppe/9/anwesenheit')

    const select = await screen.findByRole('combobox', { name: 'Team oder Übungsgruppe' })
    const gruppe = within(select).getByRole('group', { name: 'Übungsgruppen' })
    expect(within(gruppe).getByRole('option', { name: 'Torwarttraining' })).toHaveProperty('selected', true)
    expect(within(select).getByRole('group', { name: 'Mannschaften' })).toBeTruthy()
  })
})
