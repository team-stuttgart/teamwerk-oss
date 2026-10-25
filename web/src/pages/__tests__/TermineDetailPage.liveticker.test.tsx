/**
 * TermineDetailPage — Live-Ticker (liveticker-ergebnis): läuft das Spiel und
 * kennt der Server ein Token, liefert er `live_ticker_url`; die Seite zeigt nur
 * den Link zur Homepage, keine eigene Ticker-Ansicht.
 */
import { describe, test, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import { Routes, Route } from 'react-router-dom'
import TermineDetailPage from '../TermineDetailPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function renderDetail(extra: Record<string, unknown>) {
  renderAsPersona(
    <Routes><Route path="/termine/:type/:id" element={<TermineDetailPage />} /></Routes>,
    'spieler',
    {
      initialEntries: ['/termine/spiel/31'],
      mocks: [
        {
          url: /\/games\/31$/,
          data: {
            game: {
              id: 31, date: '2099-10-11', time: '15:00', opponent: 'SG Rebenstadt',
              event_type: 'auswärts', is_home: false, season_id: 1,
              rsvp_default_players: 'none', rsvp_default_extended: 'none', rsvp_require_reason: 0,
              teams: [{ id: 100, name: 'mB1', display_short: 'mB1', display_long: 'mB1' }],
              can: { edit: false, delete: false, manage_lineup: false },
              ...extra,
            },
          },
        },
        { url: /\/games\/31\/participants/, data: { items: [{ member_id: 1, member_name: 'Jonas Musterkeller', is_extended: false, rsvp_status: 'confirmed', team_id: 100 }], hidden_team_ids: [] } },
      ],
    },
  )
}

describe('TermineDetailPage — Live-Ticker', () => {
  test('zeigt den Link, sobald der Server eine Adresse liefert', async () => {
    renderDetail({ live_ticker_url: 'https://example.org/liveticker?token=abc' })
    await screen.findByText('Jonas Musterkeller')
    await flushAsync()
    expect(screen.getByRole('link', { name: 'Live-Ticker' })).toHaveAttribute('href', 'https://example.org/liveticker?token=abc')
  })

  test('ohne Adresse (vor Anpfiff, ohne Token) kein Link', async () => {
    renderDetail({})
    await screen.findByText('Jonas Musterkeller')
    await flushAsync()
    expect(screen.queryByRole('link', { name: 'Live-Ticker' })).toBeNull()
  })
})
