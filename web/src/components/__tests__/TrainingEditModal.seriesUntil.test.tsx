import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import TrainingEditModal from '../TrainingEditModal'

let mock: MockAdapter

const SESSION = {
  id: 7,
  title: 'Training',
  date: '2026-12-07',
  start_time: '17:15',
  end_time: '18:45',
  status: 'active' as const,
  note: '',
  series_id: 3,
  team_id: 1,
  season_id: 1,
}

const SERIES = {
  id: 3,
  name: 'Montagstraining',
  venue_id: null,
  day_of_week: 0,
  start_time: '17:15',
  end_time: '18:45',
  valid_from: '2026-09-07T00:00:00Z',
  valid_until: '2026-12-07T00:00:00Z',
  note: '',
  rsvp_default_players: 'none',
  rsvp_default_extended: 'none',
  rsvp_require_reason: 0,
}

beforeEach(() => {
  mock = new MockAdapter(api)
  mock.onGet('/training-series?team_id=1').reply(200, [SERIES])
})
afterEach(() => {
  mock.restore()
})

describe('TrainingEditModal — Serienende', () => {
  test('nur dieser Termin: kein Feld für das Serienende', () => {
    render(<TrainingEditModal session={SESSION} onClose={() => {}} onSaved={() => {}} />)
    expect(screen.queryByLabelText('Serie endet am')).not.toBeInTheDocument()
  })

  test('verlängertes Ende landet im PUT der Serie', async () => {
    const onSaved = vi.fn()
    mock.onPut('/training-series/3').reply(200, { sessions_created: 14 })
    render(<TrainingEditModal session={SESSION} onClose={() => {}} onSaved={onSaved} />)

    fireEvent.click(screen.getByLabelText('Alle der Serie'))
    const until = await screen.findByLabelText('Serie endet am') as HTMLInputElement
    expect(until.value).toBe('2026-12-07')
    fireEvent.change(until, { target: { value: '2027-03-29' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))

    await waitFor(() => expect(onSaved).toHaveBeenCalled())
    const body = JSON.parse(mock.history.put[0].data)
    expect(body.valid_until).toBe('2027-03-29')
    expect(body.valid_from).toBe('2026-09-07')
    expect(body.scope).toBe('all')
  })

  test('Ende vor dem Serienbeginn: Hinweis statt Request', async () => {
    const onSaved = vi.fn()
    render(<TrainingEditModal session={SESSION} onClose={() => {}} onSaved={onSaved} />)

    fireEvent.click(screen.getByLabelText('Dieser und folgende'))
    const until = await screen.findByLabelText('Serie endet am')
    fireEvent.change(until, { target: { value: '2026-08-31' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))

    expect(await screen.findByText('Das Serienende darf nicht vor dem Serienbeginn liegen.')).toBeInTheDocument()
    expect(mock.history.put).toHaveLength(0)
    expect(onSaved).not.toHaveBeenCalled()
  })
})
