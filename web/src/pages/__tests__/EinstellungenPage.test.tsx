/**
 * Einstellungen: Übersicht mit Kacheln je Recht, Bereichsseiten mit Reitern je
 * Capability, Umleitung alter Links (Change menue-einstellungen-system).
 * Rechte je Persona aus personaRights.generated.json (policy.NavFor).
 */
import { describe, test, expect, vi } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { Route, Routes, useLocation } from 'react-router-dom'
import EinstellungenPage from '../EinstellungenPage'
import EinstellungenBereichPage from '../EinstellungenBereichPage'
import LegacyRedirect from '../../components/LegacyRedirect'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { LEGACY_ROUTES, redirectTarget } from '../../lib/settingsAreas'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const ALLE = ['Verein', 'Mitglieder', 'Funktionen und Rechte', 'Dienste', 'Finanzen', 'Spielerentwicklung']

const KACHELN: Record<string, string[]> = {
  admin: ALLE,
  // Vorstand trägt im Seed keine Spielerentwicklung.
  vorstand: ['Verein', 'Mitglieder', 'Funktionen und Rechte', 'Dienste', 'Finanzen'],
  kassierer: ['Finanzen'],
  sportliche_leitung: ['Spielerentwicklung'],
  trainer: [],
  spieler: [],
}

function Where() {
  const loc = useLocation()
  return <div data-testid="where">{loc.pathname + loc.search}</div>
}

describe('EinstellungenPage — Kacheln je Recht', () => {
  test.each(Object.entries(KACHELN))('Persona %s', async (persona, want) => {
    renderAsPersona(<EinstellungenPage />, persona, { route: '/einstellungen' })
    await flushAsync()
    for (const label of ALLE) {
      const tile = screen.queryByRole('heading', { name: label })
      expect(Boolean(tile), `${persona}: ${label}`).toBe(want.includes(label))
    }
  })

  test('Kachel verlinkt auf den Bereich', async () => {
    renderAsPersona(<EinstellungenPage />, 'kassierer', { route: '/einstellungen' })
    await flushAsync()
    expect(screen.getByRole('heading', { name: 'Finanzen' }).closest('a')?.getAttribute('href')).toBe('/einstellungen/finanzen')
  })

  test('alter Reiter ?tab=bewirtung landet in Dienste → Heimspieltage', async () => {
    renderAsPersona(
      <Routes>
        <Route path="/einstellungen" element={<EinstellungenPage />} />
        <Route path="/einstellungen/dienste" element={<Where />} />
      </Routes>,
      'vorstand', { route: '/einstellungen?tab=bewirtung' },
    )
    await flushAsync()
    expect(screen.getByTestId('where').textContent).toBe('/einstellungen/dienste?tab=heimspieltage')
  })
})

describe('EinstellungenBereichPage — Reiter je Capability', () => {
  test('Kassierer: Finanzen mit Stammdaten, Beiträgen und Tresor', async () => {
    renderAsPersona(<EinstellungenBereichPage area="finanzen" />, 'kassierer', {
      route: '/einstellungen/finanzen',
      mocks: [{ url: /\/club/, data: {} }],
    })
    await flushAsync()
    for (const label of ['Stammdaten', 'Beiträge', 'Tresor']) {
      expect(screen.getByRole('tab', { name: label })).toBeTruthy()
    }
  })

  test('Vorstand: Dienste mit Diensttypen, Vorlagen, Heimspieltagen und Motivation', async () => {
    renderAsPersona(<EinstellungenBereichPage area="dienste" />, 'vorstand', { route: '/einstellungen/dienste?tab=heimspieltage' })
    await flushAsync()
    for (const label of ['Diensttypen', 'Vorlagen', 'Heimspieltage', 'Dienst-Motivation']) {
      expect(screen.getByRole('tab', { name: label })).toBeTruthy()
    }
    expect(screen.getByRole('tab', { name: 'Heimspieltage' }).getAttribute('aria-selected')).toBe('true')
    await waitFor(() => expect(screen.getByRole('heading', { name: 'Ausrichter' })).toBeTruthy())
  })
})

describe('Umleitung alter Pfade', () => {
  test('/diensttypen → /einstellungen/dienste', async () => {
    expect(LEGACY_ROUTES['/diensttypen']).toBe('/einstellungen/dienste?tab=diensttypen')
    renderAsPersona(
      <Routes>
        <Route path="/diensttypen" element={<LegacyRedirect to={LEGACY_ROUTES['/diensttypen']} />} />
        <Route path="/einstellungen/dienste" element={<Where />} />
      </Routes>,
      'vorstand', { route: '/diensttypen' },
    )
    await flushAsync()
    expect(screen.getByTestId('where').textContent).toBe('/einstellungen/dienste?tab=diensttypen')
  })

  test('jede alte Seite hat ein Ziel unter den neuen Pfaden', () => {
    for (const from of ['/diensttypen', '/dienstplan-vorlagen', '/veranstaltungsorte', '/vereinsfunktionen', '/tresor', '/wartung', '/protokoll', '/spielerentwicklung']) {
      expect(LEGACY_ROUTES[from], from).toMatch(/^\/(einstellungen|system|mein-team)/)
    }
  })

  test('Query-String des alten Aufrufs bleibt erhalten', () => {
    expect(redirectTarget('/einstellungen/dienste?tab=vorlagen', '?x=1&tab=alt')).toBe('/einstellungen/dienste?tab=vorlagen&x=1')
    expect(redirectTarget('/mein-team', '?kader=3&runde=7')).toBe('/mein-team?kader=3&runde=7')
  })
})
