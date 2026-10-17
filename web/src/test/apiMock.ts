import MockAdapter from 'axios-mock-adapter'
import { api, clearReferenceCache } from '../lib/api'
import { resetClubFunctionsCache } from '../hooks/useClubFunctions'
import clubFunctionOptions from './clubFunctionOptions.generated.json'

let mock: MockAdapter | null = null

const DEFAULT_ME = {
  id: 1,
  email: 'test@test.local',
  name: 'Test User',
  club_functions: [],
  is_parent: false,
  children: [],
}

export interface MockEntry {
  method?: 'get' | 'post' | 'put' | 'delete' | 'any'
  url: string | RegExp
  data: unknown
}

export function setupApiMock(extra?: MockEntry[]): MockAdapter {
  if (mock) mock.restore()
  clearReferenceCache()
  resetClubFunctionsCache()
  mock = new MockAdapter(api, { onNoMatch: 'passthrough' })
  // Extra handlers come BEFORE the catch-all so they take priority.
  for (const { method = 'get', url, data } of extra ?? []) {
    const m = method === 'any' ? mock.onAny(url) : mock.onGet(url)
    m.reply(200, data)
  }
  mock.onGet('/profile/me').reply(200, DEFAULT_ME)
  // Vereinsfunktionen wie auf einer frisch migrierten DB (Seed, aus Go erzeugt).
  mock.onGet('/club-functions/options').reply(200, clubFunctionOptions)
  mock.onAny().reply(200, [])
  return mock
}

export function resetApiMock() {
  if (mock) {
    mock.reset()
    clearReferenceCache()
    resetClubFunctionsCache()
    mock.onGet('/profile/me').reply(200, DEFAULT_ME)
    mock.onGet('/club-functions/options').reply(200, clubFunctionOptions)
    mock.onAny().reply(200, [])
  }
}

export function getApiMock(): MockAdapter {
  if (!mock) return setupApiMock()
  return mock
}
