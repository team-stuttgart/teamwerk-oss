import { useEffect, useMemo, useState } from 'react'
import { api } from '../lib/api'

// Vereinsfunktionen sind Daten (vereinsfunktionen-rechte): Labels und
// Eigenschaften kommen aus GET /api/club-functions/options, nie aus einer
// Liste im Code. Das Frontend prüft keine Funktionsnamen.
export interface ClubFunctionOption {
  key: string
  label: string
  scope: 'verein' | 'mannschaft'
  is_player: boolean
  extern_allowed: boolean
  is_system: boolean
  archived: boolean
}

// Dienst-Zielgruppe „Eltern“: keine Vereinsfunktion, sondern die Eltern der
// Spieler im Team-Scope (duties.eligibleDutyRecipients).
const PARENTS_AUDIENCE = 'eltern'

export interface ClubFunctions {
  /** Alle Funktionen inkl. archivierter, in Anzeigereihenfolge. */
  all: ClubFunctionOption[]
  /** Für neue Zuweisungen wählbar (nicht archiviert). */
  selectable: ClubFunctionOption[]
  label: (key: string) => string
  /** Trägt eine der Funktionen die Eigenschaft „zählt als Spieler“? */
  isPlayer: (keys: readonly string[] | null | undefined) => boolean
  externAllowed: (key: string) => boolean
  /** Dienst-Zielgruppen: wählbare Funktionen plus „Eltern“ (keine Funktion). */
  audienceOptions: { value: string; label: string }[]
  /** Anzeigename einer Dienst-Zielgruppe. */
  audienceLabel: (value: string) => string
  loaded: boolean
}

// Ein Abruf für alle Komponenten. useLiveUpdates ruft beim SSE-Event
// club-functions invalidateClubFunctions auf; alle eingehängten Hooks laden neu.
let cached: Promise<ClubFunctionOption[]> | null = null
const listeners = new Set<() => void>()

function fetchOptions(): Promise<ClubFunctionOption[]> {
  if (!cached) {
    cached = Promise.resolve(api.get<ClubFunctionOption[]>('/club-functions/options'))
      .then(r => (Array.isArray(r?.data) ? r.data : []))
      .catch(err => { cached = null; throw err })
  }
  return cached
}

/** Verwirft den Katalog und lädt ihn in allen eingehängten Hooks neu. */
export function invalidateClubFunctions() {
  cached = null
  listeners.forEach(l => l())
}

/** Nur für Tests: Cache zwischen Testfällen leeren. */
export function resetClubFunctionsCache() {
  cached = null
}

export function useClubFunctions(): ClubFunctions {
  const [all, setAll] = useState<ClubFunctionOption[]>([])
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    let active = true
    const load = () => {
      fetchOptions()
        .then(data => { if (active) { setAll(data); setLoaded(true) } })
        .catch(() => { if (active) setLoaded(true) })
    }
    load()
    listeners.add(load)
    return () => { active = false; listeners.delete(load) }
  }, [])

  return useMemo(() => {
    const byKey = new Map(all.map(f => [f.key, f]))
    return {
      all,
      selectable: all.filter(f => !f.archived),
      label: (key: string) => byKey.get(key)?.label ?? key,
      isPlayer: keys => !!keys?.some(k => byKey.get(k)?.is_player),
      externAllowed: (key: string) => !!byKey.get(key)?.extern_allowed,
      audienceOptions: [
        ...all.filter(f => !f.archived).map(f => ({ value: f.key, label: f.label })),
        { value: PARENTS_AUDIENCE, label: 'Eltern' },
      ],
      audienceLabel: (value: string) => value === PARENTS_AUDIENCE ? 'Eltern' : byKey.get(value)?.label ?? value,
      loaded,
    }
  }, [all, loaded])
}
