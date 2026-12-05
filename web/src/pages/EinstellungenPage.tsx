import { Navigate, useSearchParams } from 'react-router-dom'
import { useAuth } from '../contexts/AuthContext'
import { LEGACY_SETTINGS_TABS, SETTINGS_AREAS } from '../lib/settingsAreas'

/**
 * `/einstellungen` hat keine eigene Seite: die Bereiche stehen direkt im Menü.
 * Alte Links `/einstellungen?tab=…` führen auf ihren neuen Bereich, sonst geht
 * es zum ersten Bereich, den der Server in navRoutes liefert
 * (policy.SettingsAreas).
 */
export default function EinstellungenPage() {
  const { navRoutes } = useAuth()
  const [params] = useSearchParams()
  const legacy = LEGACY_SETTINGS_TABS[params.get('tab') ?? '']
  if (legacy) return <Navigate to={legacy} replace />
  const first = SETTINGS_AREAS.find(a => navRoutes.includes(a.route))
  return <Navigate to={first?.route ?? '/'} replace />
}
