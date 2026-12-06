import { describe, test, expect, vi, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import AssessmentSheet from '../AssessmentSheet'
import { api } from '../../../lib/api'
import { DEV, NOTES } from './fixtures'

vi.mock('../../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
afterEach(() => vi.restoreAllMocks())

const ASSESS = {
  round: { id: 11, kader_id: 3, kader_name: 'C-Jugend', title: 'Frühjahr', held_on: '2026-03-01', status: 'open', closed_at: null, assessments: 1, assessed_players: 1 },
  member: { id: 7, name: 'Max Mustermann' },
  competencies: [{ id: 1, label: 'Passqualität', description: '', archived: false }],
  raters: [{ user_id: 2, name: 'Bernd Muster', own: false, observation: '', next_goal: '', updated_at: '', scores: { '1': 4 } }],
  averages: { '1': 4 },
  overall: 4,
  can_rate: true,
}

describe('AssessmentSheet — Einstieg in den Kompetenzverlauf', () => {
  test('Kompetenzname öffnet den Verlauf, Schließen führt zur Matrix zurück', async () => {
    vi.spyOn(api, 'get').mockImplementation(((url: string) => {
      if (url === '/development-rounds/11/players/7') return Promise.resolve({ data: ASSESS })
      if (url === '/members/7/development') return Promise.resolve({ data: DEV })
      if (url === '/members/7/development-notes') return Promise.resolve({ data: { items: NOTES } })
      return Promise.reject(Object.assign(new Error('404'), { response: { status: 404 } }))
    }) as typeof api.get)
    render(<MemoryRouter><AssessmentSheet roundId={11} memberId={7} onClose={() => {}} /></MemoryRouter>)
    fireEvent.click(await screen.findByRole('button', { name: 'Passqualität im Verlauf' }))
    expect(await screen.findByText('Präziser Pass in den Kreis')).toBeTruthy()
    await waitFor(() => expect(screen.getAllByTestId('trend-row')).toHaveLength(3))
    fireEvent.click(screen.getByRole('button', { name: 'Schließen' }))
    expect(await screen.findByRole('button', { name: 'Bewertung speichern' })).toBeTruthy()
  })
})
