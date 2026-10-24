import { useEffect, type RefObject } from 'react'

/**
 * Schließt ein offenes Dropdown, sobald der Nutzer daneben klickt/tippt oder
 * zu scrollen beginnt.
 *
 * Der Scroll-Teil ist kein Komfort, sondern nötig: die Filter-Dropdowns der
 * Kopfzeile liegen als `absolute`-Overlay über der Liste und „schlucken" dort
 * Touch-/Scroll-Gesten — die Seite wirkt unscrollbar, solange eines offen ist.
 * Nach `touchstart`/Scroll-Beginn ist das Overlay weg und die Geste scrollt
 * normal weiter. `capture: true` fängt das nicht-bubbelnde scroll-Event des
 * `<main>`-Containers (AppShell, `overflow-auto`) mit ab.
 *
 * Genau deshalb muss der Scroll-Handler das eigene Dropdown ausnehmen: mit
 * `capture` kommt auch das scroll-Event einer scrollbaren Liste *im* Dropdown
 * (Mannschafts-Filter, `max-h-72 overflow-y-auto`) hier an — ohne den Check
 * schloss sich das Dropdown beim ersten Scroll-Tick, lange Listen waren
 * unerreichbar.
 */
export function useDismissOnOutside(
  open: boolean,
  ref: RefObject<HTMLElement | null>,
  close: () => void,
) {
  useEffect(() => {
    if (!open) return
    // Eine Geste, die im Dropdown beginnt, bleibt dessen Geste: scrollt sie dabei die
    // Seite dahinter (Wischen über das Menü bis zur Kante des Kopfs), schließt das
    // nicht. Das Ende läuft kurz nach, weil iOS nach dem Loslassen weiterrollt.
    let gestureInside = false
    let release: ReturnType<typeof setTimeout> | undefined
    const inside = (e: Event) => !!ref.current && ref.current.contains(e.target as Node)
    const start = (e: Event) => {
      clearTimeout(release)
      gestureInside = inside(e)
      if (!gestureInside) close()
    }
    const end = () => {
      clearTimeout(release)
      release = setTimeout(() => { gestureInside = false }, 600)
    }
    const onScroll = (e: Event) => {
      if (!gestureInside && !inside(e)) close()
    }
    document.addEventListener('mousedown', start)
    document.addEventListener('touchstart', start, { passive: true })
    document.addEventListener('touchend', end, { passive: true })
    document.addEventListener('touchcancel', end, { passive: true })
    document.addEventListener('mouseup', end)
    window.addEventListener('scroll', onScroll, { capture: true, passive: true })
    return () => {
      clearTimeout(release)
      document.removeEventListener('mousedown', start)
      document.removeEventListener('touchstart', start)
      document.removeEventListener('touchend', end)
      document.removeEventListener('touchcancel', end)
      document.removeEventListener('mouseup', end)
      window.removeEventListener('scroll', onScroll, { capture: true })
    }
    // `close` kommt als stabile Setter-Referenz (useState) aus den Aufrufern.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open])
}
