// Hebt ein Sprungziel (?focus=…) kurz hervor: ein Akzent-Rand, der ausblendet.
// Bewusst über `outline` (Klasse `focus-flash` in index.css), nicht über
// Tailwinds `ring-*`: der Ring ist ein box-shadow, und die Variante matchday
// setzt an Kacheln und Terminkarten `box-shadow: none` — dort blieb er unsichtbar.
export const FOCUS_FLASH_CLASS = 'focus-flash'
/** Dauer der Animation `focus-flash` in index.css. */
export const FOCUS_FLASH_MS = 2400

export function flashFocus(el: HTMLElement) {
  el.classList.remove(FOCUS_FLASH_CLASS)
  // Reflow erzwingen, damit die Animation bei erneutem Sprung neu startet.
  void el.offsetWidth
  el.classList.add(FOCUS_FLASH_CLASS)
  // Ohne clearTimeout: ein Entfernen am abgehängten Element ist harmlos.
  setTimeout(() => el.classList.remove(FOCUS_FLASH_CLASS), FOCUS_FLASH_MS)
}
