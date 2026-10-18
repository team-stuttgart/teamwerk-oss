import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App'
import { awaitTelemetryInit, initTelemetry, isTelemetryHost } from './lib/telemetry'
import { loadInstance } from './lib/instance'
import { installChunkReload } from './lib/chunkReload'

installChunkReload()

if (isTelemetryHost(window.location.hostname)) {
  awaitTelemetryInit()
  void loadInstance().then(({ analytics }) => initTelemetry(analytics?.url, analytics?.site_id))
}

// Nach einem Deployment kann ein nachgeladener Seiten-Chunk der alten Version
// fehlen (neue Hashes). Vite meldet das als vite:preloadError — dann neu laden.
// Höchstens einmal pro Minute: fehlt der Chunk auch danach (oder ist
// sessionStorage gesperrt), läuft der Fehler weiter zur RouteErrorBoundary in
// AppShell, die einen Hinweis mit „Neu laden“ zeigt — keine Schleife, keine
// weiße Seite.
const RELOAD_KEY = 'teamwerk-chunk-reload-at'
window.addEventListener('vite:preloadError', event => {
  try {
    const last = Number(sessionStorage.getItem(RELOAD_KEY) ?? 0)
    if (Date.now() - last < 60_000) return
    sessionStorage.setItem(RELOAD_KEY, String(Date.now()))
  } catch {
    return
  }
  event.preventDefault()
  window.location.reload()
})

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
