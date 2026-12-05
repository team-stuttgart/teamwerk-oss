/**
 * Change spielerentwicklung-integration: Entwicklung in Mein Team (B),
 * Startseite (B), Termin-Detail (C) und Bewertungsmatrix (C). Spieler und
 * Eltern sehen nichts davon (Variante D verworfen).
 */
import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import { Routes, Route } from 'react-router-dom'
import MeinTeamPage from '../MeinTeamPage'
import DashboardPage from '../DashboardPage'
import TermineDetailPage from '../TermineDetailPage'
import AssessmentSheet from '../../components/development/AssessmentSheet'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../../hooks/useChatEvents', () => ({ useChatEvents: vi.fn() }))
vi.mock('../../components/PersonChip', () => ({
  default: ({ name }: { name: string }) => <span>{name}</span>,
}))

afterEach(() => vi.restoreAllMocks())

const TEAMS = [{ id: 17, name: 'C-Jugend', display_short: 'mC', display_long: 'C-Jugend männlich' }]
const ROSTER = {
  team: { id: 17, name: 'C-Jugend', display_long: 'C-Jugend männlich' },
  trainers: [], parents: [], extended_players: [], extended_parents: [],
  players: [{ userId: 0, name: 'Max Mustermann', jerseyNumber: 7, memberId: 7 }],
}
const KADER_ROUNDS = {
  kader: { id: 4, name: 'C-Jugend männlich', kind: 'team' },
  rounds: [
    { id: 2, kader_id: 4, kader_name: 'C-Jugend', title: 'Herbst', held_on: '2026-11-01', status: 'open', closed_at: null, assessments: 1, assessed_players: 1 },
    { id: 1, kader_id: 4, kader_name: 'C-Jugend', title: 'Frühjahr', held_on: '2026-03-01', status: 'closed', closed_at: '2026-03-05', assessments: 2, assessed_players: 1 },
  ],
  players: [{
    member_id: 7, name: 'Max Mustermann', jersey_number: 7, extended: false, position: 'Kreisläufer', assessments: 1,
    average: 6.5, previous_average: 5.0, own_assessed: true, current_goal: 'Sperren stellen',
  }],
  can_write: true,
  latest_round_id: 2,
}

function meinTeam(persona: string) {
  return renderAsPersona(<MeinTeamPage />, persona, {
    mocks: [
      { url: '/teams/my', data: TEAMS },
      { url: '/teams/17/roster', data: ROSTER },
      { url: '/player-development/kader', data: { items: [{ id: 4, team_id: 17, name: 'C-Jugend männlich', players: 1, open_rounds: 1, can_write: true }] } },
      { url: '/kader/4/development-rounds', data: KADER_ROUNDS },
    ],
  })
}

describe('Mein Team — Reiter Entwicklung', () => {
  test('Trainer: Reiter mit offener Runde, Trend und Ziel; Akte-Link am Namen', async () => {
    meinTeam('trainer')
    fireEvent.click(await screen.findByRole('tab', { name: 'Entwicklung' }))
    expect(await screen.findByText('Ziel: Sperren stellen')).toBeTruthy()
    expect(screen.getByText('du: 1 von 1 bewertet')).toBeTruthy()
    expect(screen.getByLabelText('besser als die Vorrunde')).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Team' }))
    expect(screen.getByRole('link', { name: 'Spielerakte Max Mustermann' }).getAttribute('href')).toBe('/spieler/7')
    await flushAsync()
  })

  test('Spieler und Eltern: kein Reiter, keine Akte-Links, keine Kaderabfrage', async () => {
    for (const persona of ['spieler', 'elternteil']) {
      const spy = vi.spyOn(api, 'get')
      const { unmount } = meinTeam(persona)
      expect(await screen.findByText('Max Mustermann')).toBeTruthy()
      expect(screen.queryByRole('tab', { name: 'Entwicklung' })).toBeNull()
      expect(screen.queryByRole('link', { name: /Spielerakte/ })).toBeNull()
      expect(spy.mock.calls.some(c => c[0] === '/player-development/kader')).toBe(false)
      unmount()
      spy.mockRestore()
    }
    await flushAsync()
  })
})

describe('Startseite — Karte Spielerentwicklung', () => {
  const DASH = { currentSeason: null, meineTermine: [], meineDienste: null, carpoolingConfirmed: [], carpoolingOpenGroups: [], events: [] }

  test('offene Runde mit eigenem Fortschritt und Link auf die Runde', async () => {
    renderAsPersona(<DashboardPage />, 'trainer', {
      mocks: [{ url: '/dashboard', data: { ...DASH, developmentRounds: [
        { roundId: 2, kaderId: 4, teamId: 17, kaderName: 'C-Jugend männlich', title: 'Herbst', heldOn: '2026-11-01', ownAssessed: 3, players: 14 },
      ] } }],
    })
    const header = await screen.findByRole('button', { name: /Spielerentwicklung/ })
    if (header.getAttribute('aria-expanded') !== 'true') fireEvent.click(header)
    expect(await screen.findByText('Runde offen · du: 3 von 14 bewertet')).toBeTruthy()
    expect(screen.getByRole('link', { name: /C-Jugend männlich · Herbst/ }).getAttribute('href')).toBe('/mein-team?team=17&tab=entwicklung&runde=2')
    await flushAsync()
  })

  test('ohne offene Runde keine Karte', async () => {
    renderAsPersona(<DashboardPage />, 'spieler', { mocks: [{ url: '/dashboard', data: { ...DASH, developmentRounds: [] } }] })
    await screen.findByRole('button', { name: /Meine Termine/ })
    expect(screen.queryByRole('button', { name: /Spielerentwicklung/ })).toBeNull()
    await flushAsync()
  })
})

describe('Termin-Detail — Notizen und Ziele', () => {
  const SESSION = {
    id: 1, date: '2020-06-17', start_time: '18:00', end_time: '19:30', status: 'active', team_id: 1, team_name: 'C-Jugend',
    confirmed_count: 1, declined_count: 1, maybe_count: 0, my_rsvp: null, note: '', cancel_reason: '',
    rsvp_default_players: 'none', rsvp_default_extended: 'none', rsvp_require_reason: 0, attendance_tracked: false,
  }
  const ATT = [
    { member_id: 7, member_name: 'Max Mustermann', present: null, rsvp_status: 'confirmed', reason: null },
    { member_id: 8, member_name: 'Erika Musterfrau', present: null, rsvp_status: 'declined', reason: null },
  ]
  function detail(persona: string) {
    return renderAsPersona(
      <Routes><Route path="/termine/:type/:id" element={<TermineDetailPage />} /></Routes>,
      persona,
      { initialEntries: ['/termine/training/1'], mocks: [
        { url: /training-sessions\/1$/, data: SESSION },
        { url: /training-sessions\/1\/attendances/, data: ATT },
        { url: /training-sessions\/1\/development-goals/, data: { items: [{ member_id: 7, name: 'Max Mustermann', goal: 'Sperren stellen', present: false }], attendance_tracked: false } },
      ] },
    )
  }

  test('Trainer: Ziele der Anwesenden und Notiz nur für Zugesagte, mit Training', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 1 } })
    detail('trainer')
    expect(await screen.findByText(/Sperren stellen/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Notizen zu Spielern/ }))
    expect(screen.queryByRole('button', { name: 'Notiz zu Erika Musterfrau' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Notiz zu Max Mustermann' }))
    fireEvent.change(await screen.findByLabelText('Beobachtung'), { target: { value: 'Starke Abwehr' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/members/7/development-notes', expect.objectContaining({ text: 'Starke Abwehr', training_session_id: 1 })))
    await flushAsync()
  })

  test('Spieler: weder Ziele noch Notizen', async () => {
    detail('spieler')
    await screen.findAllByText('Max Mustermann')
    await flushAsync()
    expect(screen.queryByText('Ziele der Anwesenden')).toBeNull()
    expect(screen.queryByRole('button', { name: /Notizen zu Spielern/ })).toBeNull()
  })
})

describe('Bewertungsmatrix — Seit der letzten Runde', () => {
  test('zeigt Training, ehrlich fehlende Spielstatistik, Eigentraining und Notizen', async () => {
    renderAsPersona(<AssessmentSheet roundId={2} memberId={7} onClose={() => {}} />, 'trainer', { mocks: [
      { url: '/development-rounds/2/players/7', data: {
        round: KADER_ROUNDS.rounds[0], member: { id: 7, name: 'Max Mustermann' }, competencies: [], raters: [], averages: {}, overall: null, can_rate: true,
      } },
      { url: '/development-rounds/2/players/7/context', data: {
        since: '2026-03-01', until: '2026-11-01', trainings: { attended: 18, total: 21 }, games: null,
        diary: { sessions: 3, minutes: 270 },
        notes: [{ id: 1, member_id: 7, kader_id: 4, kader_name: '', noted_on: '2026-10-02', text: 'Gutes Timing', competency_id: null, competency: 'Abwehr', training_session_id: null, game_id: null, event: '', author_name: 'Bernd Muster', own: true, updated_at: null }],
      } },
    ] })
    expect(await screen.findByText('Training 18 von 21')).toBeTruthy()
    expect(screen.getByText('keine Spielstatistik')).toBeTruthy()
    expect(screen.getByText('Eigentraining 3× · 4,5 Std.')).toBeTruthy()
    expect(screen.getByText(/Gutes Timing/)).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Spielerakte Max Mustermann' }).getAttribute('href')).toBe('/spieler/7')
    await flushAsync()
  })
})
