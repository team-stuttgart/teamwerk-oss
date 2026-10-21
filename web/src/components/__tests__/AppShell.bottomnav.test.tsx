/**
 * Tab-Leiste unten in der Variante „matchday“ (Change ui-matchday,
 * specs/mobile-navigation): nur mit data-ui="matchday" UND unter 640 px.
 */
import { afterEach, beforeAll, describe, expect, test, vi } from 'vitest'
import { fireEvent, screen, within } from '@testing-library/react'
import AppShell from '../AppShell'
import { flushAsync, renderAsPersona } from '../../test/renderAsPersona'

vi.mock('../../hooks/usePushSubscription', () => ({ usePushSubscription: vi.fn() }))
vi.mock('../../hooks/useChatEvents', () => ({ useChatEvents: vi.fn() }))
vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../../contexts/VersionContext', () => ({
  useVersion: () => ({ version: null, updateAvailable: false, latestVersion: null }),
  VersionProvider: ({ children }: { children: React.ReactNode }) => children,
}))

beforeAll(() => {
  vi.spyOn(window.localStorage.__proto__, 'getItem').mockReturnValue(null)
  vi.spyOn(window.localStorage.__proto__, 'setItem').mockImplementation(() => {})
})

function setMobile(mobile: boolean) {
  window.matchMedia = vi.fn().mockImplementation((query: string) => ({
    matches: mobile && query.includes('max-width'),
    media: query, onchange: null,
    addListener: vi.fn(), removeListener: vi.fn(), addEventListener: vi.fn(), removeEventListener: vi.fn(), dispatchEvent: vi.fn(),
  })) as unknown as typeof window.matchMedia
}

async function renderShell(route: string) {
  renderAsPersona(<AppShell />, 'spieler', {
    route,
    mocks: [{ url: '/chat/conversations', data: [] }, { url: '/chat/broadcasts', data: [] }],
  })
  await flushAsync()
  await flushAsync()
}

afterEach(() => { delete document.documentElement.dataset.ui })

describe('AppShell Tab-Leiste (matchday)', () => {
  test('Handy + matchday: Tab-Leiste, Kalender aktiv auf Termin-Unterseite, kein Hamburger', async () => {
    document.documentElement.dataset.ui = 'matchday'
    setMobile(true)
    await renderShell('/termine/spiel/42')
    const nav = screen.getByRole('navigation', { name: 'Hauptnavigation' })
    expect(nav).toBeInTheDocument()
    expect(within(nav).getByRole('link', { name: 'Kalender' })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: 'Start' })).not.toHaveAttribute('aria-current')
    expect(screen.queryByRole('button', { name: /Menü öffnen/ })).toBeNull()
  })

  test('„Mehr“ öffnet die volle Navigation', async () => {
    document.documentElement.dataset.ui = 'matchday'
    setMobile(true)
    await renderShell('/')
    fireEvent.click(within(screen.getByRole('navigation', { name: 'Hauptnavigation' })).getByRole('button', { name: 'Mehr' }))
    expect(screen.getAllByRole('link', { name: /Mein Profil/ }).length).toBeGreaterThan(0)
  })

  test('klassisch auf dem Handy: keine Tab-Leiste, Hamburger bleibt', async () => {
    setMobile(true)
    await renderShell('/')
    expect(screen.queryByRole('navigation', { name: 'Hauptnavigation' })).toBeNull()
    expect(screen.getByRole('button', { name: /Menü öffnen/ })).toBeInTheDocument()
  })

  test('matchday auf dem Desktop: keine Tab-Leiste', async () => {
    document.documentElement.dataset.ui = 'matchday'
    setMobile(false)
    await renderShell('/')
    expect(screen.queryByRole('navigation', { name: 'Hauptnavigation' })).toBeNull()
  })
})

// Change ui-matchday-regeln: Touch-Geräte unter 1024 px bekommen in matchday die Handy-Shell.
function setMedia(phone: boolean, touchTablet: boolean) {
  window.matchMedia = vi.fn().mockImplementation((query: string) => ({
    matches: query.includes('pointer: coarse') ? touchTablet : query.includes('max-width: 639px') ? phone : false,
    media: query, onchange: null,
    addListener: vi.fn(), removeListener: vi.fn(), addEventListener: vi.fn(), removeEventListener: vi.fn(), dispatchEvent: vi.fn(),
  })) as unknown as typeof window.matchMedia
}

describe('AppShell Touch-Shell (matchday)', () => {
  test('Touch-Tablet (768 px, grober Zeiger): Tab-Leiste und data-shell="touch"', async () => {
    document.documentElement.dataset.ui = 'matchday'
    setMedia(false, true)
    await renderShell('/termine')
    expect(screen.getByRole('navigation', { name: 'Hauptnavigation' })).toBeInTheDocument()
    expect(document.querySelector('[data-shell="touch"]')).not.toBeNull()
  })

  test('Touch-Gerät ab 1024 px oder Maus: keine Tab-Leiste', async () => {
    document.documentElement.dataset.ui = 'matchday'
    setMedia(false, false)
    await renderShell('/termine')
    expect(screen.queryByRole('navigation', { name: 'Hauptnavigation' })).toBeNull()
    expect(document.querySelector('[data-shell="touch"]')).toBeNull()
  })

  test('klassisch auf dem Touch-Tablet: keine Tab-Leiste', async () => {
    setMedia(false, true)
    await renderShell('/termine')
    expect(screen.queryByRole('navigation', { name: 'Hauptnavigation' })).toBeNull()
    expect(document.querySelector('[data-shell="touch"]')).toBeNull()
  })
})
