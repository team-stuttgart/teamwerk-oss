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

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
