// Bildpaare für die Abnahme von ui-matchday: dieselbe Route einmal klassisch
// (Server A) und einmal mit UI_VARIANT=matchday (Server B).
// Aufruf: node shots.mjs <ids.json> <shots.txt> <ausgabe> <base-alt> <base-neu> [filter]
// filter: optionale Task-Präfixe, kommagetrennt (z. B. "0.6,1.1"), nimmt nur passende Zeilen auf.
import { appendFileSync, mkdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'

const require = createRequire(new URL('../../web/package.json', import.meta.url))
const { chromium } = require('@playwright/test')

const [idsFile, listFile, outDir, BASE_ALT, BASE_NEU, filter = ''] = process.argv.slice(2)
const ids = JSON.parse(readFileSync(idsFile, 'utf8'))
// lidar:ignore lidar:secret -- Wegwerf-Passwort der synthetischen Demo-DB, Server nur auf Loopback
const PASSWORD = 'Schulung2026!'
const PERSONAS = {
  vorstand: { email: 'vorstand@beispiel.de', mobile: false },
  trainer: { email: 'trainer@beispiel.de', mobile: false },
  'vorstand-mobil': { email: 'vorstand@beispiel.de', mobile: true },
  'trainer-mobil': { email: 'trainer@beispiel.de', mobile: true },
  eltern: { email: 'eltern.musterfrau@beispiel.de', mobile: false },
  'eltern-mobil': { email: 'eltern.musterfrau@beispiel.de', mobile: true },
  'anonym-mobil': { email: null, mobile: true },
  fan: { email: 'fan.ergebnis@beispiel.de', mobile: false },
  'fan-mobil': { email: 'fan.ergebnis@beispiel.de', mobile: true },
  'dienst-einladung-mobil': { email: 'dienst.einladung@beispiel.de', mobile: true },
  'dienst-einladung': { email: 'dienst.einladung@beispiel.de', mobile: false },
  'dienst-countdown-mobil': { email: 'dienst.countdown@beispiel.de', mobile: true },
  'dienst-teamziel-mobil': { email: 'dienst.teamziel@beispiel.de', mobile: true },
  'dienst-countdown': { email: 'dienst.countdown@beispiel.de', mobile: false },
}

const shots = readFileSync(listFile, 'utf8').split('\n')
  .map(l => l.trim()).filter(l => l && !l.startsWith('#'))
  .map(l => {
    const [task, persona, route, name, click, crop] = l.split('|').map(s => (s ?? '').trim())
    if (!PERSONAS[persona]) throw new Error(`Unbekannte Persona "${persona}" in: ${l}`)
    const resolved = route.replace(/\{(\w+)\}/g, (_, k) => {
      if (ids[k] == null) throw new Error(`Platzhalter {${k}} ohne Wert (ids.json)`)
      return ids[k]
    })
    return { task, persona, route: resolved, name, click, crop }
  })
  .filter(s => !filter || filter.split(',').some(f => s.task === f || s.task.startsWith(f + '.')))

for (const d of ['alt', 'neu']) mkdirSync(`${outDir}/${d}`, { recursive: true })
const browser = await chromium.launch()

async function context(base, persona) {
  const { email, mobile } = PERSONAS[persona]
  const ctx = await browser.newContext(mobile
    ? { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true, serviceWorkers: 'block', locale: 'de-DE', timezoneId: 'Europe/Berlin' }
    : { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1, serviceWorkers: 'block', locale: 'de-DE', timezoneId: 'Europe/Berlin' })
  // Live-Update-Streams (SSE) bleiben offen und belegen die sechs Verbindungen je Host;
  // spät nachgeladene Schriften hingen dann, und der Screenshot wartete darauf bis zum
  // Timeout. Für Standbilder werden die Streams nicht gebraucht.
  await ctx.route(/\/api\/(chat\/)?events(\?|$)/, route => route.abort())
  const page = await ctx.newPage()
  if (email) {
    await page.goto(base + '/login')
    await page.locator('input[autocomplete="username"]').fill(email)
    await page.locator('input[type="password"]').fill(PASSWORD)
    await page.locator('input[type="password"]').press('Enter')
    await page.waitForFunction(() => !location.pathname.startsWith('/login'), null, { timeout: 15000 })
  }
  await page.close() // jede Aufnahme bekommt eine frische Seite: offene SSE-Streams (Limit 6 je Host) blockieren sonst spätere Abrufe
  return { ctx }
}

// Warten, bis die Seite steht. Nicht auf „networkidle“: die App hält SSE-Streams
// offen, das Netz wird nie ruhig (jeder Aufruf liefe 30 s ins Timeout).
async function settle(page) {
  await page.waitForLoadState('load').catch(() => {})
  await page.waitForFunction(() => !document.querySelector('.animate-pulse, .animate-spin'), null, { timeout: 8000 }).catch(() => {})
  // Textplatzhalter („Laden…“) ohne Pulse-Klasse: ebenfalls abwarten
  await page.waitForFunction(() => !/^\s*Laden…?\s*$/m.test(document.querySelector('main')?.innerText ?? ''), null, { timeout: 10000 }).catch(() => {})
  await page.waitForTimeout(400)
  // Hängt die Seite trotzdem in „Laden…“ (Race beim ersten Abruf nach Token-Refresh), einmal neu laden
  for (let i = 0; i < 2; i++) {
    const stuck = await page.evaluate(() => /^\s*Laden…?\s*$/m.test(document.querySelector('main')?.innerText ?? ''))
    if (!stuck) break
    await page.reload()
    await page.waitForLoadState('load').catch(() => {})
    await page.waitForTimeout(2500)
  }
}

// KOPF_MESSUNG=<datei>: misst je Aufnahme (nur neu) Seitenkopf und Titel, eine JSON-Zeile pro Seite.
// Grundlage, um abweichende Köpfe (Schriftgröße, Lage des Titels) zu finden.
async function measureHeader(page, s) {
  const m = await page.evaluate(() => {
    const main = document.querySelector('main')?.getBoundingClientRect()
    const h1 = document.querySelector('main h1')
    if (!h1 || !main) return null
    const head = h1.closest('.ui-page-header, .ui-hero, .ui-chat-head')
    const r = h1.getBoundingClientRect(), cs = getComputedStyle(h1)
    const hr = head?.getBoundingClientRect()
    const textLeft = (() => { const rg = document.createRange(); rg.selectNodeContents(h1); return rg.getBoundingClientRect().left })()
    return {
      head: head ? [...head.classList].filter(c => c.startsWith('ui-') || c === 'flex').join(' ') : null,
      headTop: hr ? Math.round(hr.top) : null, headH: hr ? Math.round(hr.height) : null,
      titleLeft: Math.round(textLeft - main.left), titleTop: Math.round(r.top - (hr?.top ?? main.top)),
      fontSize: cs.fontSize, lineHeight: cs.lineHeight, cls: h1.className,
    }
  })
  appendFileSync(process.env.KOPF_MESSUNG, JSON.stringify({ name: s.name, route: s.route, ...m }) + '\n')
}

async function shoot(page, base, s, file) {
  // Die offene SPA hält sechs SSE-Streams (Limit pro Host: 6); ohne freie Verbindung hängt jede
  // weitere Navigation. about:blank gibt sie vorher frei.
  await page.goto('about:blank')
  await page.goto(base + s.route)
  await settle(page)
  if (s.click) {
    // Alternativen mit „;“: klassisch und matchday heißen Knöpfe teils anders
    // (Hamburger „Menü öffnen“ ↔ Tab „Mehr“). Der erste sichtbare Treffer gewinnt.
    // Mehrere Schritte mit „>“ (z. B. „Aktionen > Absagen“), je Schritt Alternativen mit „;“.
    for (const step of s.click.split('>').map(x => x.trim())) {
      let done = false
      for (const name of step.split(';').map(x => x.trim())) {
        const target = page.getByRole('button', { name, exact: false })
          .or(page.getByRole('tab', { name, exact: false }))
          .or(page.getByRole('menuitem', { name, exact: false }))
          .or(page.getByRole('link', { name, exact: false })).filter({ visible: true }).first()
        if (await target.count()) {
          await target.click({ timeout: 5000 }).then(() => { done = true }).catch(() => {})
          if (done) break
        }
      }
      if (!done) { console.warn(`  ! Klick „${step}“ nicht möglich`); break }
      await page.waitForTimeout(300)
    }
    await settle(page)
  }
  await page.waitForTimeout(2500)
  if (process.env.KOPF_MESSUNG && base === BASE_NEU) await measureHeader(page, s)
  if (s.crop) {
    const el = page.locator(s.crop).first()
    if (await el.count()) { await el.screenshot({ path: file, type: 'jpeg', quality: 80 }); return }
    console.warn(`  ! Ausschnitt ${s.crop} nicht gefunden – ganzer Bildschirm`)
  }
  await page.screenshot({ path: file, type: 'jpeg', quality: 80 })
}

for (const persona of [...new Set(shots.map(s => s.persona))]) {
  const sessions = { alt: await context(BASE_ALT, persona), neu: await context(BASE_NEU, persona) }
  for (const s of shots.filter(x => x.persona === persona)) {
    for (const [which, base] of [['alt', BASE_ALT], ['neu', BASE_NEU]]) {
      // Ein hängender Aufruf (z. B. Warten auf Schriften) darf den Lauf nicht abbrechen:
      // einmal mit frischer Seite wiederholen, dann melden und weitermachen.
      let ok = false
      for (let attempt = 1; attempt <= 2 && !ok; attempt++) {
        const page = await sessions[which].ctx.newPage()
        try {
          await shoot(page, base, s, `${outDir}/${which}/${s.name}.jpg`)
          ok = true
        } catch (e) {
          console.warn(`  ! ${s.name} (${which}) Versuch ${attempt}: ${e.message.split('\n')[0]}`)
        } finally {
          await page.close().catch(() => {})
        }
      }
    }
    console.log(`  ${s.task.padEnd(4)} ${s.name}  ←  ${persona} ${s.route}${s.click ? ` [${s.click}]` : ''}`)
  }
  await sessions.alt.ctx.close(); await sessions.neu.ctx.close()
}
await browser.close()
