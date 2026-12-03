import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import { Route, Routes } from 'react-router-dom'
import SpielerEntwicklungDetailPage from '../SpielerEntwicklungDetailPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

afterEach(() => vi.restoreAllMocks())

const DEV = (canWrite: boolean) => ({
  member: { id: 7, name: 'Max Mustermann' },
  profile: {
    positions: ['Rückraum Mitte'], throwing_hand: 'links', strengths: 'Übersicht',
    development_areas: '', current_goal: 'Sperren', updated_by_name: 'Bernd Muster', updated_at: '2026-10-02 10:00:00',
  },
  positions: ['Tor', 'Linksaußen', 'Rechtsaußen', 'Rückraum links', 'Rückraum Mitte', 'Rückraum rechts', 'Kreis', 'Universal'],
  can_write: canWrite,
  raters: [
    { user_id: 1, name: 'Anna Beispiel', count: 1, average: 5 },
    { user_id: 2, name: 'Bernd Muster', count: 1, average: 8 },
  ],
  series: [
    { round_id: 1, title: 'Frühjahr', held_on: '2026-03-01', status: 'closed', kader_name: 'C-Jugend', season_name: '2025/26', average: 5 },
    { round_id: 2, title: 'Herbst', held_on: '2026-10-01', status: 'open', kader_name: 'C-Jugend', season_name: '2026/27', average: 8 },
  ],
  latest_profile: { round_id: 1, title: 'Frühjahr', held_on: '2026-03-01', items: [{ competency_id: 1, label: 'Passqualität', average: 5 }] },
  observations: [{ round_id: 2, title: 'Herbst', held_on: '2026-10-01', rater_name: 'Bernd Muster', observation: 'Ruhig am Ball', next_goal: 'Kreis' }],
})

function render(persona: string, canWrite: boolean) {
  return renderAsPersona(
    <Routes><Route path="/spielerentwicklung/spieler/:memberId" element={<SpielerEntwicklungDetailPage />} /></Routes>,
    persona,
    { route: '/spielerentwicklung/spieler/7', mocks: [{ url: '/members/7/development', data: DEV(canWrite) }] },
  )
}

describe('SpielerEntwicklungDetailPage', () => {
  test('Verlauf: ein Punkt je Runde, offene Runde vorläufig', async () => {
    render('trainer', true)
    expect(await screen.findByText('Ruhig am Ball')).toBeTruthy()
    const points = screen.getAllByTestId('chart-point')
    expect(points.map(p => p.getAttribute('data-status'))).toEqual(['closed', 'open'])
    expect(screen.getByText(/Letzte abgeschlossene Runde: Frühjahr/)).toBeTruthy()
    expect(screen.getByText('Rückraum Mitte')).toBeTruthy()
    await flushAsync()
  })

  test('Filter auf einen Bewertenden lädt mit rater', async () => {
    const spy = vi.spyOn(api, 'get')
    render('trainer', true)
    fireEvent.change(await screen.findByLabelText('Bewertungen anzeigen'), { target: { value: '2' } })
    await waitFor(() => expect(spy.mock.calls.some(c => c[0] === '/members/7/development' && (c[1]?.params as { rater?: string })?.rater === '2')).toBe(true))
    await flushAsync()
  })

  test('Profil bearbeiten nur mit can_write, Speichern sendet Positionen', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    render('trainer', true)
    fireEvent.click(await screen.findByRole('button', { name: 'Bearbeiten' }))
    fireEvent.change(screen.getByLabelText('Position 2 (optional)'), { target: { value: 'Kreis' } })
    fireEvent.click(screen.getByRole('button', { name: 'Profil speichern' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/members/7/development-profile', expect.objectContaining({
      positions: ['Rückraum Mitte', 'Kreis'], throwing_hand: 'links', current_goal: 'Sperren',
    })))
    await flushAsync()
  })

  test('nur lesend: kein Bearbeiten', async () => {
    render('trainer', false)
    await screen.findByText('Ruhig am Ball')
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).toBeNull()
    await flushAsync()
  })
})
