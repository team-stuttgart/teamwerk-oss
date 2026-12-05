/**
 * Kachel „Name im Verbandsspielbetrieb" im Tab „Verein": pflegt die Namen,
 * an denen der H4A-Import eigene Spiele erkennt (eine Zeile je Name).
 *
 * Quelle: openspec/changes/opensource-8-vereinsdaten/specs/club-data-config/spec.md
 */
import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, waitFor } from '@testing-library/react'
import VerbandsnamenSection from '../../components/settings/VerbandsnamenSection'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { getApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function renderVerein(aliases: string[]) {
  renderAsPersona(<VerbandsnamenSection />, 'vorstand', { route: '/einstellungen/verein' })
  const mock = getApiMock()
  mock.reset()
  mock.onGet('/club').reply(200, {})
  mock.onGet('/settings/club-aliases').reply(200, { aliases })
  mock.onPut('/settings/club-aliases').reply(config => {
    const body = JSON.parse(config.data) as { aliases: string[] }
    return [200, { aliases: body.aliases.map(a => a.trim()).filter(Boolean) }]
  })
  mock.onAny().reply(200, [])
  return mock
}

describe('Einstellungen — Name im Verbandsspielbetrieb', () => {
  test('zeigt die gepflegten Namen zeilenweise', async () => {
    renderVerein(['Beispielverein', 'Beispielverein 2'])
    await flushAsync()
    const field = screen.getByLabelText(/Namen der eigenen Mannschaften/) as HTMLTextAreaElement
    expect(field.value).toBe('Beispielverein\nBeispielverein 2')
  })

  test('speichert eine Zeile je Name', async () => {
    const mock = renderVerein([])
    await flushAsync()
    const field = screen.getByLabelText(/Namen der eigenen Mannschaften/)
    fireEvent.change(field, { target: { value: 'Beispielverein\n\nBeispielverein 2 ' } })
    const card = field.closest('form')!
    fireEvent.submit(card)
    await waitFor(() => expect(mock.history.put.length).toBe(1))
    expect(JSON.parse(mock.history.put[0].data)).toEqual({
      aliases: ['Beispielverein', '', 'Beispielverein 2 '],
    })
    await waitFor(() =>
      expect((field as HTMLTextAreaElement).value).toBe('Beispielverein\nBeispielverein 2'),
    )
  })
})
