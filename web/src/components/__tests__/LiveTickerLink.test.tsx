import { render, screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import LiveTickerLink from '../LiveTickerLink'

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
