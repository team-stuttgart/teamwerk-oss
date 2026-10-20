import { useCallback, useEffect, useRef } from 'react'

// Coalescing-Fenster: ein Burst gleichartiger SSE-Events (z. B. mehrere
// Broadcast-Aufrufe in einem Handler, eine Gruppennachricht samt Lesebestätigungen)
// löst genau EINEN Callback je eindeutigem Event-Typ aus. 300 ms ist kürzer als
// die menschliche „live"-Wahrnehmung und lang genug, um Server-Bursts
// zusammenzufassen.
export const COALESCE_MS = 300

/**
 * Liefert eine stabile Funktion, die Events sammelt und nach COALESCE_MS je
 * eindeutigem Wert einmal an `onEvent` weitergibt (in der Reihenfolge des
 * ersten Auftretens). Ein offener Timer wird beim Unmount verworfen.
 */
export function useCoalesced(onEvent: (event: string) => void): (event: string) => void {
  const onEventRef = useRef(onEvent)
  useEffect(() => { onEventRef.current = onEvent })

  const pending = useRef(new Set<string>())
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => () => {
    if (timer.current !== null) clearTimeout(timer.current)
    timer.current = null
    pending.current.clear()
  }, [])

  return useCallback((event: string) => {
    pending.current.add(event)
    if (timer.current !== null) return
    timer.current = setTimeout(() => {
      timer.current = null
      const events = Array.from(pending.current)
      pending.current.clear()
      for (const e of events) onEventRef.current(e)
    }, COALESCE_MS)
  }, [])
}
