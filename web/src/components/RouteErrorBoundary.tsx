import { Component, type ReactNode } from 'react'
import { AlertTriangle } from 'lucide-react'
import { BTN_PRIMARY } from '../lib/buttonStyles'

/**
 * Fängt Fehler einer Seite ab, statt die ganze App weiß werden zu lassen.
 * Wichtigster Fall: ein nachgeladener Seiten-Chunk (React.lazy) lädt nicht —
 * schlechtes Netz oder ein Deployment, nach dem der alte Chunk fehlt
 * (main.tsx lädt dann höchstens einmal pro Minute automatisch neu).
 * Der Aufrufer setzt `key` auf den Pfad, damit ein Seitenwechsel zurücksetzt.
 */
export default class RouteErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  render() {
    if (!this.state.failed) return this.props.children
    return (
      <div role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger flex items-start gap-2">
        <AlertTriangle className="w-4 h-4 mt-0.5 shrink-0" />
        <div className="flex-1">
          <p>Diese Seite konnte nicht geladen werden. Vielleicht gibt es eine neue Version oder das Netz ist gerade schwach.</p>
          <button onClick={() => window.location.reload()} className={`${BTN_PRIMARY} mt-3`}>
            Neu laden
          </button>
        </div>
      </div>
    )
  }
}
