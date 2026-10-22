/**
 * Senkrechtes Scrollen ohne Ziel weiterreichen.
 *
 * Seiten wie Chat oder Termine-Tabelle füllen <main> genau aus und scrollen in
 * einer inneren Fläche. Der Rand drumherum (Polster von <main>, Kartenrahmen,
 * Spalten daneben, Kopfleisten) ist selbst nicht scrollbar: Mausrad, Trackpad
 * oder Wischen dort verpufften, man musste erst in die Fläche zielen.
 *
 * Findet ein Scroll-Ereignis kein Element, das es aufnimmt, scrollt diese
 * Weiterleitung die größte scrollbare Fläche im Inhalt. Das Aussehen ändert sich
 * nicht. Ausgenommen sind Dialoge und Overlays (`position: fixed`,
 * `aria-modal`), Zoom (Strg + Rad, Zwei-Finger-Geste) und waagerechte Gesten.
 */

const SCROLLABLE = /(auto|scroll|overlay)/

function isScrollableY(el: Element): boolean {
  if (el.scrollHeight <= el.clientHeight + 1) return false
  return SCROLLABLE.test(getComputedStyle(el).overflowY)
}

/** Kann `el` in Richtung `dy` (>0 nach unten) noch weiter scrollen? */
export function canScrollY(el: Element, dy: number): boolean {
  if (!isScrollableY(el)) return false
  if (dy > 0) return el.scrollTop + el.clientHeight < el.scrollHeight - 1
  if (dy < 0) return el.scrollTop > 0
  return true
}

/**
 * Nimmt der Browser das Ereignis selbst? Ja, wenn ein Vorfahre des Ziels in die
 * Richtung scrollen kann oder Scroll-Verkettung mit `overscroll-behavior`
 * unterbindet. `dy === 0` (Touch-Beginn): jeder scrollbare Vorfahre zählt.
 * Ein fixierter Vorfahre (Dialog, Overlay, Menü) schließt die Weiterleitung aus.
 */
export function handledNatively(target: EventTarget | null, dy: number): boolean {
  let el = target instanceof Element ? target : null
  while (el && el !== document.documentElement) {
    if (dy === 0 ? isScrollableY(el) : canScrollY(el, dy)) return true
    const style = getComputedStyle(el)
    if (style.position === 'fixed') return true
    if (style.overscrollBehaviorY === 'contain' || style.overscrollBehaviorY === 'none') {
      if (isScrollableY(el)) return true
    }
    el = el.parentElement
  }
  return false
}

function insideFixed(el: Element, root: Element): boolean {
  for (let p: Element | null = el; p && p !== root; p = p.parentElement) {
    if (getComputedStyle(p).position === 'fixed') return true
  }
  return false
}

/** Größte sichtbare Fläche in `root` (inkl. `root`), die in Richtung `dy` scrollen kann. */
export function findForwardTarget(root: Element, dy: number): Element | null {
  // Scrollflächen tragen hier durchweg eine overflow-Klasse (Tailwind); das
  // vermeidet einen Lauf über alle Knoten bei jedem Rad-Ereignis.
  const candidates = [root, ...root.querySelectorAll('[class*="overflow-"]')]
  let best: Element | null = null
  let bestArea = 0
  for (const el of candidates) {
    if (!canScrollY(el, dy)) continue
    const r = el.getBoundingClientRect()
    const area = r.width * r.height
    if (area <= bestArea) continue
    if (insideFixed(el, root)) continue
    best = el
    bestArea = area
  }
  return best
}

function wheelPixels(e: WheelEvent, el: Element): number {
  if (e.deltaMode === 1) return e.deltaY * 16
  if (e.deltaMode === 2) return e.deltaY * el.clientHeight
  return e.deltaY
}

function modalOpen(): boolean {
  return document.querySelector('[aria-modal="true"]') !== null
}

/** Hängt die Weiterleitung an das Dokument; `root` ist das <main> der App. Gibt das Abmelden zurück. */
export function installScrollForward(root: HTMLElement): () => void {
  let inertia = 0

  const stopInertia = () => {
    if (inertia) cancelAnimationFrame(inertia)
    inertia = 0
  }

  const onWheel = (e: WheelEvent) => {
    if (e.ctrlKey || e.deltaY === 0 || Math.abs(e.deltaX) > Math.abs(e.deltaY)) return
    if (modalOpen() || handledNatively(e.target, e.deltaY)) return
    const el = findForwardTarget(root, e.deltaY)
    if (!el) return
    stopInertia()
    el.scrollTop += wheelPixels(e, el)
  }

  // Touch: Entscheidung beim ersten deutlichen Zug, dann folgt die Fläche dem
  // Finger und läuft nach dem Loslassen mit der letzten Geschwindigkeit aus.
  let active = false
  let decided = false
  let startX = 0
  let lastY = 0
  let lastT = 0
  let velocity = 0
  let target: Element | null = null

  const onTouchStart = (e: TouchEvent) => {
    stopInertia()
    active = e.touches.length === 1 && !modalOpen() && !handledNatively(e.target, 0)
    decided = false
    target = null
    if (!active) return
    startX = e.touches[0].clientX
    lastY = e.touches[0].clientY
    lastT = e.timeStamp
    velocity = 0
  }

  const onTouchMove = (e: TouchEvent) => {
    if (!active || e.touches.length !== 1) { active = false; return }
    const t = e.touches[0]
    const dy = lastY - t.clientY
    if (!decided) {
      if (Math.abs(dy) < 4 && Math.abs(t.clientX - startX) < 4) return
      decided = true
      if (Math.abs(t.clientX - startX) > Math.abs(dy)) { active = false; return }
      target = findForwardTarget(root, dy)
      if (!target) { active = false; return }
    }
    target!.scrollTop += dy
    const dt = Math.max(1, e.timeStamp - lastT)
    velocity = dy / dt
    lastY = t.clientY
    lastT = e.timeStamp
  }

  const onTouchEnd = () => {
    if (!active || !target) { active = false; return }
    active = false
    const el = target
    let v = velocity * 16 // px je Frame
    const step = () => {
      if (Math.abs(v) < 0.5) { inertia = 0; return }
      el.scrollTop += v
      v *= 0.95
      inertia = requestAnimationFrame(step)
    }
    if (Math.abs(v) >= 0.5) inertia = requestAnimationFrame(step)
  }

  const opts = { passive: true } as const
  document.addEventListener('wheel', onWheel, opts)
  document.addEventListener('touchstart', onTouchStart, opts)
  document.addEventListener('touchmove', onTouchMove, opts)
  document.addEventListener('touchend', onTouchEnd, opts)
  document.addEventListener('touchcancel', onTouchEnd, opts)
  return () => {
    stopInertia()
    document.removeEventListener('wheel', onWheel)
    document.removeEventListener('touchstart', onTouchStart)
    document.removeEventListener('touchmove', onTouchMove)
    document.removeEventListener('touchend', onTouchEnd)
    document.removeEventListener('touchcancel', onTouchEnd)
  }
}
