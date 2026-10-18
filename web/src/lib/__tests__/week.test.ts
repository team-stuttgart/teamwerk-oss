import { describe, test, expect } from 'vitest'
import { addDays, formatWeekLabel, isoWeek, weekDays, weekFromParam, weekStartOf } from '../week'

describe('week', () => {
  test('weekStartOf liefert den Montag', () => {
    expect(weekStartOf('2026-10-21')).toBe('2026-10-19') // Mittwoch
    expect(weekStartOf('2026-10-19')).toBe('2026-10-19') // Montag
    expect(weekStartOf('2026-10-25')).toBe('2026-10-19') // Sonntag
    expect(weekStartOf('2026-10-11')).toBe('2026-10-05')
  })

  test('weekDays: sieben Tage Mo–So, auch über die Zeitumstellung', () => {
    // 25.10.2026: Ende der Sommerzeit
    expect(weekDays('2026-10-19')).toEqual([
      '2026-10-19', '2026-10-20', '2026-10-21', '2026-10-22', '2026-10-23', '2026-10-24', '2026-10-25',
    ])
    expect(addDays('2026-10-25', 1)).toBe('2026-10-26')
    expect(addDays('2026-03-28', 2)).toBe('2026-03-30') // Beginn der Sommerzeit
  })

  test('isoWeek inkl. Jahreswechsel', () => {
    expect(isoWeek('2026-10-19')).toBe(43)
    expect(isoWeek('2026-12-28')).toBe(53) // 2026 hat 53 Wochen
    expect(isoWeek('2027-01-03')).toBe(53)
    expect(isoWeek('2027-01-04')).toBe(1)
    expect(isoWeek('2024-12-30')).toBe(1)
  })

  test('formatWeekLabel', () => {
    expect(formatWeekLabel('2026-10-19')).toBe('KW 43 · 19.–25. Oktober 2026')
    expect(formatWeekLabel('2026-10-19', true)).toBe('KW 43 · 19.–25. Okt')
    expect(formatWeekLabel('2026-11-30')).toBe('KW 49 · 30. November–6. Dezember 2026')
    expect(formatWeekLabel('2026-12-28')).toBe('KW 53 · 28. Dezember 2026–3. Januar 2027')
  })

  test('weekFromParam: Datum → Woche, Unsinn → aktuelle Woche', () => {
    const today = new Date('2026-10-21T12:00:00')
    expect(weekFromParam('2026-10-11', today)).toBe('2026-10-05')
    expect(weekFromParam('foobar', today)).toBe('2026-10-19')
    expect(weekFromParam(null, today)).toBe('2026-10-19')
  })
})
