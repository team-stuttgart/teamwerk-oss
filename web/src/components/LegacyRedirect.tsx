import { Navigate, useLocation } from 'react-router-dom'
import { redirectTarget } from '../lib/settingsAreas'

// Alte Pfade (vor menue-einstellungen-system) → neue Unterseiten. Der Query-
// String bleibt erhalten, damit z. B. ?tab=… weiter greift.
export default function LegacyRedirect({ to }: { to: string }) {
  const { search } = useLocation()
  return <Navigate to={redirectTarget(to, search)} replace />
}
