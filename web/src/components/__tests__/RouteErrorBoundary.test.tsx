import { describe, test, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { lazy, Suspense } from 'react'
import RouteErrorBoundary from '../RouteErrorBoundary'

describe('RouteErrorBoundary', () => {
  test('ein nicht ladbarer Seiten-Chunk zeigt einen Hinweis statt einer leeren App', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const Broken = lazy(() => Promise.reject(new Error('Failed to fetch dynamically imported module')))
    render(
      <RouteErrorBoundary>
        <Suspense fallback={<p>Laden…</p>}><Broken /></Suspense>
      </RouteErrorBoundary>,
    )
    expect(await screen.findByRole('alert')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Neu laden' })).toBeTruthy()
  })

  test('ohne Fehler rendert sie die Seite', () => {
    render(<RouteErrorBoundary><p>Inhalt</p></RouteErrorBoundary>)
    expect(screen.getByText('Inhalt')).toBeTruthy()
  })
})
