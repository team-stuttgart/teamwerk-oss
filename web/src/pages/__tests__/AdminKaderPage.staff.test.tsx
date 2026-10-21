import { describe, test, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import AdminKaderPage from '../AdminKaderPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import clubFunctionOptions from '../../test/clubFunctionOptions.generated.json'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const KADER = [{
  id: 1, season_id: 1, age_class: 'C-Jugend', gender: 'm', team_number: 1, team_id: 101,
  dedicated_birth_year: null, games_per_season: 0, staffel: '',
  birth_years: [], bracket_years: [], members: [], member_count: 0, extended_members: [],
  trainers: [{ id: 5, name: 'Max Mustermann' }],
  staff: [{ id: 6, name: 'Erika Musterfrau', function: 'teammanager', label: 'Teammanager' }],
  can: { edit: true, delete: true },
}]

function render(options: unknown[]) {
  renderAsPersona(<AdminKaderPage />, 'vorstand', {
    mocks: [
      { url: '/seasons', data: [{ id: 1, name: '2026/27', start_date: '2026-07-01', is_active: true }] },
      { url: /^\/kader\?season_id=1/, data: { items: KADER, total: 1 } },
      { url: '/age-class-rules', data: [] },
      { url: '/training-group-categories', data: [] },
      { url: /\/club-functions\/options$/, data: options },
    ],
  })
}

// Kader-Formular ordnet Personen je Mannschaftsfunktion zu (Task 6.4): je
// angelegter Mannschaftsfunktion ein Abschnitt, Systemfunktionen (Trainer)
// bleiben in ihrem eigenen Abschnitt, vereinsweite Funktionen erscheinen nicht.
describe('AdminKaderPage — Mannschaftsfunktionen', () => {
  test('Abschnitt je Nicht-System-Mannschaftsfunktion mit ihren Zuordnungen', async () => {
    render([...clubFunctionOptions,
      { key: 'teammanager', label: 'Teammanager', scope: 'mannschaft', is_player: false, extern_allowed: false, is_system: false, archived: false }])
    await flushAsync()
    await flushAsync()
    expect(screen.getByPlaceholderText('Teammanager suchen…')).toBeInTheDocument()
    expect(screen.getByText('Erika Musterfrau')).toBeInTheDocument()
    expect(screen.getByPlaceholderText('Trainer suchen…')).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Vorstand suchen…')).not.toBeInTheDocument()
  })

  test('ohne weitere Mannschaftsfunktion nur der Trainer-Abschnitt', async () => {
    render(clubFunctionOptions)
    await flushAsync()
    await flushAsync()
    expect(screen.getByPlaceholderText('Trainer suchen…')).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Teammanager suchen…')).not.toBeInTheDocument()
    expect(screen.queryByText('Erika Musterfrau')).not.toBeInTheDocument()
  })
})
