import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, fireEvent, waitFor, within } from '@testing-library/react'
import { AxiosError, AxiosHeaders } from 'axios'
import MeinTeamPage from '../MeinTeamPage'
import CompetencyManager from '../../components/development/CompetencyManager'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../../components/PersonChip', () => ({
  default: ({ name, userId }: { name: string; userId?: number }) => <span data-testid="person" data-user={userId ?? ''}>{name}</span>,
}))

afterEach(() => vi.restoreAllMocks())

const KADER = (canWrite = true) => ({ items: [
  { id: 3, team_id: 17, name: 'C-Jugend männlich', players: 2, open_rounds: 1, can_write: canWrite },
  { id: 5, team_id: 21, name: 'B-Jugend weiblich', players: 0, open_rounds: 0, can_write: false },
  // Übungsgruppe: erscheint nie unter „Weitere Mannschaften“.
  { id: 6, team_id: null, name: 'Torwarttraining', players: 0, open_rounds: 0, can_write: false },
] })

const TEAMS = [{ id: 17, name: 'C-Jugend', display_short: 'mC', display_long: 'C-Jugend männlich' }]
const ROSTER = {
  team: { id: 17, name: 'C-Jugend', display_long: 'C-Jugend männlich' },
  trainers: [], parents: [], extended_players: [], extended_parents: [],
  players: [{ userId: 0, name: 'Max Mustermann', jerseyNumber: 7, memberId: 7 }],
}

const ROUND = (status: 'open' | 'closed') => ({
  id: 11, kader_id: 3, kader_name: 'C-Jugend männlich', title: 'Herbst', held_on: '2026-10-01',
  status, closed_at: status === 'closed' ? '2026-10-20 10:00:00' : null, assessments: 1, assessed_players: 1,
})

const PLAYERS = [
  { member_id: 7, name: 'Max Mustermann', jersey_number: 7, extended: false, position: 'Kreisläufer', assessments: 1, average: 6, own_assessed: false },
  { member_id: 8, name: 'Erika Beispiel', jersey_number: null, extended: true, position: '', assessments: 0, average: null, own_assessed: false },
]

const LIST = (canWrite = true, status: 'open' | 'closed' = 'open') => ({
  kader: { id: 3, name: 'C-Jugend männlich', kind: 'team' }, rounds: [ROUND(status)],
  players: PLAYERS.map(p => ({ ...p, user_id: p.member_id === 7 ? 70 : 0, current_goal: p.member_id === 7 ? 'Sperren stellen' : '' })), can_write: canWrite, latest_round_id: 11,
})

const COMPS = [
  { id: 1, label: 'Passqualität', description: '', archived: false },
  { id: 2, label: 'Wurftechnik', description: '', archived: false },
]

const DETAIL = (status: 'open' | 'closed', canRate: boolean) => ({
  round: ROUND(status), competencies: COMPS, players: PLAYERS, can_write: canRate, can_rate: canRate,
})

const ASSESS = (canRate: boolean) => ({
  round: ROUND(canRate ? 'open' : 'closed'),
  member: { id: 7, name: 'Max Mustermann' },
  competencies: COMPS,
  raters: [{ user_id: 99, name: 'Bernd Muster', own: false, observation: 'Guter Pass', next_goal: '', updated_at: '', scores: { '1': 6 } }],
  averages: { '1': 6 },
  overall: 6,
  can_rate: canRate,
})

function mocks(opts: { canWrite?: boolean; status?: 'open' | 'closed' } = {}) {
  const { canWrite = true, status = 'open' } = opts
  const canRate = canWrite && status === 'open'
  return [
    { url: '/teams/my', data: TEAMS },
    { url: '/teams/17/roster', data: ROSTER },
    { url: '/player-development/kader', data: KADER(canWrite) },
    { url: '/kader/5/development-rounds', data: { ...LIST(false), kader: { id: 5, name: 'B-Jugend weiblich', kind: 'team' }, rounds: [], players: [] } },
    { url: '/kader/3/development-rounds', data: LIST(canWrite, status) },
    { url: '/development-rounds/11', data: DETAIL(status, canRate) },
    { url: '/development-rounds/11/players/7', data: ASSESS(canRate) },
  ]
}

function axios409(code: string) {
  const config = { headers: new AxiosHeaders() }
  const err = new AxiosError('Request failed', 'ERR_BAD_REQUEST', config as never)
  err.response = { status: 409, statusText: '', data: { error: code }, headers: {}, config: config as never }
  return err
}

const ENTW = '/mein-team?team=17&tab=entwicklung'

describe('Mein Team › Entwicklung: Runden (spielerentwicklung-integriert)', () => {
  test('Deep-Link öffnet den Reiter; Runden-Liste und Neue Runde für Schreibende', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: ENTW, mocks: mocks() })
    expect(await screen.findByText(/1 von 2 Spielern bewertet/)).toBeTruthy()
    expect(screen.getByRole('tab', { name: 'Entwicklung' }).getAttribute('aria-selected')).toBe('true')
    expect(screen.getByRole('button', { name: 'Bewerten' })).toBeTruthy()
    await flushAsync()
  })

  test('Spielerliste wie im Reiter Team: Tabelle, Personen-Chip, Akte-Link, Ziel als Stempel', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: ENTW, mocks: mocks() })
    await screen.findByText(/1 von 2 Spielern bewertet/)
    const rows = document.querySelectorAll('tr.ui-team-row')
    expect(rows).toHaveLength(2)
    const max = rows[0] as HTMLElement
    expect(within(max).getByTestId('person').getAttribute('data-user')).toBe('70')
    expect(within(max).getByText('Ziel: Sperren stellen').className).toContain('ui-team-stamp')
    expect(within(max).getByRole('link', { name: 'Spielerakte Max Mustermann' }).getAttribute('href')).toBe('/spieler/7?tab=entwicklung')
    expect(within(max).getByLabelText('Durchschnitt 6,0')).toBeTruthy()
    // Ohne Konto kein Kontakt-Chip, erweiterter Kader unter eigener Zwischenzeile.
    expect(within(rows[1] as HTMLElement).getByTestId('person').getAttribute('data-user')).toBe('')
    expect(screen.getByText('Erweiterter Kader').tagName).toBe('P')
    await flushAsync()
  })

  test('ohne Schreibrecht: Ansehen statt Bewerten', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: ENTW, mocks: mocks({ canWrite: false }) })
    expect(await screen.findByRole('button', { name: 'Ansehen' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /Neue Runde/ })).toBeNull()
    await flushAsync()
  })

  test('Neue Runde sendet Titel und Datum an den Kader', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 11 } })
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: ENTW, mocks: mocks({ status: 'closed' }) })
    fireEvent.click(await screen.findByRole('button', { name: /Neue Runde/ }))
    const dialog = await screen.findByRole('dialog', { name: 'Neue Bewertungsrunde' })
    fireEvent.change(within(dialog).getByLabelText('Bezeichnung'), { target: { value: 'Winter' } })
    fireEvent.change(within(dialog).getByLabelText('Datum'), { target: { value: '2026-12-01' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/kader/3/development-rounds', { title: 'Winter', held_on: '2026-12-01' }))
    // Die neue Runde öffnet sich im Reiter.
    expect(await screen.findByText('Zur Mannschaft')).toBeTruthy()
    await flushAsync()
  })

  test('Runde abschließen über das Aktionsmenü', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: `${ENTW}&runde=11`, mocks: mocks() })
    await screen.findByText('Zur Mannschaft')
    fireEvent.click(await screen.findByRole('button', { name: /Aktionen|Mehr/ }))
    fireEvent.click(await screen.findByText('Runde abschließen'))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/development-rounds/11', { status: 'closed' }))
    await flushAsync()
  })

  test('Matrix: eigene Spalte, Durchschnitt mit Komma, Speichern sendet nur gesetzte Werte', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: `${ENTW}&runde=11`, mocks: mocks() })
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Max Mustermann · Herbst' })
    await within(dialog).findAllByText('Bernd Muster')
    fireEvent.change(within(dialog).getByLabelText('Passqualität – eigene Bewertung'), { target: { value: '9' } })
    // (6 + 9) / 2 = 7,5 für Passqualität
    expect(within(dialog).getAllByText('7,5').length).toBeGreaterThan(0)
    fireEvent.change(within(dialog).getByLabelText('Nächstes Trainingsziel'), { target: { value: 'Wurf' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Bewertung speichern' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/development-rounds/11/players/7/assessment', {
      scores: { '1': 9 }, observation: '', next_goal: 'Wurf',
    }))
    await flushAsync()
  })

  test('abgeschlossene Runde: Matrix nur lesend', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: `${ENTW}&runde=11`, mocks: mocks({ status: 'closed' }) })
    expect(await screen.findByText('Abgeschlossen')).toBeTruthy()
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Max Mustermann · Herbst' })
    await within(dialog).findAllByText('Bernd Muster')
    expect(within(dialog).queryByLabelText('Passqualität – eigene Bewertung')).toBeNull()
    expect(within(dialog).queryByRole('button', { name: 'Bewertung speichern' })).toBeNull()
    await flushAsync()
  })

  test('alter Link ?kader= landet bei der passenden Mannschaft', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: '/mein-team?kader=3&runde=11', mocks: mocks() })
    expect(await screen.findByText('Zur Mannschaft')).toBeTruthy()
    await flushAsync()
  })
})

describe('Mein Team › Weitere Mannschaften', () => {
  test('sportliche Leitung sieht weitere Mannschaften ohne Übungsgruppen', async () => {
    renderAsPersona(<MeinTeamPage />, 'sportliche_leitung', { route: '/mein-team', mocks: mocks() })
    const section = await screen.findByRole('region', { name: 'Weitere Mannschaften' })
    expect(within(section).getByText('B-Jugend weiblich')).toBeTruthy()
    expect(within(section).queryByText('C-Jugend männlich')).toBeNull()
    expect(within(section).queryByText('Torwarttraining')).toBeNull()
    fireEvent.click(within(section).getByRole('button', { name: /B-Jugend weiblich/ }))
    expect(await within(section).findByText('Noch keine Bewertungsrunde.')).toBeTruthy()
    // Gleiche Karte wie bei den eigenen Mannschaften, aber nur der Reiter Entwicklung.
    expect(within(section).getAllByRole('tab').map(t => t.textContent)).toEqual(['Entwicklung'])
    await flushAsync()
  })

  test('Trainer ohne vereinsweites Recht sieht keine weiteren Mannschaften', async () => {
    renderAsPersona(<MeinTeamPage />, 'trainer', { route: '/mein-team', mocks: mocks() })
    await screen.findByText('C-Jugend männlich')
    await flushAsync()
    expect(screen.queryByRole('region', { name: 'Weitere Mannschaften' })).toBeNull()
  })
})

describe('Einstellungen › Spielerentwicklung: Kompetenzen', () => {
  test('sortieren sendet die neue Reihenfolge, 409 beim Löschen zeigt Hinweis', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    vi.spyOn(api, 'delete').mockRejectedValue(axios409('competency_in_use'))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    renderAsPersona(<CompetencyManager />, 'sportliche_leitung', {
      mocks: [{
        url: '/competencies', data: {
          items: [
            { id: 1, label: 'Passqualität', description: '', sort_order: 1, archived: false, used: false },
            { id: 2, label: 'Wurftechnik', description: '', sort_order: 2, archived: false, used: false },
          ],
        },
      }],
    })
    fireEvent.click(await screen.findByRole('button', { name: 'Wurftechnik nach oben' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/competencies/order', { ids: [2, 1] }))
    fireEvent.click(screen.getByRole('button', { name: 'Passqualität löschen' }))
    expect(await screen.findByText(/bitte archivieren statt löschen/)).toBeTruthy()
    await flushAsync()
  })
})
