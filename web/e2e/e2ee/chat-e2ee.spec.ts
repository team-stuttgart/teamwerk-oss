import { execFileSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { test, expect, type Browser, type Page } from '@playwright/test'

// Ende-zu-Ende-Verschlüsselung im echten Browser: je Person ein eigener
// Browser-Kontext (= eigenes Gerät), echte WebCrypto und IndexedDB. Geprüft wird
// neben der Anzeige auch der Server: kein Klartext in Datenbank und Bild-Ordner.
const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
const PASSWORD = 'E2ETestPassword!'
const ADMIN = 'e2e@test.local'
const UWE = 'user1@test.local'
const UTA = 'user2@test.local'
const UDO = 'user3@test.local'

interface Person {
  page: Page
  code: string
  token: string
  id: number
}
const codes = new Map<string, string>()

async function device(browser: Browser, email: string): Promise<Person> {
  const ctx = await browser.newContext({ serviceWorkers: 'block', viewport: { width: 1280, height: 800 } })
  const page = await ctx.newPage()
  await page.goto('/login')
  await page.locator('input[autocomplete="username"]').fill(email)
  await page.locator('input[autocomplete="current-password"]').fill(PASSWORD)
  const login = page.waitForResponse((r) => r.url().endsWith('/api/auth/login'))
  await page.getByRole('button', { name: 'Anmelden' }).click()
  const body = await (await login).json()
  const token: string = body.access_token
  await expect(page).toHaveURL(/\/$/, { timeout: 15_000 })
  const id = JSON.parse(Buffer.from(token.split('.')[1], 'base64url').toString())
  return { page, code: codes.get(email) ?? '', token, id: Number(id.uid) }
}

async function setUp(p: Person, email: string) {
  await p.page.goto('/chat')
  await p.page.getByRole('button', { name: 'Verschlüsselung einrichten' }).click()
  p.code = (await p.page.getByTestId('recovery-code').innerText()).trim()
  codes.set(email, p.code)
  await p.page.getByLabel('Ich habe den Code gespeichert.').check()
  await p.page.getByRole('button', { name: 'Einrichten', exact: true }).click()
  await expect(p.page.getByRole('dialog')).toHaveCount(0)
  await expect(p.page.getByRole('button', { name: 'Verschlüsselung einrichten' })).toHaveCount(0)
}

// Bringt ein Gerät in den Zustand „bereit": beim ersten Mal einrichten, sonst
// mit dem Wiederherstellungscode entsperren.
async function ready(browser: Browser, email: string): Promise<Person> {
  const p = await device(browser, email)
  if (!codes.has(email)) {
    await setUp(p, email)
    return p
  }
  await p.page.goto('/chat')
  await p.page.getByRole('button', { name: 'Code eingeben' }).click()
  await p.page.getByLabel('Wiederherstellungscode').fill(codes.get(email)!)
  await p.page.getByRole('button', { name: 'Entsperren' }).click()
  await expect(p.page.getByRole('dialog')).toHaveCount(0)
  return p
}

async function call(p: Person, method: 'POST' | 'DELETE', url: string, data?: unknown) {
  const res = await p.page.request.fetch(`/api${url}`, { method, data, headers: { Authorization: `Bearer ${p.token}` } })
  expect(res.ok(), `${method} ${url}: ${res.status()}`).toBe(true)
  return res
}

const input = (p: Person) => p.page.getByPlaceholder('Nachricht schreiben…')
async function send(p: Person, text: string) {
  await input(p).fill(text)
  await input(p).press('Enter')
  await sees(p, text)
  await expect(input(p)).toHaveValue('')
}
// Nur im Nachrichtenverlauf suchen, nicht in der Vorschau der Chat-Liste.
const thread = (p: Person) => p.page.locator('[data-windowed-scroll]')
const sees = (p: Person, text: string) => expect(thread(p).getByText(text)).toBeVisible()

function serverFiles(): Buffer {
  const parts = ['e2e.db-e2ee', 'e2e.db-e2ee-wal'].map((f) => path.join(ROOT, f)).filter(existsSync).map((f) => readFileSync(f))
  return Buffer.concat(parts)
}

test.describe.configure({ mode: 'serial' })

test('Einzelchat: beide lesen, der Server nicht', async ({ browser }) => {
  const uwe = await ready(browser, UWE)
  const admin = await ready(browser, ADMIN)
  admin.token = await adminRoleToken(admin)
  await call(admin, 'POST', '/chat/conversations', { type: 'direct', userId: uwe.id })
  await admin.page.goto(`/chat?openUser=${uwe.id}`)
  await expect(input(admin)).toBeVisible()

  const hello = `Geheim-${randomUUID()}`
  await send(admin, hello)
  await uwe.page.goto('/chat')
  await uwe.page.getByText('E2E Admin', { exact: true }).first().click()
  await expect(input(uwe)).toBeVisible()
  await sees(uwe, hello)
  await expect(thread(uwe).getByText('Ab hier verschlüsselt')).toHaveCount(0)

  // Antwort kommt live an, ohne Neuladen.
  const answer = `Antwort-${randomUUID()}`
  await send(uwe, answer)
  await sees(admin, answer)

  // Bearbeiten.
  const edited = `Bearbeitet-${randomUUID()}`
  await thread(uwe).getByText(answer).click({ button: 'right' })
  await uwe.page.getByRole('button', { name: 'Bearbeiten', exact: true }).click()
  await input(uwe).fill(edited)
  await input(uwe).press('Enter')
  await sees(admin, edited)

  // Bild: lesbar beim Gegenüber, verschlüsselt auf dem Server.
  const png = Buffer.from(
    await admin.page.evaluate(() => {
      const el = document.createElement('canvas')
      el.width = 40
      el.height = 30
      el.getContext('2d')!.fillRect(0, 0, 20, 20)
      return el.toDataURL('image/png').split(',')[1]
    }),
    'base64',
  )
  await admin.page.locator('input[type="file"]').first().setInputFiles({ name: 'bild.png', mimeType: 'image/png', buffer: png })
  await input(admin).fill('Bild dazu')
  await input(admin).press('Enter')
  const img = uwe.page.locator('[data-windowed-scroll] img[src^="blob:"]')
  await expect(img).toHaveCount(1)
  await expect.poll(() => img.evaluate((el: HTMLImageElement) => [el.naturalWidth, el.naturalHeight])).toEqual([40, 30])

  // Sicherheitsnummern stimmen überein.
  const number = async (p: Person, other: Person) => {
    await p.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ }).click()
    const text = await p.page.getByTestId(`safety-${other.id}`).innerText()
    await p.page.getByRole('button', { name: 'Schließen' }).click()
    return text
  }
  expect(await number(admin, uwe)).toBe(await number(uwe, admin))

  // Suche auf dem Gerät.
  await admin.page.getByRole('button', { name: 'Nachrichten durchsuchen' }).click()
  await admin.page.getByRole('textbox', { name: 'Suchbegriff' }).fill(hello.slice(0, 16))
  await expect(admin.page.getByRole('dialog').getByText(hello.slice(0, 16))).toBeVisible()

  // Gruppe mit altem Klartextverlauf: er bleibt lesbar, die Grenze ist sichtbar.
  await admin.page.goto('/chat')
  await admin.page.getByText('E2E Chat', { exact: true }).first().click()
  await sees(admin, 'E2E Nachricht 1')
  await expect(thread(admin).getByText('Ab hier verschlüsselt')).toHaveCount(0)
  const mixed = `Gruppe-neu-${randomUUID()}`
  await send(admin, mixed)
  await expect(thread(admin).getByText('Ab hier verschlüsselt')).toHaveCount(1)

  const raw = serverFiles()
  // Gegenprobe: der alte Klartextverlauf wird in denselben Dateien gefunden.
  expect(raw.includes('E2E Nachricht 1')).toBe(true)
  for (const secret of [hello, answer, edited, mixed, 'Bild dazu', uwe.code, admin.code]) {
    expect(raw.includes(secret), `Klartext in der Datenbank: ${secret}`).toBe(false)
  }
  const files = readdirSync(path.join(ROOT, 'e2e.db-e2ee-media')).filter((f) => f.endsWith('.enc'))
  expect(files).toHaveLength(1)
  expect(readFileSync(path.join(ROOT, 'e2e.db-e2ee-media', files[0])).subarray(0, 4).toString()).toBe('TWE1')

  await uwe.page.context().close()
  await admin.page.context().close()
})

test('Gruppenchat: Nachzügler, Austritt und Beitritt wechseln den Schlüssel', async ({ browser }) => {
  const admin = await ready(browser, ADMIN)
  const uwe = await ready(browser, UWE)
  const uta = await device(browser, UTA) // noch ohne Schlüssel
  // Gruppen anlegen und verwalten braucht vereinsweiten Kontakt (Admin-Rolle).
  admin.token = await adminRoleToken(admin)
  const res = await call(admin, 'POST', '/chat/conversations', { type: 'group', name: 'E2EE Gruppe', memberIds: [uwe.id, uta.id] })
  const conv = (await res.json()).id as number
  const open = async (p: Person) => {
    await p.page.goto('/chat')
    await p.page.getByText('E2EE Gruppe', { exact: true }).first().click()
    await expect(input(p)).toBeVisible()
  }
  await open(admin)
  await open(uwe)

  const first = `Gruppe-eins-${randomUUID()}`
  await send(admin, first)
  await sees(uwe, first)

  // Uta richtet erst jetzt ein und bekommt den Chat-Schlüssel nachgereicht.
  await setUp(uta, UTA)
  await open(uta)
  await sees(uta, first)
  const fromUta = `Von-Uta-${randomUUID()}`
  await send(uta, fromUta)
  await sees(admin, fromUta)
  await sees(uwe, fromUta)

  // Umfrage: Texte nur auf den Geräten.
  const question = `Frage-${randomUUID()}`
  await admin.page.getByRole('button', { name: /Umfrage/ }).first().click()
  const dialog = admin.page.getByRole('dialog', { name: 'Umfrage erstellen' })
  await dialog.getByPlaceholder('Frage eingeben…').fill(question)
  await dialog.getByPlaceholder(/Option|Antwort/).nth(0).fill('Dienstag-Option')
  await dialog.getByPlaceholder(/Option|Antwort/).nth(1).fill('Mittwoch-Option')
  await dialog.getByRole('button', { name: /erstellen|senden/i }).last().click()
  await sees(uwe, question)
  await sees(uwe, 'Mittwoch-Option')

  // Uwe wird entfernt: der nächste Schlüssel geht nur noch an Admin und Uta.
  await call(admin, 'DELETE', `/chat/conversations/${conv}/members/${uwe.id}`)
  const afterLeave = `Ohne-Uwe-${randomUUID()}`
  await send(admin, afterLeave)
  await sees(uta, afterLeave)
  const uweKeys = await (await uwe.page.request.get(`/api/chat/conversations/${conv}/keys`, { headers: { Authorization: `Bearer ${uwe.token}` } })).json()
  expect(uweKeys.epoch).toBe(2)
  expect(uweKeys.wraps.map((w: { epoch: number }) => w.epoch)).toEqual([1])

  // Udo kommt neu dazu und sieht nur, was danach geschrieben wird.
  const udo = await ready(browser, UDO)
  await call(admin, 'POST', `/chat/conversations/${conv}/members`, { userId: udo.id })
  await open(udo)
  const welcome = `Willkommen-${randomUUID()}`
  await send(admin, welcome)
  await sees(udo, welcome)
  await sees(uta, welcome)
  await expect(udo.page.getByText(afterLeave)).toHaveCount(0)
  await expect(udo.page.getByText(first)).toHaveCount(0)

  const raw = serverFiles()
  for (const secret of [first, fromUta, question, 'Mittwoch-Option', afterLeave, welcome]) {
    expect(raw.includes(secret), `Klartext in der Datenbank: ${secret}`).toBe(false)
  }
})

async function adminRoleToken(p: Person): Promise<string> {
  const res = await call(p, 'POST', '/auth/admin-role', { password: PASSWORD })
  const body = await res.json()
  return body.access_token
}

test('Neues Gerät: falscher Code öffnet nichts, der richtige den ganzen Verlauf', async ({ browser }) => {
  const uta = await device(browser, UTA)
  await uta.page.goto('/chat')
  await uta.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await expect(uta.page.getByText('Verschlüsselte Nachricht').first()).toBeVisible()

  // Ohne Schlüssel wird nichts gesendet, auch nicht im Klartext.
  await input(uta).fill('darf nicht raus')
  await input(uta).press('Enter')
  await expect(uta.page.getByText(/Bitte zuerst die Verschlüsselung/)).toBeVisible()
  await expect(input(uta)).toHaveValue('darf nicht raus')

  await uta.page.getByRole('button', { name: 'Code eingeben' }).click()
  await uta.page.getByLabel('Wiederherstellungscode').fill('0000-0000-0000-0000-0000-0000-0000-0000')
  await uta.page.getByRole('button', { name: 'Entsperren' }).click()
  await expect(uta.page.getByRole('alert')).toContainText('Der Code stimmt nicht')
  await uta.page.getByLabel('Wiederherstellungscode').fill(codes.get(UTA)!)
  await uta.page.getByRole('button', { name: 'Entsperren' }).click()
  await expect(uta.page.getByText(/^Gruppe-eins-/)).toBeVisible()
  await expect(uta.page.getByText(/^Willkommen-/).last()).toBeVisible()

  // Der Schlüssel übersteht das Neuladen.
  await uta.page.reload()
  await uta.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await expect(uta.page.getByText(/^Willkommen-/).last()).toBeVisible()
})

test('Neuer Wiederherstellungscode: Verlauf bleibt, nur der neue Code entsperrt', async ({ browser }) => {
  const uta = await ready(browser, UTA)
  // Zweites, noch gesperrtes Gerät, das vor dem Wechsel geladen wurde.
  const other = await device(browser, UTA)
  await other.page.goto('/chat')
  await expect(other.page.getByRole('button', { name: 'Code eingeben' })).toBeVisible()

  await uta.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await uta.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ }).click()
  await uta.page.getByRole('button', { name: 'Neuen Wiederherstellungscode erstellen' }).click()
  const old = codes.get(UTA)!
  const fresh = (await uta.page.getByTestId('recovery-code').innerText()).trim()
  expect(fresh).not.toBe(old)
  await uta.page.getByLabel('Ich habe den Code gespeichert.').check()
  await uta.page.getByRole('button', { name: 'Code übernehmen' }).click()
  await expect(uta.page.getByRole('button', { name: 'Neuen Wiederherstellungscode erstellen' })).toBeVisible()
  codes.set(UTA, fresh)

  await other.page.getByRole('button', { name: 'Code eingeben' }).click()
  await other.page.getByLabel('Wiederherstellungscode').fill(old)
  await other.page.getByRole('button', { name: 'Entsperren' }).click()
  await expect(other.page.getByRole('alert')).toContainText('Der Code stimmt nicht')
  await other.page.getByLabel('Wiederherstellungscode').fill(fresh)
  await other.page.getByRole('button', { name: 'Entsperren' }).click()
  await other.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await sees(other, 'Willkommen-')
  expect(serverFiles().includes(fresh)).toBe(false)
})

test('Meldung: nur die zuständige Person liest sie, mit Echtheitsnachweis', async ({ browser }) => {
  // Udo wird Vorstand und damit für Kinderschutz zuständig (Seed-Rechte).
  execFileSync('sqlite3', [
    path.join(ROOT, 'e2e.db-e2ee'),
    `INSERT INTO members (first_name, last_name, user_id, join_date) SELECT 'Udo', 'Drei', id, '2020-01-01' FROM users WHERE email='${UDO}';
     INSERT INTO member_club_functions (member_id, function) SELECT m.id, 'vorstand' FROM members m JOIN users u ON u.id = m.user_id WHERE u.email='${UDO}';`,
  ])
  const uta = await ready(browser, UTA)
  await uta.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await thread(uta).getByText(/^Willkommen-/).click({ button: 'right' })
  await uta.page.getByRole('button', { name: 'Melden', exact: true }).click()
  const dialog = uta.page.getByRole('dialog', { name: 'Nachricht melden' })
  await dialog.getByLabel(/Was ist passiert/).fill('Hinweis-geheim')
  await dialog.getByRole('button', { name: 'Melden' }).click()
  await expect(uta.page.getByText('Meldung gesendet')).toBeVisible()

  const udo = await ready(browser, UDO)
  await udo.page.goto('/kinderschutz')
  await expect(udo.page.getByText('Hinweis-geheim')).toBeVisible()
  const reported = udo.page.locator('.bg-brand-danger-light').filter({ hasText: /Willkommen-/ })
  // Frisches Gerät: es kennt den Schlüssel der gemeldeten Person noch nicht.
  await expect(reported).toContainText('Schlüssel nicht abgeglichen')
  await udo.page.goto('/chat')
  await udo.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await sees(udo, 'Willkommen-')
  await udo.page.goto('/kinderschutz')
  await expect(reported).toContainText('Echtheit geprüft')
  expect(serverFiles().includes('Hinweis-geheim')).toBe(false)
  await udo.page.getByRole('button', { name: 'Abschließen' }).click()
  await expect(udo.page.getByText(/abgeschlossen/)).toBeVisible()
})

// Ersetzt die Kamera durch ein Video, das den QR-Code des anderen Geräts zeigt.
// Bildweg und Erkennung sind echt, nur die Quelle nicht.
async function pointCameraAt(p: Person, svg: string) {
  await p.page.evaluate(async (markup) => {
    const img = new Image()
    img.src = URL.createObjectURL(new Blob([markup], { type: 'image/svg+xml' }))
    await img.decode()
    const canvas = document.createElement('canvas')
    canvas.width = 640
    canvas.height = 480
    const ctx = canvas.getContext('2d')!
    const draw = () => {
      ctx.fillStyle = 'gray'
      ctx.fillRect(0, 0, 640, 480)
      ctx.fillStyle = 'white'
      ctx.fillRect(160, 80, 320, 320)
      ctx.drawImage(img, 160, 80, 320, 320)
    }
    draw()
    setInterval(draw, 50)
    const stream = canvas.captureStream(20)
    Object.assign(window, { testStream: stream })
    navigator.mediaDevices.getUserMedia = async () => stream
  }, svg)
}
// SVG des angezeigten Codes, eigenständig (Farbe und Größe kommen sonst aus dem CSS).
const shownCode = (p: Person) =>
  p.page.getByRole('img', { name: 'QR-Code der Sicherheitsnummer' }).evaluate((el) => {
    const copy = el.cloneNode(true) as SVGElement
    copy.setAttribute('width', '320')
    copy.setAttribute('height', '320')
    return new XMLSerializer().serializeToString(copy)
  })

test('QR-Prüfung: Scannen markiert als geprüft, ein fremder Code nicht', async ({ browser }) => {
  const admin = await ready(browser, ADMIN)
  const uwe = await ready(browser, UWE)
  await admin.page.getByText('Uwe Eins', { exact: true }).first().click()
  await uwe.page.getByText('E2E Admin', { exact: true }).first().click()
  const lock = admin.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ })
  await expect(lock).toHaveText('Nicht geprüft')
  await lock.click()
  await uwe.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ }).click()
  const code = await shownCode(uwe)

  // Ein anderer Code zählt nicht: hier der, den Uta in der Gruppe für Udo sieht.
  const uta = await ready(browser, UTA)
  await uta.page.getByText('E2EE Gruppe', { exact: true }).first().click()
  await uta.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ }).click()
  await uta.page.getByRole('dialog').getByRole('button', { name: /^Udo/ }).click()
  await pointCameraAt(admin, await shownCode(uta))
  await admin.page.getByRole('button', { name: 'Code scannen' }).click()
  await expect(admin.page.getByRole('alert')).toContainText('anderen Chat-Partner')
  await expect(admin.page.getByRole('dialog')).toContainText('Uwe Eins: Nicht geprüft')

  await pointCameraAt(admin, code)
  await admin.page.getByRole('button', { name: 'Code scannen' }).click()
  await expect(admin.page.getByRole('status').filter({ hasText: 'Die Codes stimmen überein' })).toBeVisible()
  // Die Kamera ist danach aus.
  expect(await admin.page.evaluate(() => (window as unknown as { testStream: MediaStream }).testStream.active)).toBe(false)
  await admin.page.getByRole('button', { name: 'Schließen' }).click()
  await expect(lock).toHaveText('Geprüft')
})

test('Schlüsselwechsel: bei geprüften Personen sperrt er das Senden bis zur Bestätigung', async ({ browser }) => {
  const admin = await ready(browser, ADMIN)
  const security = () => admin.page.getByRole('button', { name: /Sicherheitsnummern anzeigen/ }).click()
  await admin.page.getByText('Uwe Eins', { exact: true }).first().click()
  await security()
  await admin.page.getByRole('button', { name: 'Als geprüft markieren' }).click()
  await expect(admin.page.getByRole('button', { name: 'Prüfung aufheben' })).toBeVisible()
  await admin.page.getByRole('button', { name: 'Schließen' }).click()

  // Uwe hat Gerät und Code verloren und legt einen neuen Schlüssel an.
  const uwe = await device(browser, UWE)
  await uwe.page.goto('/chat')
  await uwe.page.getByRole('button', { name: 'Code eingeben' }).click()
  await uwe.page.getByRole('button', { name: 'Code verloren' }).click()
  await uwe.page.getByLabel('Ich habe den Code gespeichert.').check()
  await uwe.page.getByRole('button', { name: 'Schlüssel ersetzen' }).click()
  await expect(uwe.page.getByRole('dialog')).toHaveCount(0)

  const text = `Neuer-Schluessel-${randomUUID()}`
  await input(admin).fill(text)
  await input(admin).press('Enter')
  await expect(admin.page.getByText(/Neuer Schlüssel bei Uwe Eins/)).toBeVisible()
  await expect(input(admin)).toHaveValue(text)

  await security()
  await expect(admin.page.getByRole('alert')).toContainText('hat sich geändert')
  await admin.page.getByRole('button', { name: 'Als geprüft markieren' }).click()
  await admin.page.getByRole('button', { name: 'Schließen' }).click()
  await input(admin).press('Enter')
  await sees(admin, text)

  // Uwe liest Neues, der alte Verlauf bleibt verschlossen.
  await uwe.page.getByText('E2E Admin', { exact: true }).first().click()
  await sees(uwe, text)
  await expect(thread(uwe).getByText(/Auf diesem Gerät fehlt der Schlüssel/).first()).toBeVisible()
  await expect(thread(uwe).getByText(/^Geheim-/)).toHaveCount(0)
})
