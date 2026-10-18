import { describe, test, expect } from 'vitest'
import { hourRange, layoutDay, toMinutes } from '../weekLayout'

const byKey = <T extends { key: string }>(xs: T[]) => Object.fromEntries(xs.map(x => [x.key, x]))

describe('weekLayout', () => {
  test('toMinutes', () => {
    expect(toMinutes('18:30')).toBe(1110)
    expect(toMinutes('9:05')).toBe(545)
    expect(toMinutes('')).toBeNull()
    expect(toMinutes(null)).toBeNull()
  })

  test('nicht überlappende Termine teilen sich keine Spuren', () => {
    const p = byKey(layoutDay([
      { key: 'a', startMin: 600, endMin: 690 },
      { key: 'b', startMin: 1140, endMin: 1230 },
    ], 30))
    expect(p.a).toMatchObject({ lane: 0, lanes: 1 })
    expect(p.b).toMatchObject({ lane: 0, lanes: 1 })
  })

  test('gleichzeitige Termine stehen nebeneinander', () => {
    const p = byKey(layoutDay([
      { key: 'a', startMin: 1140, endMin: 1230 },
      { key: 'b', startMin: 1140, endMin: 1230 },
    ], 30))
    expect([p.a.lane, p.b.lane].sort()).toEqual([0, 1])
    expect(p.a.lanes).toBe(2)
    expect(p.b.lanes).toBe(2)
  })

  test('Treffzeit zählt zur belegten Spanne', () => {
    // Spiel 18:00 mit Treff 16:15 überlappt ein Training 17:00–17:45
    const p = byKey(layoutDay([
      { key: 'spiel', startMin: 1080, endMin: 1200, meetMin: 975 },
      { key: 'training', startMin: 1020, endMin: 1065 },
    ], 30))
    expect(p.spiel.top).toBe(975)
    expect(p.spiel.lanes).toBe(2)
    expect(p.training.lanes).toBe(2)
  })

  test('Mindestdauer verhindert Überlappung kurzer Termine', () => {
    // 17:30–17:35 wird mindestens 60 min hoch und überlappt dann 18:00
    const p = byKey(layoutDay([
      { key: 'kurz', startMin: 1050, endMin: 1055 },
      { key: 'danach', startMin: 1080, endMin: 1140 },
    ], 60))
    expect(p.kurz.bottom).toBe(1110)
    expect(p.kurz.lanes).toBe(2)
  })

  test('eine freie Spur wird wiederverwendet', () => {
    const p = byKey(layoutDay([
      { key: 'a', startMin: 1080, endMin: 1200 },
      { key: 'b', startMin: 1080, endMin: 1110 },
      { key: 'c', startMin: 1120, endMin: 1180 },
    ], 15))
    expect(p.a.lane).toBe(0)
    expect(p.b.lane).toBe(1)
    expect(p.c.lane).toBe(1)
    expect(p.a.lanes).toBe(2)
  })

  test('hourRange: Abend als Mindestbereich, erweitert auf die Woche', () => {
    expect(hourRange([])).toEqual([16, 21])
    expect(hourRange([{ key: 'x', startMin: 600, endMin: 690 }])).toEqual([10, 21])
    expect(hourRange([{ key: 'x', startMin: 1170, endMin: 1380, meetMin: 1110 }])).toEqual([16, 23])
  })
})
