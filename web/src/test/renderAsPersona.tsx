import { act, render, type RenderResult } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import type { ReactNode } from 'react'
import { AuthContext, type AuthCtx, type User } from '../contexts/AuthContext'
import { PersonContactProvider } from '../contexts/PersonContactContext'
import { type Persona, personaById } from './personas'
import { setupApiMock, type MockEntry } from './apiMock'
import personaRights from './personaRights.generated.json'
import clubFunctionOptions from './clubFunctionOptions.generated.json'

/**
 * Flush pending microtasks and effect-driven state updates.
 * Use after renderAsPersona() in tests whose component triggers fetches in useEffect —
 * otherwise React emits "not wrapped in act(...)" warnings when those promises resolve
 * after the test has already asserted.
 */
export async function flushAsync(): Promise<void> {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

// Eigenschaften der Funktionen aus dem Seed-Katalog (wie die Claims fx/tf).
const CATALOG = clubFunctionOptions as { key: string; scope: string; is_player: boolean }[]

function personaToUser(p: Persona): User {
  const fns = CATALOG.filter(f => p.clubFunctions.includes(f.key))
  return {
    id: 1,
    email: `${p.id}@test.local`,
    role: p.role,
    clubFunctions: p.clubFunctions,
    isParent: p.isParent,
    isPlayer: fns.some(f => f.is_player),
    hasTeamFunction: fns.some(f => f.scope === 'mannschaft'),
  }
}

// Capabilities und Navigation je Persona stammen aus Seed und Policy des
// Backends (internal/permissions/persona_fixture_test.go erzeugt die Datei) —
// dieselben Werte wie GET /api/me, keine TypeScript-Kopie der Regeln.
const RIGHTS = personaRights as Record<string, { capabilities: string[]; navRoutes: string[] }>

function personaCapabilities(p: Persona): string[] {
  const r = RIGHTS[p.id]
  if (!r) throw new Error(`personaRights.generated.json kennt Persona ${p.id} nicht`)
  return r.capabilities
}

function personaNavRoutes(p: Persona): string[] {
  const r = RIGHTS[p.id]
  if (!r) throw new Error(`personaRights.generated.json kennt Persona ${p.id} nicht`)
  return r.navRoutes
}

function makeCtx(user: User, capabilities: string[], navRoutes: string[]): AuthCtx {
  return {
    user,
    loading: false,
    impersonating: null,
    mapsProvider: 'auto',
    setMapsProvider: () => {},
    capabilities,
    hasCapability: (cap: string) => capabilities.includes(cap),
    navRoutes,
    passwordChangeRecommended: false,
    dismissPasswordChangeHint: () => {},
    keepAlive: () => {},
    login: async () => {},
    logout: async () => {},
    startImpersonation: async () => {},
    stopImpersonation: async () => {},
  }
}

interface RenderOptions {
  route?: string
  initialEntries?: string[]
  /** Extra API mock entries registered before the catch-all. */
  mocks?: MockEntry[]
  /** Überschreibt Felder des Auth-Kontexts (z. B. `user` mit Admin-Rolle). */
  ctx?: Partial<AuthCtx>
}

export function renderAsPersona(
  ui: ReactNode,
  personaId: string,
  options: RenderOptions = {},
): RenderResult {
  const { route = '/', initialEntries, mocks } = options
  setupApiMock(mocks)
  const persona = personaById(personaId)
  const ctx = { ...makeCtx(personaToUser(persona), personaCapabilities(persona), personaNavRoutes(persona)), ...options.ctx }

  return render(
    <AuthContext.Provider value={ctx}>
      <PersonContactProvider>
        <MemoryRouter initialEntries={initialEntries ?? [route]}>
          {ui}
        </MemoryRouter>
      </PersonContactProvider>
    </AuthContext.Provider>,
  )
}

export function renderAsPersonaNoRouter(
  ui: ReactNode,
  personaId: string,
  options: Pick<RenderOptions, 'mocks'> = {},
): RenderResult {
  setupApiMock(options.mocks)
  const persona = personaById(personaId)
  const ctx = makeCtx(personaToUser(persona), personaCapabilities(persona), personaNavRoutes(persona))

  return render(
    <AuthContext.Provider value={ctx}>
      <PersonContactProvider>
        {ui}
      </PersonContactProvider>
    </AuthContext.Provider>,
  )
}
