import { useCallback, useEffect, useRef, useState } from 'react'
import { useAuth } from '../contexts/AuthContext'
import { fetchPendingNudges, respondNudge, type DutyNudge, type NudgeResponse } from '../lib/dutyNudges'
import { useLiveUpdates } from './useLiveUpdates'

/**
 * Offene Dienst-Einladungen für das Einladungs-Sheet (Change dienst-motivation).
 *
 * Abgefragt wird beim Start, beim Zurückkehren in den Vordergrund und wenn der
 * Service Worker einen Push meldet (der Lauf läuft im Cron-Prozess ohne SSE).
 * `duty-nudges` kommt, wenn ein anderes Gerät eine Einladung beantwortet hat.
 */
export function useDutyNudges() {
  const { user } = useAuth()
  const userId = user?.id ?? null
  const [items, setItems] = useState<DutyNudge[]>([])
  const [thanksEnabled, setThanksEnabled] = useState(false)
  // Lokal beantwortet: ein Abruf, der vor der Antwort beim Server startete,
  // brächte die Einladung sonst zurück.
  const answered = useRef(new Set<number>())

  const refresh = useCallback(() => {
    if (userId === null) return
    fetchPendingNudges()
      .then(p => {
        setThanksEnabled(p.thanksEnabled)
        setItems(p.items.filter(i => !answered.current.has(i.id)))
      })
      .catch(() => {})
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
    if (event === 'duty-nudges') refresh()
  })

  /** Beantwortet die Einladung und nimmt sie aus der Liste. */
  const respond = useCallback((id: number, response: NudgeResponse) => {
    answered.current.add(id)
    setItems(prev => prev.filter(i => i.id !== id))
    return respondNudge(id, response).catch(() => {})
  }, [])

  return { items, thanksEnabled, respond }
}
