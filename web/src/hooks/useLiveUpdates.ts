import { useAuth } from '../contexts/AuthContext'
import { invalidateReferenceCache } from '../lib/api'
import { invalidateClubFunctions } from './useClubFunctions'
import { useCoalesced } from './useCoalesced'
import { useEventStream } from './useEventStream'

export function useLiveUpdates(onEvent: (eventType: string) => void) {
  const { user } = useAuth()
  // Reload-Callback gebündelt (useCoalesced): gleicher Typ im Fenster → ein
  // Aufruf. Der globale SSE-Channel hat ohnehin Buffer mit Drop — Debounce ist
  // semantisch unbedenklich.
  const push = useCoalesced(onEvent)

  // Verbindung, Reconnect und Bindung an die Identität: useEventStream.
  // SSE authentifiziert über das HttpOnly-Refresh-Cookie — kein Token in der URL.
  useEventStream('/api/events', (data: string) => {
    if (data.startsWith('__version:')) return
    // Referenz-Cache sofort verwerfen (nicht debouncen) — sonst bedient
    // getReference bis zum TTL-Ablauf veraltete Daten.
    invalidateReferenceCache(data)
    if (data === 'club-functions') invalidateClubFunctions()
    push(data)
  }, user?.id ?? null)
}
