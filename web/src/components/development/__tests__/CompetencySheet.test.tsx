import { describe, test, expect, vi, afterEach } from 'vitest'
import { render, screen, within, waitFor } from '@testing-library/react'
import CompetencySheet from '../CompetencySheet'
import { api } from '../../../lib/api'
import { DEV, NOTES } from './fixtures'

afterEach(() => vi.restoreAllMocks())

describe('CompetencySheet', () => {
  test('Tabelle Bewertende × Runde mit „–“ für fehlende Werte', () => {
    render(<CompetencySheet memberId={7} competencyId={1} onClose={() => {}} data={DEV} notes={NOTES} />)
    const rows = screen.getAllByTestId('trend-row')
    expect(rows.map(r => r.querySelector('td')!.textContent)).toEqual(['Anna Beispiel', 'Bernd Muster', 'Carla Probe'])
    const carla = Array.from(rows[2].querySelectorAll('td')).slice(1).map(td => td.textContent)
    expect(carla).toEqual(['–', '–', '8'])
    const avgRow = screen.getByRole('table').querySelector('tbody tr:last-child')!
    expect(Array.from(avgRow.querySelectorAll('td')).map(td => td.textContent)).toEqual(['Ø', '4,5', '6,0', '7,7'])
  })

  test('nur Notizen dieser Kompetenz', () => {
    render(<CompetencySheet memberId={7} competencyId={1} onClose={() => {}} data={DEV} notes={NOTES} />)
    expect(screen.getByText('Präziser Pass in den Kreis')).toBeTruthy()
    expect(screen.queryByText('Zu passiv in der Abwehr')).toBeNull()
    expect(screen.queryByText('Allgemein motiviert')).toBeNull()
  })

  test('ohne Daten lädt es Verlauf und Notizen selbst (Einstieg aus der Matrix)', async () => {
    const get = vi.spyOn(api, 'get').mockImplementation(((url: string) =>
      Promise.resolve({ data: url.endsWith('/development-notes') ? { items: NOTES } : DEV })) as typeof api.get)
    render(<CompetencySheet memberId={7} competencyId={2} onClose={() => {}} />)
    const dialog = await screen.findByRole('dialog')
    await waitFor(() => expect(within(dialog).getByText('Zu passiv in der Abwehr')).toBeTruthy())
    expect(within(dialog).getByText('Abweichung 2 Pkt.')).toBeTruthy()
    expect(get).toHaveBeenCalledWith('/members/7/development')
  })

  test('ohne Zugriff auf den Verlauf: Hinweis', async () => {
    vi.spyOn(api, 'get').mockImplementation((() =>
      Promise.reject(Object.assign(new Error('404'), { response: { status: 404, data: { error: 'not_found' } } }))) as unknown as typeof api.get)
    render(<CompetencySheet memberId={7} competencyId={2} onClose={() => {}} />)
    expect(await screen.findByRole('dialog')).toBeTruthy()
    expect(await screen.findByText('Den Verlauf dieses Spielers kannst du nicht einsehen.')).toBeTruthy()
  })
})
