// Legt die erzeugten Folien zum Weitergeben ab (Aufruf über `make folien-export`):
//
//   <ziel>/TeamWERK-Schulung.html  eine Datei, Logo und Screenshots eingebettet
//   <ziel>/TeamWERK-Schulung.pdf   eine 16:9-Seite je Folie
//
// Quelle ist docs/schulung/folien/ (make folien bzw. make schulung). Die Schriften lädt die
// HTML-Datei weiter von Google Fonts (ohne Netz: Ersatzschrift); im PDF sind sie eingebettet.
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const src = resolve(here, '..', 'folien')
const out = resolve(process.argv[2] ?? join(here, '..', 'ausgabe'))
const require = createRequire(resolve(here, '..', '..', '..', 'web', 'package.json'))
const { chromium } = require('@playwright/test')

let html = readFileSync(join(src, 'index.html'), 'utf8')
const data = (file, type) => `data:${type};base64,${readFileSync(join(src, file)).toString('base64')}`
let n = 0
html = html.replace(/src="(img\/[^"]+\.jpg)"/g, (_, f) => (n++, `src="${data(f, 'image/jpeg')}"`))
html = html.replace(/src="logo\.svg"/g, () => `src="${data('logo.svg', 'image/svg+xml')}"`)
// eingebettet nicht mehr „lazy“: sonst fehlen Bilder im Druck
html = html.replace(/ loading="lazy"/g, '')

mkdirSync(out, { recursive: true })
const htmlFile = join(out, 'TeamWERK-Schulung.html')
writeFileSync(htmlFile, html)

const browser = await chromium.launch()
try {
  const page = await browser.newPage()
  await page.goto(pathToFileURL(htmlFile).href, { waitUntil: 'networkidle' })
  await page.evaluate(() => document.fonts.ready)
  await page.pdf({ path: join(out, 'TeamWERK-Schulung.pdf'), printBackground: true, preferCSSPageSize: true })
} finally {
  await browser.close()
}
console.log(`export: ${n} Bilder eingebettet → ${htmlFile}, TeamWERK-Schulung.pdf`)
