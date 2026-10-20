import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { isAxiosError } from 'axios'
import { errorMessage, errorStatus } from '../lib/errors'
import { useLiveUpdates } from './useLiveUpdates'
import {
  claimScoreboard, clockAt, getScoreboard, postClock, postEvent, putScoreboard, undoEvent, withPending,
  type EventKind, type PendingEvent, type PeriodInput, type ScoreboardState, type Side,
} from '../lib/scoreboard'

const storageKey = (gameId: number) => `scoreboard-pending-${gameId}`

function loadPending(gameId: number): PendingEvent[] {
  try {
    const raw = localStorage.getItem(storageKey(gameId))
    return raw ? (JSON.parse(raw) as PendingEvent[]) : []
  } catch {
    return []
  }
}

function savePending(gameId: number, list: PendingEvent[]) {
  try {
    if (list.length === 0) localStorage.removeItem(storageKey(gameId))
    else localStorage.setItem(storageKey(gameId), JSON.stringify(list))
  } catch {
    // Speicher gesperrt (privater Modus): die Warteschlange lebt dann nur im Speicher.
  }
}

/** Kein HTTP-Status heißt: die Anfrage kam nicht durch (Funkloch). */
const isNetworkError = (e: unknown) => isAxiosError(e) && !e.response

/**
 * Zustand der Anzeigetafel eines Trainingsspiels: laden, live nachladen
 * (`scoreboard-changed`), bedienen. Die Spieluhr läuft lokal (Takt von 250 ms);
 * Ereignisse, die wegen eines Funklochs nicht durchkommen, warten in einer
 * Warteschlange und gehen der Reihe nach raus, sobald die Verbindung zurück ist.
 */
export function useScoreboard(gameId: number) {
  const [state, setState] = useState<ScoreboardState | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [pending, setPending] = useState<PendingEvent[]>(() => loadPending(gameId))
  const [now, setNow] = useState(() => Date.now())
  const skew = useRef(0) // für Handler
  const [skewMs, setSkewMs] = useState(0) // fürs Rendern
  const pendingRef = useRef(pending)
  const flushing = useRef(false)
  const stateRef = useRef<ScoreboardState | null>(null)

  const apply = useCallback((s: ScoreboardState) => {
    skew.current = Date.parse(s.server_time) - Date.now()
    setSkewMs(skew.current)
    stateRef.current = s
    setState(s)
  }, [])

  const updatePending = useCallback((list: PendingEvent[]) => {
    pendingRef.current = list
    setPending(list)
    savePending(gameId, list)
  }, [gameId])

  const reload = useCallback(async () => {
    try {
      // Die Meldung bleibt stehen: ein Nachladen nach 409/Abschluss darf sie nicht löschen.
      apply(await getScoreboard(gameId))
    } catch (e) {
      setError(errorMessage(e, 'Die Tafel konnte nicht geladen werden'))
    } finally {
      setLoading(false)
    }
  }, [apply, gameId])

  // Erstes Laden beim Einhängen: die Antwort setzt den Zustand, das ist hier gewollt.
  // eslint-disable-next-line react-hooks/set-state-in-effect
  useEffect(() => { void reload() }, [reload])
  useLiveUpdates(ev => { if (ev === 'scoreboard-changed') void reload() })

  // Takt der lokalen Uhr, nur solange sie läuft.
  const running = state?.clock_running ?? false
  useEffect(() => {
    if (!running) return
    const t = setInterval(() => setNow(Date.now()), 250)
    return () => clearInterval(t)
  }, [running])

  const flush = useCallback(async () => {
    if (flushing.current) return
    flushing.current = true
    try {
      while (pendingRef.current.length > 0) {
        const next = pendingRef.current[0]
        try {
          apply(await postEvent(gameId, next))
          setError(null)
        } catch (e) {
          if (isNetworkError(e)) return // später erneut, Reihenfolge bleibt
          setError(errorMessage(e)) // abgelehnt (z. B. abgeschlossen): verwerfen
          void reload()
        }
        updatePending(pendingRef.current.slice(1))
      }
    } finally {
      flushing.current = false
    }
  }, [apply, gameId, reload, updatePending])

  // Verbindung zurück oder Wiederholungstakt: Warteschlange abarbeiten.
  useEffect(() => {
    if (pending.length === 0) return
    void flush()
    const t = setInterval(() => void flush(), 5000)
    const onOnline = () => void flush()
    window.addEventListener('online', onOnline)
    return () => { clearInterval(t); window.removeEventListener('online', onOnline) }
  }, [pending.length, flush])

  const run = useCallback(async (fn: () => Promise<ScoreboardState>) => {
    setBusy(true)
    try {
      apply(await fn())
      setError(null)
      return true
    } catch (e) {
      setError(errorMessage(e))
      if (errorStatus(e) === 409) void reload() // Sperre, Abschluss: den echten Stand holen
      return false
    } finally {
      setBusy(false)
    }
  }, [apply, reload])

  const clockSec = state ? clockAt(state, skewMs, now) : 0

  const addEvent = useCallback((side: Side, kind: EventKind) => {
    updatePending([...pendingRef.current, { side, kind, clock_sec: clockAt(stateRef.current ?? emptyClock, skew.current, Date.now()) }])
  }, [updatePending])

  const view = useMemo(() => (state ? withPending(state, pending) : null), [state, pending])

  return {
    state: view,
    loading, error, busy, pending: pending.length, clockSec,
    clearError: () => setError(null),
    reload,
    configure: (body: { home_name?: string; away_name?: string; periods?: PeriodInput[] }) => run(() => putScoreboard(gameId, body)),
    addEvent,
    undoLast: () => {
      // Wartende Ereignisse zuerst: sie sind jünger als alles, was der Server kennt.
      if (pendingRef.current.length > 0) {
        updatePending(pendingRef.current.slice(0, -1))
        return Promise.resolve(true)
      }
      const last = [...(state?.events ?? [])].reverse().find(e => !e.undone)
      if (!last) return Promise.resolve(false)
      return run(() => undoEvent(gameId, last.id))
    },
    startClock: () => run(() => postClock(gameId, 'start', clockSec)),
    stopClock: () => run(() => postClock(gameId, 'stop', clockSec)),
    nextPeriod: () => run(() => postClock(gameId, 'next')),
    claim: () => run(() => claimScoreboard(gameId)),
  }
}

const emptyClock = { clock_sec: 0, clock_running: false, clock_started_at: null }
