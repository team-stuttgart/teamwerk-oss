// Lädt libsignal (WebAssembly) genau einmal. Eigenes Modul, damit Tests die
// Datei von der Platte laden können.
import init from './signal'
import url from './signal_bg.wasm?url'

let ready: Promise<unknown> | null = null
export function loadSignal(): Promise<unknown> {
  ready ??= init({ module_or_path: url }).catch((e: unknown) => {
    ready = null
    throw e
  })
  return ready
}
