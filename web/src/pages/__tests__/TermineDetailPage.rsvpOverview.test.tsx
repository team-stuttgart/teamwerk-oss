/**
 * TermineDetailPage unter matchday: Rückmeldungen als Balken, Regeln des Termins als Symbole
 * daneben; ein Klick öffnet die Legende mit Zahlen und Regeln im Wortlaut. Klassisch bleiben
 * Badges und Zahlen-Chips.
 */
import { describe, test, expect, vi, afterEach } from 'vitest'
import { screen, within, fireEvent } from '@testing-library/react'
import { Routes, Route } from 'react-router-dom'
import TermineDetailPage from '../TermineDetailPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const SESSION_FIXTURE = {
  id: 1,
  date: '2020-06-17',
  start_time: '18:00',
  end_time: '19:30',
  status: 'active',
  team_id: 1,
  team_name: 'Test Team',
  confirmed_count: 2,
  declined_count: 1,
  maybe_count: 0,
  my_rsvp: null,
  note: '',
  cancel_reason: '',
  rsvp_default_players: 'confirmed',
  rsvp_default_extended: 'none',
  rsvp_require_reason: 1,
}

const ATTENDANCE_FIXTURE = [
  { member_id: 1, member_name: 'Max Mustermann', present: null, rsvp_status: 'confirmed', rsvp_is_default: true, reason: null },
  { member_id: 2, member_name: 'Erika Musterfrau', present: null, rsvp_status: 'confirmed', rsvp_is_default: false, reason: null },
  { member_id: 3, member_name: 'Moritz Muster', present: null, rsvp_status: 'declined', rsvp_is_default: false, reason: 'krank' },
  { member_id: 4, member_name: 'Paula Platzhalter', present: null, rsvp_status: null, rsvp_is_default: false, reason: null },
]

function renderPage() {
  renderAsPersona(
    <Routes>
      <Route path="/termine/:type/:id" element={<TermineDetailPage />} />
    </Routes>,
    'admin',
    {
      initialEntries: ['/termine/training/1'],
      mocks: [
        { url: /training-sessions\/1$/, data: SESSION_FIXTURE },
        { url: /training-sessions\/1\/attendances/, data: ATTENDANCE_FIXTURE },
      ],
    },
  )
}

describe('TermineDetailPage — Rückmelde-Übersicht', () => {
  afterEach(() => {
    delete document.documentElement.dataset.ui
  })

  test('matchday: Balken und Regel-Symbole statt Badges und Zahlen, Klick zeigt Legende', async () => {
    document.documentElement.dataset.ui = 'matchday'
    renderPage()
    await screen.findByText('Paula Platzhalter')
    await flushAsync()

    expect(screen.queryByText('Begründung bei Absage Pflicht')).toBeNull()
    expect(screen.queryByText(/standardmäßig zugesagt/)).toBeNull()

    const bar = screen.getByRole('button', { name: 'Rückmeldungen: 2 zugesagt, 1 abgesagt, 0 vielleicht, 1 keine Rückmeldung' })
    expect(screen.getByRole('button', { name: /^Regeln: Kader-Spieler: standardmäßig zugesagt, Absage nur mit Begründung$/ })).toBeTruthy()

    fireEvent.click(bar)
    const stand = screen.getByRole('list', { name: 'Stand' })
    expect(within(stand).getByText('zugesagt').parentElement).toHaveTextContent('2')
    expect(within(stand).getByText('keine Rückmeldung').parentElement).toHaveTextContent('1')
    const regeln = screen.getByRole('list', { name: 'Regeln' })
    expect(within(regeln).getByText('Absage nur mit Begründung')).toBeTruthy()
  })

  test('klassisch: Badges bleiben, keine Übersicht', async () => {
    renderPage()
    await screen.findByText('Paula Platzhalter')
    await flushAsync()

    expect(screen.getByText('Begründung bei Absage Pflicht')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /^Rückmeldungen:/ })).toBeNull()
  })
})
