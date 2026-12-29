// Laufzeit-Konfiguration der Instanz (GET /api/instance, öffentlich): Vereins-
// identität und Analytics. Einmal je Seitenaufruf geladen und geteilt; Fehler
// ergeben die neutrale Konfiguration, damit Login und Datenschutzseite nie
// daran hängen bleiben.
import { useEffect, useState } from 'react'

export interface InstanceInfo {
  name: string
  short_name: string
  homepage_url: string
  logo_url: string
  // Quellcode dieser Instanz (AGPL-3.0 §13), verlinkt in Seitenleiste und Login.
  source_url: string
  analytics: { url: string; site_id: number } | null
  // Ende-zu-Ende-Verschlüsselung der Chats: aus, nur Schlüssel anlegen, an.
  chat_e2ee: '' | 'prepare' | 'on'
}

export const NEUTRAL_INSTANCE: InstanceInfo = {
  name: 'TeamWERK',
  short_name: 'TeamWERK',
  homepage_url: '',
  logo_url: '/logo.svg',
  source_url: 'https://github.com/team-stuttgart/teamwerk-oss',
  analytics: null,
  chat_e2ee: '',
}

let cached: Promise<InstanceInfo> | null = null

export function loadInstance(): Promise<InstanceInfo> {
  cached ??= fetch('/api/instance')
    .then(r => (r.ok ? (r.json() as Promise<Partial<InstanceInfo>>) : {}))
    .then(info => ({ ...NEUTRAL_INSTANCE, ...info }))
    .catch(() => NEUTRAL_INSTANCE)
  return cached
}

// useInstance liefert die Instanz-Identität; bis zur Antwort die neutrale.
export function useInstance(): InstanceInfo {
  const [info, setInfo] = useState<InstanceInfo>(NEUTRAL_INSTANCE)
  useEffect(() => {
    let cancelled = false
    void loadInstance().then(i => { if (!cancelled) setInfo(i) })
    return () => { cancelled = true }
  }, [])
  return info
}

export function __resetInstanceForTests(): void {
  cached = null
}
