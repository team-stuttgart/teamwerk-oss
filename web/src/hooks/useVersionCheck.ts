import { useEffect, useRef, useState } from 'react'
import { useAuth } from '../contexts/AuthContext'
import { useEventStream } from './useEventStream'

interface VersionCheckResult {
  updateAvailable: boolean
  /** Release-Version, in der die App aktuell läuft (erste nach Connect gesehene Version). */
  version: string | null
  /** Zuletzt vom Server gemeldete Version. Nach einem Deploy weicht sie von `version` ab. */
  latestVersion: string | null
}

// In DEV liefern wir einen sichtbaren Platzhalter, damit der Sidebar-Versionslink
// auch lokal funktioniert. Keine SSE-Verbindung.
const DEV_VERSION = 'dev'

const VERSION_PREFIX = '__version:'

/**
 * Meldet eine neue Release-Version. Hört auf denselben geteilten Kanal
 * `/api/events` wie useLiveUpdates (useEventStream) — vorher öffnete der Hook
 * eine eigene EventSource und verband sich nach einem endgültigen Abbruch nicht
 * neu: nach einem Neustart hinter nginx (502) blieb der Kanal tot und der
 * Update-Banner fehlte genau nach einem Deployment.
 *
 * Die zuerst gesehene Version bleibt über Neuverbindungen hinweg die laufende;
 * meldet der Server nach einer Neuverbindung eine andere, ist ein Update da.
 */
export function useVersionCheck(): VersionCheckResult {
  const { user } = useAuth()
  // An der Identität hängen, nicht am User-Objekt: sonst verbände jedes
  // Context-Update (z. B. syncPermissions) neu.
  const identity = import.meta.env.DEV ? null : (user?.id ?? null)
  const [updateAvailable, setUpdateAvailable] = useState(false)
  const [version, setVersion] = useState<string | null>(import.meta.env.DEV ? DEV_VERSION : null)
  const [latestVersion, setLatestVersion] = useState<string | null>(import.meta.env.DEV ? DEV_VERSION : null)
  const knownVersion = useRef<string | null>(null)

  // Identitätswechsel (Login, Logout, Impersonation): von vorn beginnen.
  useEffect(() => {
    if (import.meta.env.DEV) return
    knownVersion.current = null
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync an die Identität
    setVersion(null)
    setLatestVersion(null)
    setUpdateAvailable(false)
  }, [identity])

  useEventStream('/api/events', (data: string) => {
    if (!data.startsWith(VERSION_PREFIX)) return
    const v = data.slice(VERSION_PREFIX.length)
    setLatestVersion(v)
    if (knownVersion.current === null) {
      knownVersion.current = v
      setVersion(v)
    } else if (v !== knownVersion.current) {
      setUpdateAvailable(true)
    }
  }, identity)

  return { updateAvailable, version, latestVersion }
}
