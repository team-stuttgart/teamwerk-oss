import { describe, it, expect } from 'vitest'
import { averagesOf, formatAverage, formatDay, overallOf } from './playerDevelopment'

describe('playerDevelopment', () => {
  it('mittelt je Kompetenz und gesamt über die Kompetenzmittel', () => {
    const avgs = averagesOf([{ '1': 6, '2': 5 }, { '1': 8 }])
    expect(avgs).toEqual({ '1': 7, '2': 5 })
    expect(overallOf(avgs)).toBe(6)
    expect(overallOf({})).toBeNull()
  })

  it('ignoriert Werte außerhalb der Skala', () => {
    expect(averagesOf([{ '1': 0 }, { '1': 11 }, { '1': 4 }])).toEqual({ '1': 4 })
  })

  it('formatiert Durchschnitt und Datum deutsch', () => {
    expect(formatAverage(6.25)).toBe('6,3')
    expect(formatAverage(null)).toBe('–')
    expect(formatDay('2026-10-01T00:00:00Z')).toBe('01.10.2026')
  })
})
