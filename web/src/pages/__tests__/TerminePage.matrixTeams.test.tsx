/**
 * Tabellenansicht auf /termine: die Mannschaftsauswahl bietet nur Mannschaften
 * an, deren Rückmelde-Matrix der Nutzer lesen darf
 * (GET /api/teams?scope=rsvp-matrix, Change rechte-katalog-bereinigen).
 */
import { describe, test, expect, vi } from 'vitest'
import { screen, within, waitFor } from '@testing-library/react'
import TerminePage from '../TerminePage'
import { renderAsPersona } from '../../test/renderAsPersona'
import { getApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const team = (id: number, short: string, long: string) => ({
  id, name: short, age_class: 'C', gender: 'm', team_number: id, group_count: 2, is_active: true,
  display_short: short, display_long: long,
})
const TEAM_A = team(1, 'mC1', 'C-Jugend männlich 1')
const TEAM_B = team(2, 'mC2', 'C-Jugend männlich 2')

const baseMocks = [
  { url: '/seasons/active', data: { start_date: '2025-08-01', end_date: '2026-07-31' } },
  { url: '/teams', data: [TEAM_A, TEAM_B] },
]

describe('TerminePage — Mannschaftsauswahl der Tabelle', () => {
  test('bietet nur Mannschaften mit lesbarer Matrix an', async () => {
    renderAsPersona(<TerminePage />, 'vorstand', {
      route: '/termine?view=tabelle',
      mocks: [
        { url: /\/teams\?scope=rsvp-matrix/, data: [TEAM_A] },
        { url: /\/teams\/1\/rsvp-matrix/, data: { team_id: 1, team_name: 'C-Jugend männlich 1', events: [], members: [] } },
        ...baseMocks,
      ],
    })
    const select = await screen.findByRole('combobox', { name: 'Mannschaft' })
    const options = within(select).getAllByRole('option').map(o => o.textContent)
    expect(options).toHaveLength(1)
    expect(options[0]).toContain('mC1')
    await waitFor(() =>
      expect(getApiMock().history.get.some(r => r.url?.startsWith('/teams/1/rsvp-matrix'))).toBe(true))
    expect(getApiMock().history.get.some(r => r.url?.startsWith('/teams/2/rsvp-matrix'))).toBe(false)
  })

  test('leere Liste: Hinweis statt Matrix-Anfrage', async () => {
    renderAsPersona(<TerminePage />, 'vorstand', {
      route: '/termine?view=tabelle',
      mocks: [
        { url: /\/teams\?scope=rsvp-matrix/, data: [] },
        ...baseMocks,
      ],
    })
    expect(await screen.findByText('Keine Mannschaft verfügbar.')).toBeInTheDocument()
    expect(getApiMock().history.get.some(r => r.url?.includes('/rsvp-matrix'))).toBe(false)
  })
})
