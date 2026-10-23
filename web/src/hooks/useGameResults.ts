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
  // Epoche: dismiss erhöht sie, eine Antwort aus einer älteren Epoche ist
  // veraltet (sonst öffnete eine langsame Antwort das Modal nach dem Schließen
  // mit schon bestätigten Meldungen wieder).
  const epoch = useRef(0)
  const inFlight = useRef(false)
  const again = useRef(false)
  const rerun = useRef<() => void>(() => {})
  // Bis hierhin lokal bestätigt: ein Abruf, der nach dem Schließen startet, aber
  // vor der Bestätigung beim Server ankommt, bringt sonst dieselben Meldungen zurück.
  const ackedUpTo = useRef(0)

  const refresh = useCallback(() => {
    if (userId === null) return
    // Ein Auslöser während eines laufenden Abrufs geht nicht verloren: genau ein
    // Nachlauf, sobald der aktuelle fertig ist.
    if (inFlight.current) { again.current = true; return }
    inFlight.current = true
    const started = epoch.current
    fetchPendingResults()
      .then(p => {
        if (started !== epoch.current) return
        latest.current = p.latestId
        const fresh = p.items.filter(i => i.id > ackedUpTo.current)
        setItems(fresh)
        // Nur ausgeblendete Meldungen (Anzeige-Schalter aus): still bestätigen,
        // sonst stünden sie 48 h bei jedem Abruf erneut zur Prüfung an.
        if (p.items.length === 0 && p.latestId > ackedUpTo.current) {
          ackedUpTo.current = p.latestId
          ackResults(p.latestId).catch(() => {})
        }
      })
      .catch(() => {})
      .finally(() => {
        inFlight.current = false
        if (again.current) { again.current = false; rerun.current() }
      })
  }, [userId])

  useEffect(() => { rerun.current = refresh }, [refresh])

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
    epoch.current++
    const upTo = latest.current
    ackedUpTo.current = Math.max(ackedUpTo.current, upTo)
    setItems([])
    ackResults(upTo).catch(() => {})
  }, [])

  return { items, dismiss }
}
