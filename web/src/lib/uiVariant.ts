/**
 * Oberflächen-Variante der Instanz (`UI_VARIANT`, vom Server als `<html data-ui>`
 * gesetzt, siehe `internal/app/ui_variant.go`). Sie ändert sich zur Laufzeit
 * nicht; das Aussehen steuert `index.css`, hier wird nur gelesen, wo die
 * Struktur abweicht (Tab-Leiste unten in `matchday`).
 */
export type UiVariant = '' | 'eckfahne' | 'matchday'

export function uiVariant(): UiVariant {
  if (typeof document === 'undefined') return ''
  const v = document.documentElement.dataset.ui
  return v === 'eckfahne' || v === 'matchday' ? v : ''
}

/** Hook-Form für Komponenten; liest bei jedem Render (billig, kein State nötig). */
export function useUiVariant(): UiVariant {
  return uiVariant()
}
