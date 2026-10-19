import { useCallback, useEffect, useRef } from 'react'

/**
 * Nur die jüngste Anfrage einer Datenquelle zählt: `begin()` bricht die vorige
 * ab und liefert das AbortSignal der neuen; beim Unmount wird die laufende
 * abgebrochen. Antworten mit `signal.aborted` verwerfen.
 *
 * Ohne das überschreibt eine verspätete Antwort (Filterwechsel, Live-Update)
 * die neuere — die Liste zeigt dann den falschen Stand (Performance-Review
 * 10/2026; derselbe Fehler leerte im Kalender ganze Wochen).
 */
export function useLatestRequest(): () => AbortSignal {
  const current = useRef<AbortController | null>(null)
  useEffect(() => () => current.current?.abort(), [])
  return useCallback(() => {
    current.current?.abort()
    const c = new AbortController()
    current.current = c
    return c.signal
  }, [])
}
