/**
 * Kachel „Begrüßungsmail" im Tab „Verein" (Vorstand).
 *
 * Quelle: openspec/changes/opensource-2-entbranding/specs/instance-branding/spec.md
 */
import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import AdminSettingsPage from '../AdminSettingsPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { getApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const settings = {
  subject: 'Herzlich willkommen bei {{Verein}}!',
  body: 'Hallo {{Vorname}}',
  configured: false,
  default_subject: 'Herzlich willkommen bei {{Verein}}!',
  default_body: 'Hallo {{Vorname}}',
  placeholders: [{ key: '{{Vorname}}', label: 'Vorname' }],
}

function renderVerein(persona: 'vorstand' | 'kassierer') {
  renderAsPersona(<AdminSettingsPage />, persona, { route: '/einstellungen?tab=verein' })
  const mock = getApiMock()
  mock.reset()
  mock.onGet('/club').reply(200, {})
  mock.onGet('/settings/club-aliases').reply(200, { aliases: [] })
  mock.onGet('/settings/welcome-mail').reply(200, settings)
  mock.onPut('/settings/welcome-mail').reply(config => [200, { ...settings, ...JSON.parse(config.data), configured: true }])
  mock.onAny().reply(200, [])
  return mock
}

describe('AdminSettingsPage — Begrüßungsmail', () => {
  test('Vorstand ändert und speichert Betreff und Text', async () => {
    const mock = renderVerein('vorstand')
    await flushAsync()
    fireEvent.change(screen.getByLabelText('Betreff'), { target: { value: 'Willkommen, {{Vorname}}!' } })
    const buttons = screen.getAllByRole('button', { name: 'Speichern' })
    fireEvent.click(buttons[buttons.length - 1])
    await waitFor(() => expect(mock.history.put.some(r => r.url === '/settings/welcome-mail')).toBe(true))
    const put = mock.history.put.find(r => r.url === '/settings/welcome-mail')!
    expect(JSON.parse(put.data)).toEqual({ subject: 'Willkommen, {{Vorname}}!', body: 'Hallo {{Vorname}}' })
  })

  test('Kassierer sieht die Kachel nicht', async () => {
    renderVerein('kassierer')
    await flushAsync()
    expect(screen.queryByText('Begrüßungsmail')).not.toBeInTheDocument()
  })
})
