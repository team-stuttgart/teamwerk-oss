import { describe, expect, test } from 'vitest'
import { clockAt, formatClock, withPending } from './scoreboard'
import { scoreboardState } from '../test/scoreboardFixture'

describe('formatClock', () => {
  test('mm:ss, Minuten dürfen über 59 gehen, negativ wird 0', () => {
    expect(formatClock(0)).toBe('00:00')
    expect(formatClock(754)).toBe('12:34')
    expect(formatClock(3725)).toBe('62:05')
    expect(formatClock(-4)).toBe('00:00')
  })
})

describe('clockAt', () => {
  const base = scoreboardState({ clock_sec: 100, clock_running: true, clock_started_at: '2026-10-17T10:00:00Z' })

  test('steht die Uhr, bleibt der gespeicherte Stand', () => {
    expect(clockAt({ ...base, clock_running: false }, 0, Date.parse('2026-10-17T10:05:00Z'))).toBe(100)
  })

  test('läuft die Uhr, zählt die Zeit seit dem Start dazu', () => {
    expect(clockAt(base, 0, Date.parse('2026-10-17T10:00:30Z'))).toBe(130)
  })

  test('eine falsch gehende Geräteuhr wird über den Versatz ausgeglichen', () => {
    // Gerät geht 60 s nach: skew = +60 000 ms gleicht es aus.
    expect(clockAt(base, 60_000, Date.parse('2026-10-17T09:59:30Z'))).toBe(130)
  })
})

describe('withPending', () => {
  test('wartende Ereignisse zählen in Stand und Zähler ein, der Rest bleibt', () => {
    const s = withPending(scoreboardState(), [
      { side: 'home', kind: 'seven_m_goal', clock_sec: 1 },
      { side: 'away', kind: 'seven_m_miss', clock_sec: 2 },
      { side: 'away', kind: 'red', clock_sec: 3 },
    ])
    expect(s.home.score).toBe(3)
    expect(s.home.seven_m_goals).toBe(1)
    expect(s.away.score).toBe(1)
    expect(s.away.seven_m_attempts).toBe(1)
    expect(s.away.red).toBe(1)
  })

  test('ohne wartende Ereignisse bleibt dasselbe Objekt', () => {
    const s = scoreboardState()
    expect(withPending(s, [])).toBe(s)
  })
})
