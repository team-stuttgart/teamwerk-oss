import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import GameEditModal from '../GameEditModal'

let mock: MockAdapter

const GAME = {
  id: 9,
  date: '2026-09-10',
  time: '18:00',
  opponent: 'Auswahl A-Jugend',
  event_type: 'heim',
  teams: [{ id: 1, name: 'Herren' }],
}

beforeEach(() => {
  mock = new MockAdapter(api)
  mock.onGet('/teams').reply(200, [])
  mock.onGet('/teams/names').reply(200, [])
  mock.onGet('/duty-templates').reply(200, [])
  mock.onPut('/games/9').reply(200, {})
})
afterEach(() => {
  mock.restore()
})

describe('GameEditModal — Trainingsspiel', () => {
  test('Schalter ist vorbelegt und landet im PUT-Payload', async () => {
    const onSaved = vi.fn()
    render(<GameEditModal game={{ ...GAME, is_training: true }} onClose={() => {}} onSaved={onSaved} />)
    const box = await screen.findByRole('checkbox', { name: 'Trainingsspiel' })
    expect(box).toBeChecked()
    expect(screen.getByText(/Zählt nicht in Auswertungen/)).toBeInTheDocument()

    fireEvent.click(box)
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(onSaved).toHaveBeenCalled())
    expect(JSON.parse(mock.history.put[0].data).is_training).toBe(false)
  })

  test('Standard ist kein Trainingsspiel', async () => {
    const onSaved = vi.fn()
    render(<GameEditModal game={GAME} onClose={() => {}} onSaved={onSaved} />)
    expect(await screen.findByRole('checkbox', { name: 'Trainingsspiel' })).not.toBeChecked()
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(onSaved).toHaveBeenCalled())
    expect(JSON.parse(mock.history.put[0].data).is_training).toBe(false)
  })

  test('Sonstiges-Termine zeigen den Schalter nicht', async () => {
    render(<GameEditModal game={{ ...GAME, event_type: 'generisch' }} onClose={() => {}} onSaved={() => {}} />)
    await screen.findByText('Event bearbeiten')
    expect(screen.queryByRole('checkbox', { name: 'Trainingsspiel' })).toBeNull()
  })
})
