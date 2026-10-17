/**
 * Tab „Datenschutz": pflegt die Datenschutzerklärung der Instanz.
 *
 * Quelle: openspec/changes/opensource-8-vereinsdaten/specs/club-data-config/spec.md
 */
import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import AdminSettingsPage from '../AdminSettingsPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { getApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function renderTab(persona: 'vorstand' | 'kassierer' = 'vorstand') {
  renderAsPersona(<AdminSettingsPage />, persona, { route: '/einstellungen?tab=datenschutz' })
  const mock = getApiMock()
  mock.reset()
  mock.onGet('/settings/privacy').reply(200, { markdown: '', template: '## Vorlage\n' })
  mock.onPut('/settings/privacy').reply(config => [200, { markdown: JSON.parse(config.data).markdown }])
  mock.onAny().reply(200, [])
  return mock
}

describe('AdminSettingsPage — Datenschutz-Tab', () => {
  test('Vorlage übernehmen und speichern', async () => {
    const mock = renderTab()
    await flushAsync()
    fireEvent.click(screen.getByRole('button', { name: 'Vorlage übernehmen' }))
    const field = screen.getByLabelText(/Datenschutzerklärung \(Markdown\)/) as HTMLTextAreaElement
    expect(field.value).toBe('## Vorlage\n')
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(mock.history.put.length).toBe(1))
    expect(JSON.parse(mock.history.put[0].data)).toEqual({ markdown: '## Vorlage\n' })
  })

  test('Kassierer sieht den Tab nicht', async () => {
    renderTab('kassierer')
    await flushAsync()
    expect(screen.queryByRole('button', { name: 'Datenschutz' })).not.toBeInTheDocument()
  })
})
