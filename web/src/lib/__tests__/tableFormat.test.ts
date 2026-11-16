import { describe, expect, it } from 'vitest'
import { EMPTY, formatDate, formatEuro, orDash } from '../tableFormat'

describe('tableFormat', () => {
  it('EMPTY ist der Gedankenstrich', () => expect(EMPTY).toBe('–'))

  it('orDash ersetzt leere Werte, lässt 0 stehen', () => {
    expect(orDash('')).toBe(EMPTY)
    expect(orDash(null)).toBe(EMPTY)
    expect(orDash(undefined)).toBe(EMPTY)
    expect(orDash(0)).toBe(0)
    expect(orDash('Halle')).toBe('Halle')
  })

  it('formatDate: ISO-Datum und -Zeitstempel → TT.MM.JJJJ', () => {
    expect(formatDate('2026-09-01')).toBe('01.09.2026')
    expect(formatDate('2026-09-01T00:00:00Z')).toBe('01.09.2026')
    expect(formatDate(null)).toBe(EMPTY)
    expect(formatDate('')).toBe(EMPTY)
    expect(formatDate('kaputt')).toBe('kaputt')
  })

  it('formatEuro: Komma statt Punkt, Platzhalter bei null', () => {
    expect(formatEuro(9600).replace(/\s/g, ' ')).toBe('96,00 €')
    expect(formatEuro(null)).toBe(EMPTY)
  })
})
