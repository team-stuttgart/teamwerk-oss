/**
 * NavRoute permission matrix — verifiziert, dass NavRoute pro Persona
 * rendert (✅) oder auf "/" umleitet (➜).
 *
 * NavRoute öffnet eine Seite, wenn GET /api/me den Navigationseintrag liefert
 * (policy.NavFor über Rechte-Blöcke). Die Erwartungen sind die Rollenlisten,
 * die App.tsx bis vereinsfunktionen-rechte über RoleRoute prüfte — der Test
 * beweist, dass der Wechsel auf Navigationseinträge für die Seed-Personas
 * nichts verschiebt.
 *
 * Backend-Äquivalent: internal/permissions/matrix_test.go
 */
import { describe, test, expect } from 'vitest'
import { screen } from '@testing-library/react'
import { NavRoute } from '../App'
import { renderAsPersona } from '../test/renderAsPersona'
import { PERSONAS } from '../test/personas'

const PageStub = ({ name }: { name: string }) => (
  <div data-testid={name}>{name}</div>
)

interface GatedRoute {
  route: string
  allowedIds: string[]
}

const VORSTAND = ['admin', 'vorstand', 'vorstand_elternteil']
const KASSIERER_LIKE = [...VORSTAND, 'kassierer']
const TRAINER_LIKE = ['admin', 'trainer', 'trainer_elternteil', 'sportliche_leitung', 'sportliche_leitung_elternteil']
const STAFF = [...TRAINER_LIKE, 'vorstand', 'vorstand_elternteil']

const GATED_ROUTES: GatedRoute[] = [
  { route: '/mitglieder', allowedIds: KASSIERER_LIKE },
  // Übersicht mit irgendeinem Bereich; sportliche Leitung über Spielerentwicklung.
  { route: '/einstellungen', allowedIds: [...KASSIERER_LIKE, 'sportliche_leitung', 'sportliche_leitung_elternteil'] },
  { route: '/einstellungen/finanzen', allowedIds: KASSIERER_LIKE },
  { route: '/einstellungen/verein', allowedIds: VORSTAND },
  { route: '/einstellungen/mitglieder', allowedIds: VORSTAND },
  { route: '/einstellungen/dienste', allowedIds: VORSTAND },
  { route: '/einstellungen/spielerentwicklung', allowedIds: ['admin', 'sportliche_leitung', 'sportliche_leitung_elternteil'] },
  { route: '/beitragslauf', allowedIds: KASSIERER_LIKE },
  { route: '/nutzer', allowedIds: VORSTAND },
  { route: '/kader', allowedIds: STAFF },
  { route: '/uebungsgruppen', allowedIds: STAFF },
  { route: '/anwesenheit', allowedIds: STAFF },
  { route: '/trainingstagebuch', allowedIds: STAFF },
  // Das eigene Tagebuch ist persönlich: kein Admin-Bypass, nur „zählt als Spieler“.
  { route: '/profil/trainingstagebuch', allowedIds: ['spieler'] },
  { route: '/spielberichte/pruefen', allowedIds: [...VORSTAND, 'medien'] },
  // Pflegerecht Vereinsfunktionen: admin und die Funktion vorstand (E6).
  { route: '/einstellungen/funktionen', allowedIds: VORSTAND },
  { route: '/system/wartung', allowedIds: ['admin'] },
  { route: '/system/protokoll', allowedIds: ['admin'] },
]

describe('NavRoute — Permission-Matrix', () => {
  for (const route of GATED_ROUTES) {
    describe(route.route, () => {
      test.each(PERSONAS)('Persona $id', (persona) => {
        const testId = `page-${route.route.replace(/[^a-z0-9]/gi, '_')}`
        renderAsPersona(
          <NavRoute route={route.route}>
            <PageStub name={testId} />
          </NavRoute>,
          persona.id,
          { route: '/test' },
        )

        if (route.allowedIds.includes(persona.id)) {
          expect(screen.getByTestId(testId)).toBeInTheDocument()
        } else {
          expect(screen.queryByTestId(testId)).not.toBeInTheDocument()
        }
      })
    })
  }
})
