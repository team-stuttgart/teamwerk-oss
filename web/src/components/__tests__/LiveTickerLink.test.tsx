import { render, screen } from '@testing-library/react'
import { describe, expect, test, vi } from 'vitest'
import LiveTickerLink, { LiveTickerAllLink } from '../LiveTickerLink'
import { __resetInstanceForTests } from '../../lib/instance'

describe('LiveTickerLink', () => {
  test('zeigt den Link mit Ziel und sicherem rel', () => {
    render(<LiveTickerLink url="https://example.org/liveticker?token=abc" />)
    const link = screen.getByRole('link', { name: 'Live-Ticker' })
    expect(link).toHaveAttribute('href', 'https://example.org/liveticker?token=abc')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  test.each([undefined, null, ''])('ohne Adresse (%s) nichts anzeigen', (url) => {
    render(<LiveTickerLink url={url} />)
    expect(screen.queryByRole('link')).toBeNull()
  })
})

describe('LiveTickerAllLink', () => {
  test('führt auf die Ticker-Übersicht der Homepage', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ homepage_url: 'https://example.org/' })),
    )
    __resetInstanceForTests()
    render(<LiveTickerAllLink />)
    const link = await screen.findByRole('link', { name: 'Alle Spiele' })
    expect(link).toHaveAttribute('href', 'https://example.org/liveticker')
    expect(link).toHaveAttribute('target', '_blank')
  })

  test('ohne Homepage nichts anzeigen', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({ homepage_url: '' })))
    __resetInstanceForTests()
    render(<LiveTickerAllLink />)
    await new Promise(r => setTimeout(r, 0))
    expect(screen.queryByRole('link')).toBeNull()
  })
})
