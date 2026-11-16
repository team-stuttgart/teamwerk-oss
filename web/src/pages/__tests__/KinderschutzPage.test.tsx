import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, waitFor, within } from '@testing-library/react'
import KinderschutzPage from '../KinderschutzPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { AxiosError } from 'axios'
import { api } from '../../lib/api'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const OVERVIEW = {
  items: [{
    member_id: 7, name: 'Max Mustermann', functions: ['Trainer'], open: true,
    items: [
      { kind: 'ehrenkodex', status: 'valid', base_date: '2026-01-10' },
      { kind: 'selbstverpflichtung', status: 'missing' },
      { kind: 'fuehrungszeugnis', status: 'expiring', base_date: '2021-12-01', valid_until: '2026-12-01' },
      { kind: 'schulung', status: 'expired', base_date: '2022-01-01', valid_until: '2026-01-01' },
    ],
  }],
}

const DETAIL = {
  member_id: 7, name: 'Max Mustermann', required: true, functions: ['Trainer'],
  items: OVERVIEW.items[0].items,
  records: [{ id: 3, kind: 'ehrenkodex', done_on: '2026-01-10', recorded_by_name: 'Erika Beispiel', recorded_at: '2026-01-10 09:00:00' }],
}

const SETTINGS = { ehrenkodex: 0, selbstverpflichtung: 0, fuehrungszeugnis: 60, schulung: 48 }

const mocks = [
  { url: /^\/child-protection/, data: OVERVIEW },
  { url: '/members/7/child-protection', data: DETAIL },
  { url: '/settings/child-protection', data: SETTINGS },
]

describe('KinderschutzPage', () => {
  test('zeigt die vier Status einer Person', async () => {
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    await screen.findAllByText('Max Mustermann')
    const row = screen.getAllByText('Max Mustermann').map(el => el.closest('tr')).find(Boolean) as HTMLElement
    for (const s of ['valid', 'missing', 'expiring', 'expired']) {
      expect(row.querySelector(`[data-status="${s}"]`)).toBeTruthy()
    }
    expect(within(row).getByText('bis 01.12.2026')).toBeTruthy()
    await flushAsync()
  })

  test('Filter „Nur offene“ sendet open=1', async () => {
    const spy = vi.spyOn(api, 'get')
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    await screen.findAllByText('Max Mustermann')
    fireEvent.click(screen.getByRole('button', { name: 'Nur offene' }))
    await waitFor(() => {
      expect(spy.mock.calls.some(c => c[0] === '/child-protection' && (c[1]?.params as { open?: number })?.open === 1)).toBe(true)
    })
    spy.mockRestore()
    await flushAsync()
  })

  test('mit Schreibrecht: Fristen-Karte und Erfassen im Modal', async () => {
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    expect(await screen.findByRole('button', { name: 'Fristen speichern' })).toBeTruthy()
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Kinderschutz: Max Mustermann' })
    expect(await within(dialog).findByText('erfasst von Erika Beispiel')).toBeTruthy()
    expect(within(dialog).getByText('Nachweis erfassen')).toBeTruthy()
    await flushAsync()
  })

  test('ohne Schreibrecht: weder Fristen noch Erfassen', async () => {
    renderAsPersona(<KinderschutzPage />, 'kassierer', { mocks })
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Kinderschutz: Max Mustermann' })
    await within(dialog).findByText('Verlauf')
    expect(within(dialog).queryByText('Nachweis erfassen')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Fristen speichern' })).toBeNull()
    await flushAsync()
  })

  test('Führungszeugnis: nur Ausstellungsmonat und „kein Eintrag“, kein Einsichtnahme-Datum', async () => {
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 9 } })
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Kinderschutz: Max Mustermann' })
    await within(dialog).findByText('Nachweis erfassen')
    fireEvent.change(within(dialog).getByLabelText('Art'), { target: { value: 'fuehrungszeugnis' } })
    expect(within(dialog).queryByLabelText('Eingesehen am')).toBeNull()
    fireEvent.change(within(dialog).getByLabelText('Ausgestellt im'), { target: { value: '2026-05' } })
    const save = within(dialog).getByRole('button', { name: 'Speichern' }) as HTMLButtonElement
    expect(save.disabled).toBe(true)
    fireEvent.click(within(dialog).getByRole('checkbox', { name: /Kein einschlägiger Eintrag/ }))
    fireEvent.click(save)
    await waitFor(() => expect(post).toHaveBeenCalledTimes(1))
    expect(post).toHaveBeenCalledWith('/members/7/child-protection',
      { kind: 'fuehrungszeugnis', issued_on: '2026-05', no_relevant_entry: true })
    post.mockRestore()
    await flushAsync()
  })

  test('Schulung: nur Monat; 400 zeigt den Fehler', async () => {
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    const err = new AxiosError('request failed')
    err.response = { status: 400, data: { error: 'validation' }, statusText: '', headers: {}, config: {} } as AxiosError['response']
    const post = vi.spyOn(api, 'post').mockRejectedValue(err)
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Kinderschutz: Max Mustermann' })
    await within(dialog).findByText('Nachweis erfassen')
    fireEvent.change(within(dialog).getByLabelText('Art'), { target: { value: 'schulung' } })
    fireEvent.change(within(dialog).getByLabelText('Absolviert im'), { target: { value: '2026-09' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Speichern' }))
    expect(await within(dialog).findByText('Eingabe ungültig')).toBeTruthy()
    expect(post).toHaveBeenCalledWith('/members/7/child-protection', { kind: 'schulung', done_on: '2026-09' })
    post.mockRestore()
    await flushAsync()
  })

  test('Ehrenkodex: nur „vorgelegt“, kein Datumsfeld, Body nur mit Art', async () => {
    renderAsPersona(<KinderschutzPage />, 'vorstand', { mocks })
    const post = vi.spyOn(api, 'post').mockResolvedValue({ data: { id: 9 } })
    fireEvent.click((await screen.findAllByRole('button', { name: 'Max Mustermann' }))[0])
    const dialog = await screen.findByRole('dialog', { name: 'Kinderschutz: Max Mustermann' })
    await within(dialog).findByText('Nachweis erfassen')
    expect(within(dialog).queryByLabelText('Datum')).toBeNull()
    expect(within(dialog).getByText(/als vorgelegt vermerkt/)).toBeTruthy()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(post).toHaveBeenCalledWith('/members/7/child-protection', { kind: 'ehrenkodex' }))
    post.mockRestore()
    await flushAsync()
  })
})
