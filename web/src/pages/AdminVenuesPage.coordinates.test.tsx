import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import AdminVenuesPage from './AdminVenuesPage'

const mockGet = vi.fn()
const mockPost = vi.fn()
vi.mock('../lib/api', () => ({
  api: {
    get: (...args: unknown[]) => mockGet(...args),
    post: (...args: unknown[]) => mockPost(...args),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))
vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))
vi.mock('../contexts/AuthContext', () => ({ useAuth: () => ({ mapsProvider: 'google' }) }))

const VENUES = [
  { id: 1, name: 'Sporthalle Mitte', street: 'Hauptstraße 1', city: 'Musterstadt', postal_code: '12345', country: 'DE', note: '', is_home_venue: false, latitude: 50.1, longitude: 9.1 },
  { id: 2, name: 'Halle Süd', street: 'Südweg 2', city: 'Musterstadt', postal_code: '12345', country: 'DE', note: '', is_home_venue: false, latitude: null, longitude: null },
]

function renderPage() {
  render(<MemoryRouter><AdminVenuesPage /></MemoryRouter>)
}

describe('AdminVenuesPage – Koordinaten', () => {
  beforeEach(() => {
    mockGet.mockReset()
    mockPost.mockReset()
    mockGet.mockResolvedValue({ data: VENUES })
  })

  test('Filter zeigt nur Orte ohne Koordinaten', async () => {
    renderPage()
    const filter = await screen.findByLabelText(/Nur Orte ohne Koordinaten \(1\)/)
    expect(screen.getAllByText('Sporthalle Mitte').length).toBeGreaterThan(0)
    fireEvent.click(filter)
    expect(screen.queryAllByText('Sporthalle Mitte')).toHaveLength(0)
    expect(screen.getAllByText('Halle Süd').length).toBeGreaterThan(0)
  })

  test('Formular bietet die Suche in Google Maps an, kein automatisches Ermitteln mehr', async () => {
    renderPage()
    await screen.findAllByText('Halle Süd')
    fireEvent.click(screen.getAllByLabelText('Aktionen')[1])
    fireEvent.click(screen.getByRole('menuitem', { name: 'Bearbeiten' }))
    const link = screen.getByRole('link', { name: /In Google Maps suchen/ })
    expect(link.getAttribute('href')).toBe(
      'https://www.google.com/maps/search/?api=1&query=' + encodeURIComponent('Halle Süd, Südweg 2, 12345 Musterstadt'),
    )
    fireEvent.click(screen.getByLabelText('Weitere Aktionen'))
    expect(screen.queryByText('Koordinaten ermitteln')).toBeNull()
  })

  test('Koordinaten-Import lädt die geo-Datei hoch und zeigt das Ergebnis', async () => {
    mockPost.mockResolvedValue({ data: { stored: 3, skipped: 1, applied: 2, protected: 1, review: 1, errors: [] } })
    renderPage()
    await screen.findAllByText('Halle Süd')
    fireEvent.click(screen.getByLabelText('Weitere Aktionen'))
    fireEvent.click(screen.getByText('Koordinaten importieren'))
    const input = document.querySelector('input[type=file]') as HTMLInputElement
    fireEvent.change(input, { target: { files: [new File(['nummer'], 'hallen-koordinaten.csv', { type: 'text/csv' })] } })
    fireEvent.click(screen.getByRole('button', { name: 'Importieren' }))
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith('/venues/coordinates/import', expect.any(FormData)))
    expect(await screen.findByText(/Hallen gespeichert/)).toBeTruthy()
    expect(screen.getByText(/von Hand gepflegt, beibehalten/)).toBeTruthy()
  })
})
