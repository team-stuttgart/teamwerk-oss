import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import { Route, Routes } from 'react-router-dom'
import SpielerAktePage from '../SpielerAktePage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

afterEach(() => vi.restoreAllMocks())

const DEV = (canWrite: boolean) => ({
  member: { id: 7, name: 'Max Mustermann' },
  profile: {
    strengths: 'Übersicht',
    development_areas: '', current_goal: 'Sperren', updated_by_name: 'Bernd Muster', updated_at: '2026-10-02 10:00:00',
  },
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
  rounds: [
    { round_id: 1, title: 'Frühjahr', held_on: '2026-03-01', status: 'closed', kader_name: 'C-Jugend', season_name: '2025/26', average: 5 },
    { round_id: 2, title: 'Herbst', held_on: '2026-10-01', status: 'open', kader_name: 'C-Jugend', season_name: '2026/27', average: 8 },
  ],
  competency_series: [
    { competency_id: 1, label: 'Passqualität', archived: false, points: [
      { round_id: 1, scores: { '1': 5 }, average: 5 },
      { round_id: 2, scores: { '1': 9, '2': 7 }, average: 8 },
    ] },
  ],
  rater_series: [
    { user_id: 1, points: [{ round_id: 1, average: 5 }, { round_id: 2, average: 9 }] },
    { user_id: 2, points: [{ round_id: 2, average: 7 }] },
  ],
})

const NOTES = { items: [
  { id: 3, member_id: 7, kader_id: 1, kader_name: 'C-Jugend', noted_on: '2026-11-20', text: 'Gute Abwehrarbeit', competency_id: null, competency: '',
    training_session_id: 5, game_id: null, event: 'Training', author_name: 'Bernd Muster', own: true, updated_at: null },
] }

function render(persona: string, canWrite: boolean, tab = 'entwicklung', extra: { url: string; data: unknown }[] = []) {
  return renderAsPersona(
    <Routes><Route path="/spieler/:memberId" element={<SpielerAktePage />} /></Routes>,
    persona,
    { route: `/spieler/7?tab=${tab}`, mocks: [
      { url: '/members/7/development', data: DEV(canWrite) },
      { url: '/members/7/development-notes', data: NOTES },
      // Positionen und Wurfhand: Sportprofil am Mitglied (spielerentwicklung-integriert).
      { url: '/members/7/sport-profile', data: { positions: ['Rückraum Mitte'], throwing_hand: 'links', can_edit: canWrite } },
      { url: '/members/positions', data: { positions: [{ name: 'Rückraum Mitte', short: 'RM' }, { name: 'Kreisläufer', short: 'KL' }], throwing_hands: [] } },
      ...extra,
    ] },
  )
}

describe('SpielerAktePage — Reiter Entwicklung', () => {
  test('Verlauf: ein Punkt je Runde, offene Runde vorläufig', async () => {
    render('trainer', true)
    expect(await screen.findByText('Ruhig am Ball')).toBeTruthy()
    // Erstes Diagramm: Durchschnitt im Verlauf (danach die Kompetenzen).
    const points = screen.getAllByTestId('chart-point').slice(0, 2)
    expect(points.map(p => p.getAttribute('data-status'))).toEqual(['closed', 'open'])
    expect(screen.getByText(/Letzte abgeschlossene Runde: Frühjahr/)).toBeTruthy()
    expect((await screen.findAllByText('Rückraum Mitte')).length).toBeGreaterThan(0)
    await flushAsync()
  })

  test('Legende blendet einen Bewertenden in allen Diagrammen aus, der Schnitt bleibt', async () => {
    const spy = vi.spyOn(api, 'get')
    render('trainer', true)
    await screen.findByText('Ruhig am Ball')
    const lines = () => screen.getAllByTestId('rater-line').map(l => l.getAttribute('data-rater'))
    // Durchschnitt im Verlauf + Passqualität: je zwei Bewertende.
    expect(lines()).toEqual(['1', '2', '1', '2'])
    const points = screen.getAllByTestId('chart-point').length
    fireEvent.click(screen.getByRole('button', { name: /Bernd Muster/ }))
    expect(lines()).toEqual(['1', '1'])
    expect(screen.getAllByTestId('chart-point')).toHaveLength(points)
    // Kein Neuladen mit Filter: die Legende filtert im Browser.
    expect(spy.mock.calls.some(c => c[0] === '/members/7/development' && c[1] !== undefined)).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: /Bernd Muster/ }))
    expect(lines()).toEqual(['1', '2', '1', '2'])
    await flushAsync()
  })

  test('Kompetenz im Verlauf: Detail mit Tabelle', async () => {
    render('trainer', true)
    await screen.findByText('Ruhig am Ball')
    fireEvent.click(screen.getByRole('button', { name: 'Passqualität' }))
    const dialog = await screen.findByRole('dialog')
    expect(dialog.textContent).toContain('Bewertet von')
    expect(screen.getAllByTestId('trend-row')).toHaveLength(2)
    await flushAsync()
  })

  test('Profil bearbeiten nur mit can_write, Speichern sendet keine Positionen', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: null })
    render('trainer', true)
    await screen.findByText('Ruhig am Ball')
    // Erster „Bearbeiten“: Sportprofil; der Profil-Knopf steht im Kartenkopf.
    const buttons = await screen.findAllByRole('button', { name: 'Bearbeiten' })
    fireEvent.click(buttons[0])
    fireEvent.click(await screen.findByRole('button', { name: 'Profil speichern' }))
    await waitFor(() => expect(put).toHaveBeenCalledWith('/members/7/development-profile', {
      strengths: 'Übersicht', development_areas: '', current_goal: 'Sperren',
    }))
    await flushAsync()
  })

  test('nur lesend: kein Bearbeiten', async () => {
    render('trainer', false)
    await screen.findByText('Ruhig am Ball')
    expect(screen.queryByRole('button', { name: 'Bearbeiten' })).toBeNull()
    await flushAsync()
  })
})

describe('SpielerAktePage — Akte', () => {
  test('Reiter nur für antwortende Endpunkte; Überblick aus genau diesen Zahlen', async () => {
    render('trainer', true, 'ueberblick', [
      { url: '/members/7/attendance-stats', data: { season_id: 2, counts: { training_present: 18, training_missed: 2, training_excused: 1 }, events: [] } },
      { url: '/members/7/training-diary', data: { items: [{ id: 1, season_id: 2, trained_on: '2026-11-01', kind: 'lauf', kind_custom: null, duration_min: 90, rpe: 5, note: null }] } },
    ])
    expect(await screen.findByText('86 %')).toBeTruthy()
    expect(screen.getByText('1,5 Std.')).toBeTruthy()
    expect(screen.getByText('Sperren')).toBeTruthy()
    const tabs = screen.getAllByRole('tab').map(t => t.textContent)
    expect(tabs).toEqual(['Überblick', 'Anwesenheit', 'Tagebuch', 'Entwicklung'])
    await flushAsync()
  })

  test('ohne Zugriff auf die Entwicklung: kein Zugriff (Spieler, Eltern)', async () => {
    for (const persona of ['spieler', 'elternteil']) {
      const real = api.get.bind(api)
      const spy = vi.spyOn(api, 'get').mockImplementation(((url: string, cfg?: object) =>
        url === '/members/7/development'
          ? Promise.reject(Object.assign(new Error('404'), { response: { status: 404 } }))
          : real(url, cfg)) as typeof api.get)
      const { unmount } = render(persona, false, 'ueberblick')
      expect(await screen.findByText('Kein Zugriff auf diese Spielerakte.')).toBeTruthy()
      expect(screen.queryByText('Sperren')).toBeNull()
      unmount()
      spy.mockRestore()
    }
    await flushAsync()
  })

  test('Notizen: eigene mit Bearbeiten, neue Notiz geht an den Spieler', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 9 } })
    render('trainer', true)
    expect(await screen.findByText('Gute Abwehrarbeit')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Notiz bearbeiten' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Notiz$/ }))
    fireEvent.change(await screen.findByLabelText('Beobachtung'), { target: { value: 'Sperren geübt' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/members/7/development-notes', expect.objectContaining({ text: 'Sperren geübt', competency_id: null })))
    await flushAsync()
  })
})
