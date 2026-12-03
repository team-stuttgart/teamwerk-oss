import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, fireEvent, waitFor, within } from '@testing-library/react'
import { AxiosError, AxiosHeaders } from 'axios'
import SpielerentwicklungPage from '../SpielerentwicklungPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

afterEach(() => vi.restoreAllMocks())

const KADER = (canWrite = true) => ({ items: [{ id: 3, name: 'C-Jugend männlich', players: 2, open_rounds: 1, can_write: canWrite }] })

const ROUND = (status: 'open' | 'closed') => ({
  id: 11, kader_id: 3, kader_name: 'C-Jugend männlich', title: 'Herbst', held_on: '2026-10-01',
  status, closed_at: status === 'closed' ? '2026-10-20 10:00:00' : null, assessments: 1, assessed_players: 1,
})

const PLAYERS = [
  { member_id: 7, name: 'Max Mustermann', jersey_number: 7, extended: false, position: 'Kreis', assessments: 1, average: 6, own_assessed: false },
  { member_id: 8, name: 'Erika Beispiel', jersey_number: null, extended: true, position: '', assessments: 0, average: null, own_assessed: false },
]

const LIST = (canWrite = true, status: 'open' | 'closed' = 'open') => ({
  kader: { id: 3, name: 'C-Jugend männlich' }, rounds: [ROUND(status)], players: PLAYERS, can_write: canWrite,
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
    { url: '/player-development/kader', data: KADER(canWrite) },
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

describe('SpielerentwicklungPage', () => {
  test('Trainer sieht Runden und darf anlegen, aber keine Kompetenzen pflegen', async () => {
    renderAsPersona(<SpielerentwicklungPage />, 'trainer', { route: '/spielerentwicklung', mocks: mocks() })
    expect(await screen.findByText('Herbst')).toBeTruthy()
    expect(screen.getByText(/1 von 2 Spielern bewertet/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Neue Runde' })).toBeTruthy()
    expect(screen.queryByRole('tab', { name: 'Kompetenzen' })).toBeNull()
    await flushAsync()
  })

  test('ohne Schreibrecht im Kader keine neue Runde', async () => {
    renderAsPersona(<SpielerentwicklungPage />, 'trainer', { route: '/spielerentwicklung', mocks: mocks({ canWrite: false }) })
    await screen.findByText('Herbst')
    expect(screen.queryByRole('button', { name: 'Neue Runde' })).toBeNull()
    await flushAsync()
  })

  test('Neue Runde sendet Titel und Datum an den Kader', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 11 } })
    renderAsPersona(<SpielerentwicklungPage />, 'trainer', { route: '/spielerentwicklung', mocks: mocks() })
    fireEvent.click(await screen.findByRole('button', { name: 'Neue Runde' }))
    const dialog = await screen.findByRole('dialog', { name: 'Neue Bewertungsrunde' })
    fireEvent.change(within(dialog).getByLabelText('Bezeichnung'), { target: { value: 'Winter' } })
    fireEvent.change(within(dialog).getByLabelText('Datum'), { target: { value: '2026-12-01' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/kader/3/development-rounds', { title: 'Winter', held_on: '2026-12-01' }))
    await flushAsync()
  })

  test('Matrix: eigene Spalte, Durchschnitt mit Komma, Speichern sendet nur gesetzte Werte', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    renderAsPersona(<SpielerentwicklungPage />, 'trainer', { route: '/spielerentwicklung?runde=11', mocks: mocks() })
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
    renderAsPersona(<SpielerentwicklungPage />, 'trainer', { route: '/spielerentwicklung?runde=11', mocks: mocks({ status: 'closed' }) })
    expect(await screen.findByText('Abgeschlossen')).toBeTruthy()
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Max Mustermann · Herbst' })
    await within(dialog).findAllByText('Bernd Muster')
    expect(within(dialog).queryByLabelText('Passqualität – eigene Bewertung')).toBeNull()
    expect(within(dialog).queryByRole('button', { name: 'Bewertung speichern' })).toBeNull()
    await flushAsync()
  })

  test('Kompetenzen: sortieren sendet die neue Reihenfolge, 409 beim Löschen zeigt Hinweis', async () => {
    const extra = [{
      url: '/competencies', data: {
        items: [
          { id: 1, label: 'Passqualität', description: '', sort_order: 1, archived: false, used: false },
          { id: 2, label: 'Wurftechnik', description: '', sort_order: 2, archived: false, used: false },
        ],
      },
    }]
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    vi.spyOn(api, 'delete').mockRejectedValue(axios409('competency_in_use'))
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    renderAsPersona(<SpielerentwicklungPage />, 'sportliche_leitung', { route: '/spielerentwicklung?tab=kompetenzen', mocks: [...mocks(), ...extra] })
    fireEvent.click(await screen.findByRole('button', { name: 'Wurftechnik nach oben' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/competencies/order', { ids: [2, 1] }))
    fireEvent.click(screen.getByRole('button', { name: 'Passqualität löschen' }))
    expect(await screen.findByText(/bitte archivieren statt löschen/)).toBeTruthy()
    await flushAsync()
  })
})
