// Seiten laden als eigene Chunks (App.tsx). Nach einem Release liefert der
// Server nur noch die Chunks des neuen Builds; ein offener Tab, der dann eine
// noch nicht geladene Seite öffnet, bekommt einen Ladefehler. Einmal neu laden
// holt index.html und damit die neuen Chunk-Namen.
//
// Die Sperre verhindert eine Reload-Schleife, falls der Chunk auch nach dem
// Neuladen fehlt (Server kaputt, offline): dann läuft der Fehler normal weiter.

const KEY = 'teamwerk.chunk-reload-at'
const LOCK_MS = 10_000

export function installChunkReload(win: Window = window, now: () => number = Date.now): void {
  win.addEventListener('vite:preloadError', (event) => {
    try {
      const last = Number(win.sessionStorage.getItem(KEY) || 0)
      if (now() - last < LOCK_MS) return
      win.sessionStorage.setItem(KEY, String(now()))
    } catch {
      // Ohne Storage keine Sperre — einmal neu laden ist trotzdem richtig.
    }
    event.preventDefault()
    win.location.reload()
  })
}
