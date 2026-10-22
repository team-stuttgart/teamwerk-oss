import { describe, test, expect, afterEach } from 'vitest'
import { canScrollY, findForwardTarget, handledNatively, installScrollForward } from './scrollForward'

// jsdom rechnet kein Layout: Maße und Position je Element von Hand setzen.
function box(el: HTMLElement, { scrollHeight = 0, clientHeight = 0, w = 0, h = 0 } = {}) {
  Object.defineProperty(el, 'scrollHeight', { configurable: true, value: scrollHeight })
  Object.defineProperty(el, 'clientHeight', { configurable: true, value: clientHeight })
  el.getBoundingClientRect = () => ({ width: w, height: h, top: 0, left: 0, right: w, bottom: h, x: 0, y: 0, toJSON: () => ({}) })
  return el
}

/** <main> (passt, scrollt nicht) mit Rand und einer Nachrichtenliste, die scrollt. */
function chatLayout() {
  document.body.innerHTML = `
    <main id="main" style="overflow:auto">
      <div id="rand">
        <div id="liste" class="overflow-y-auto" style="overflow-y:auto"><p id="msg">Hallo</p></div>
        <div id="klein" class="overflow-y-auto" style="overflow-y:auto"></div>
      </div>
    </main>`
  const main = box(document.getElementById('main')!, { scrollHeight: 600, clientHeight: 600, w: 1000, h: 600 })
  const liste = box(document.getElementById('liste')!, { scrollHeight: 2000, clientHeight: 500, w: 600, h: 500 })
  const klein = box(document.getElementById('klein')!, { scrollHeight: 300, clientHeight: 100, w: 200, h: 100 })
  return { main, liste, klein, rand: document.getElementById('rand')! }
}

afterEach(() => { document.body.innerHTML = '' })

describe('scrollForward', () => {
  test('canScrollY beachtet Richtung und Ende', () => {
    const { liste, main } = chatLayout()
    expect(canScrollY(liste, 10)).toBe(true)
    expect(canScrollY(liste, -10)).toBe(false) // schon oben
    liste.scrollTop = 1500
    expect(canScrollY(liste, 10)).toBe(false) // schon unten
    expect(canScrollY(main, 10)).toBe(false) // passt ganz hinein
  })

  test('Rand ohne scrollbaren Vorfahren ist nicht nativ, die Liste schon', () => {
    const { rand } = chatLayout()
    expect(handledNatively(rand, 10)).toBe(false)
    expect(handledNatively(document.getElementById('msg'), 10)).toBe(true)
  })

  test('Ziel ist die größte Fläche, die in die Richtung scrollen kann', () => {
    const { main, liste, klein } = chatLayout()
    expect(findForwardTarget(main, 10)).toBe(liste)
    liste.scrollTop = 1500
    expect(findForwardTarget(main, 10)).toBe(klein)
  })

  test('Rad auf dem Rand scrollt die Nachrichtenliste', () => {
    const { main, liste, rand } = chatLayout()
    const off = installScrollForward(main)
    rand.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }))
    expect(liste.scrollTop).toBe(120)
    off()
  })

  test('Strg + Rad (Zoom) und waagerechtes Rad bleiben unberührt', () => {
    const { main, liste, rand } = chatLayout()
    const off = installScrollForward(main)
    rand.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, ctrlKey: true, bubbles: true }))
    rand.dispatchEvent(new WheelEvent('wheel', { deltaY: 10, deltaX: 80, bubbles: true }))
    expect(liste.scrollTop).toBe(0)
    off()
  })

  test('bei offenem Dialog wird nichts weitergereicht', () => {
    const { main, liste, rand } = chatLayout()
    const dlg = document.createElement('div')
    dlg.setAttribute('aria-modal', 'true')
    document.body.appendChild(dlg)
    const off = installScrollForward(main)
    rand.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }))
    expect(liste.scrollTop).toBe(0)
    off()
  })

  test('Overlay mit position: fixed nimmt das Rad selbst', () => {
    const { main, liste, rand } = chatLayout()
    const overlay = document.createElement('div')
    overlay.style.position = 'fixed'
    rand.appendChild(overlay)
    const off = installScrollForward(main)
    overlay.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }))
    expect(liste.scrollTop).toBe(0)
    off()
  })

  test('nach dem Abmelden passiert nichts mehr', () => {
    const { main, liste, rand } = chatLayout()
    installScrollForward(main)()
    rand.dispatchEvent(new WheelEvent('wheel', { deltaY: 120, bubbles: true }))
    expect(liste.scrollTop).toBe(0)
  })
})
