import { useCallback, useEffect, useRef, useState } from 'react'
import { useAuth } from '../contexts/AuthContext'
import { ackResults, fetchPendingResults, type GameResultItem } from '../lib/gameResults'
import { useLiveUpdates } from './useLiveUpdates'

/**
 * Offene Ergebnis-Meldungen für das Ergebnis-Modal (Change ergebnis-meldung).
 *
 * Abgefragt wird beim Start, beim Zurückkehren in den Vordergrund, wenn der
 * Service Worker einen Push meldet, und auf das SSE-Ereignis `game-results`
 * (nur nach manuellem Abruf — der Cron-Abruf läuft in einem eigenen Prozess
 * ohne SSE). `game-results-acked` schließt das Modal auf den übrigen Geräten.
 */
export function useGameResults() {
  const { user } = useAuth()
  const userId = user?.id ?? null
  const [items, setItems] = useState<GameResultItem[]>([])
  const latest = useRef(0)
  const inFlight = useRef(false)

  const refresh = useCallback(() => {
    if (userId === null || inFlight.current) return
    inFlight.current = true
    fetchPendingResults()
      .then(p => {
        latest.current = p.latestId
        setItems(p.items)
      })
      .catch(() => {})
      .finally(() => { inFlight.current = false })
  }, [userId])

  useEffect(() => {
    refresh()
    const onVisible = () => { if (document.visibilityState === 'visible') refresh() }
    document.addEventListener('visibilitychange', onVisible)
    const sw = typeof navigator !== 'undefined' ? navigator.serviceWorker : undefined
    const onMessage = (e: MessageEvent) => { if ((e.data as { type?: string })?.type === 'push') refresh() }
    sw?.addEventListener('message', onMessage)
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      sw?.removeEventListener('message', onMessage)
    }
  }, [refresh])

  useLiveUpdates(event => {
    if (event === 'game-results' || event === 'game-results-acked') refresh()
  })

  /** Schließt das Modal und bestätigt alles bis zur höchsten betrachteten Meldung. */
  const dismiss = useCallback(() => {
    const upTo = latest.current
    setItems([])
    ackResults(upTo).catch(() => {})
  }, [])

  return { items, dismiss }
}
