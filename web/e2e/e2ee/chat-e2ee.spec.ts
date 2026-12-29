import { execFileSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { test, expect, type Browser, type Page } from '@playwright/test'

// Chat-Verschlüsselung (Signal-Protokoll) im echten Browser: je Kontext ein
// eigenes Gerät, echtes WebAssembly unter der echten CSP, echte IndexedDB und Web
// Locks. Geprüft wird neben der Anzeige auch der Server: kein Klartext in
// Datenbank und Bild-Ordner. Und: Niemand muss etwas einrichten oder bestätigen.
const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
const PASSWORD = 'E2ETestPassword!'
const ADMIN = 'e2e@test.local'
const UWE = 'user1@test.local'
const UTA = 'user2@test.local'
const UDO = 'user3@test.local'

interface Person {
  page: Page
  token: string
  id: number
}

// Anmelden ist alles: Danach öffnet die Person einfach den Chat.
async function device(browser: Browser, email: string): Promise<Person> {
  const ctx = await browser.newContext({ serviceWorkers: 'block', viewport: { width: 1280, height: 800 } })
  const page = await ctx.newPage()
  await page.goto('/login')
  await page.locator('input[autocomplete="username"]').fill(email)
  await page.locator('input[autocomplete="current-password"]').fill(PASSWORD)
  const login = page.waitForResponse((r) => r.url().endsWith('/api/auth/login'))
  const registered = page.waitForResponse((r) => r.url().endsWith('/api/chat/e2ee/devices') && r.status() === 201)
  await page.getByRole('button', { name: 'Anmelden' }).click()
  const token: string = (await (await login).json()).access_token
  await registered
  const { uid } = JSON.parse(Buffer.from(token.split('.')[1], 'base64url').toString())
  // Erst weiter, wenn die Seite ihr Token erneuert hat: sonst läuft der Test mit
  // derselben Sitzung dagegen an.
  const listed = page.waitForResponse((r) => r.url().endsWith('/api/chat/conversations') && r.ok())
  await page.goto('/chat')
  await listed
  return { page, token, id: Number(uid) }
}

async function call(p: Person, method: 'POST' | 'DELETE', url: string, data?: unknown) {
  const res = await p.page.request.fetch(`/api${url}`, { method, data, headers: { Authorization: `Bearer ${p.token}` } })
  expect(res.ok(), `${method} ${url}: ${res.status()}`).toBe(true)
  return res
}

async function adminRoleToken(p: Person): Promise<string> {
  const body = await (await call(p, 'POST', '/auth/admin-role', { password: PASSWORD })).json()
  return body.access_token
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
async function open(p: Person, chat: string) {
  await p.page.getByText(chat, { exact: true }).first().click()
  await expect(input(p)).toBeVisible()
}
const lock = (p: Person) => p.page.getByRole('button', { name: 'Ende-zu-Ende-verschlüsselt: Details' })
const close = (p: Person) => p.page.getByRole('button', { name: 'Schließen' }).first().click()

function serverFiles(): Buffer {
  const parts = ['e2e.db-e2ee', 'e2e.db-e2ee-wal'].map((f) => path.join(ROOT, f)).filter(existsSync).map((f) => readFileSync(f))
  return Buffer.concat(parts)
}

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
const TRANSFER_CODE = 'QR-Code zum Übertragen der Nachrichten'
// SVG des angezeigten Codes, eigenständig (Farbe und Größe kommen sonst aus dem CSS).
const shownCode = (p: Person, name = 'QR-Code der Sicherheitsnummer') =>
  p.page.getByRole('img', { name }).evaluate((el) => {
    const copy = el.cloneNode(true) as SVGElement
    copy.setAttribute('width', '320')
    copy.setAttribute('height', '320')
    return new XMLSerializer().serializeToString(copy)
  })

test.describe.configure({ mode: 'serial' })

test('Einzelchat: anmelden, schreiben, fertig; der Server liest nicht mit', async ({ browser }) => {
  const uwe = await device(browser, UWE)
  const admin = await device(browser, ADMIN)
  admin.token = await adminRoleToken(admin)
  await call(admin, 'POST', '/chat/conversations', { type: 'direct', userId: uwe.id })
  await admin.page.goto(`/chat?openUser=${uwe.id}`)
  await expect(input(admin)).toBeVisible()

  const hello = `Geheim-${randomUUID()}`
  await send(admin, hello)
  await uwe.page.goto('/chat')
  await open(uwe, 'E2E Admin')
  await sees(uwe, hello)
  // Keine Aufforderung, kein Dialog, kein „nicht geprüft".
  for (const p of [uwe, admin]) {
    await expect(p.page.getByRole('dialog')).toHaveCount(0)
    await expect(p.page.getByText(/geprüft|einrichten|Wiederherstellungscode|Neu dabei|neues Gerät/i)).toHaveCount(0)
  }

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

  // Der Verlauf liegt auf dem Gerät und übersteht das Neuladen.
  await uwe.page.reload()
  await open(uwe, 'E2E Admin')
  await sees(uwe, hello)
  await expect(img).toHaveCount(1)

  // Suche auf dem Gerät.
  await admin.page.getByRole('button', { name: 'Nachrichten durchsuchen' }).click()
  await admin.page.getByRole('textbox', { name: 'Suchbegriff' }).fill(hello.slice(0, 16))
  await expect(admin.page.getByRole('dialog').getByText(hello.slice(0, 16))).toBeVisible()

  // Gruppe mit altem Klartextverlauf: er bleibt lesbar, die Grenze ist sichtbar.
  await admin.page.goto('/chat')
  await open(admin, 'E2E Chat')
  await sees(admin, 'E2E Nachricht 1')
  await expect(thread(admin).getByText('Ab hier verschlüsselt')).toHaveCount(0)
  const mixed = `Gruppe-neu-${randomUUID()}`
  await send(admin, mixed)
  await expect(thread(admin).getByText('Ab hier verschlüsselt')).toHaveCount(1)

  const raw = serverFiles()
  // Gegenprobe: der alte Klartextverlauf wird in denselben Dateien gefunden.
  expect(raw.includes('E2E Nachricht 1')).toBe(true)
  for (const secret of [hello, answer, edited, mixed, 'Bild dazu']) {
    expect(raw.includes(secret), `Klartext in der Datenbank: ${secret}`).toBe(false)
  }
  const files = readdirSync(path.join(ROOT, 'e2e.db-e2ee-media')).filter((f) => f.endsWith('.enc'))
  expect(files).toHaveLength(1)
  expect(readFileSync(path.join(ROOT, 'e2e.db-e2ee-media', files[0])).subarray(0, 4).toString()).toBe('TWE1')
})

test('Zwei Tabs desselben Geräts schreiben gleichzeitig', async ({ browser }) => {
  const admin = await device(browser, ADMIN)
  await open(admin, 'Uwe Eins')
  const second: Person = { ...admin, page: await admin.page.context().newPage() }
  await second.page.goto('/chat')
  await open(second, 'Uwe Eins')
  const texts = Array.from({ length: 6 }, (_, i) => `Tab-${i}-${randomUUID()}`)
  for (let i = 0; i < 6; i += 2) {
    await Promise.all([send(admin, texts[i]), send(second, texts[i + 1])])
  }
  const uwe = await device(browser, UWE)
  await open(uwe, 'E2E Admin')
  for (const t of texts) {
    await sees(admin, t)
    await sees(second, t)
  }
  // Beide Tabs sind ein einziges Gerät.
  const last = `Danach-${randomUUID()}`
  await send(second, last)
  await sees(uwe, last)
  await sees(admin, last)
})

test('Gruppenchat: Nachzügler, Austritt und Beitritt', async ({ browser }) => {
  const admin = await device(browser, ADMIN)
  const uwe = await device(browser, UWE)
  admin.token = await adminRoleToken(admin)
  const users = await (await admin.page.request.get('/api/chat/users', { headers: { Authorization: `Bearer ${admin.token}` } })).json()
  const idOf = (name: string): number => users.find((u: { name: string }) => u.name.startsWith(name)).id
  // Uta und Udo haben die App noch nie geöffnet.
  const res = await call(admin, 'POST', '/chat/conversations', { type: 'group', name: 'E2EE Gruppe', memberIds: [uwe.id, idOf('Uta')] })
  const conv = (await res.json()).id as number
  for (const p of [admin, uwe]) {
    await p.page.goto('/chat')
    await open(p, 'E2EE Gruppe')
  }
  const first = `Gruppe-eins-${randomUUID()}`
  await send(admin, first)
  await sees(uwe, first)

  // Uta öffnet die App erst jetzt und bekommt die Nachricht nachgereicht.
  const uta = await device(browser, UTA)
  await open(uta, 'E2EE Gruppe')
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

  // Uwe wird entfernt und bekommt keinen Umschlag mehr.
  await call(admin, 'DELETE', `/chat/conversations/${conv}/members/${uwe.id}`)
  const afterLeave = `Ohne-Uwe-${randomUUID()}`
  await send(admin, afterLeave)
  await sees(uta, afterLeave)
  await expect(uwe.page.getByText(afterLeave)).toHaveCount(0)

  // Udo kommt neu dazu und sieht nur, was danach geschrieben wird.
  await call(admin, 'POST', `/chat/conversations/${conv}/members`, { userId: idOf('Udo') })
  const udo = await device(browser, UDO)
  await open(udo, 'E2EE Gruppe')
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

test('Neues Gerät: sofort nutzbar, Verlauf per QR-Code, fremdes Gerät abmelden', async ({ browser }) => {
  const alt = await device(browser, UTA)
  const admin = await device(browser, ADMIN)
  await open(admin, 'E2EE Gruppe')
  const before = `Vorher-${randomUUID()}`
  await send(admin, before)
  await open(alt, 'E2EE Gruppe')
  await sees(alt, before)

  const neu = await device(browser, UTA)
  await open(neu, 'E2EE Gruppe')
  // Ein einziger Hinweis statt lauter unlesbarer Nachrichten.
  await expect(thread(neu).getByText(/Frühere Nachrichten sind auf deinen bisherigen Geräten/)).toHaveCount(1)
  const now = `Ab-jetzt-${randomUUID()}`
  await send(admin, now)
  await sees(neu, now)

  // Das bisherige Gerät fragt nach; ein Tipp genügt.
  await expect(alt.page.getByText(/Neues Gerät in deinem Konto: .*Warst du das\?/)).toBeVisible()
  await alt.page.getByRole('button', { name: 'Ja, das war ich' }).click()
  await expect(alt.page.getByText(/Neues Gerät in deinem Konto/)).toHaveCount(0)

  // Übertragen: das bisherige zeigt den Code, das neue scannt ihn.
  await lock(alt).click()
  await alt.page.getByRole('dialog').getByRole('button', { name: 'Nachrichten übertragen' }).click()
  const code = await shownCode(alt, TRANSFER_CODE)
  await neu.page.getByRole('button', { name: 'Nachrichten übertragen' }).click()
  await pointCameraAt(neu, code)
  await neu.page.getByRole('button', { name: 'Code scannen' }).click()
  await expect(neu.page.getByRole('status')).toContainText(/Fertig\. \d+ Nachricht/)
  await expect(alt.page.getByRole('status')).toContainText('Fertig')
  await close(neu)
  await close(alt)
  await sees(neu, before)
  expect(serverFiles().includes(before)).toBe(false)

  // Ein drittes Gerät war nicht Uta: abmelden sperrt es aus und löscht dort alles.
  const fremd = await device(browser, UTA)
  await open(fremd, 'E2EE Gruppe')
  await alt.page.getByRole('button', { name: 'Nein, abmelden' }).click()
  await expect(alt.page.getByText(/Ändere jetzt dein Passwort/)).toBeVisible()
  await expect(fremd.page.getByText('Dieses Gerät ist für verschlüsselte Chats abgemeldet.')).toBeVisible()
  await input(fremd).fill('darf nicht raus')
  await input(fremd).press('Enter')
  await expect(input(fremd)).toHaveValue('darf nicht raus')
  const later = `Nach-Abmeldung-${randomUUID()}`
  await send(admin, later)
  await sees(neu, later)
  await expect(fremd.page.getByText(later)).toHaveCount(0)
})

test('Meldung: nur die zuständige Person liest sie, mit Echtheitsnachweis', async ({ browser }) => {
  // Udo wird Vorstand und damit für Kinderschutz zuständig (Seed-Rechte).
  execFileSync('sqlite3', [
    path.join(ROOT, 'e2e.db-e2ee'),
    `INSERT INTO members (first_name, last_name, user_id, join_date) SELECT 'Udo', 'Drei', id, '2020-01-01' FROM users WHERE email='${UDO}';
     INSERT INTO member_club_functions (member_id, function) SELECT m.id, 'vorstand' FROM members m JOIN users u ON u.id = m.user_id WHERE u.email='${UDO}';`,
  ])
  const admin = await device(browser, ADMIN)
  const uta = await device(browser, UTA)
  const udo = await device(browser, UDO)
  for (const p of [admin, uta]) await open(p, 'E2EE Gruppe')
  const bad = `Gemeldet-${randomUUID()}`
  await send(admin, bad)
  await thread(uta).getByText(bad).click({ button: 'right' })
  await uta.page.getByRole('button', { name: 'Melden', exact: true }).click()
  const dialog = uta.page.getByRole('dialog', { name: 'Nachricht melden' })
  await dialog.getByLabel(/Was ist passiert/).fill('Hinweis-geheim')
  await dialog.getByRole('button', { name: 'Melden' }).click()
  await expect(uta.page.getByText('Meldung gesendet')).toBeVisible()

  await udo.page.goto('/kinderschutz')
  await expect(udo.page.getByText('Hinweis-geheim')).toBeVisible()
  await expect(udo.page.locator('.bg-brand-danger-light').filter({ hasText: bad })).toContainText('Echtheit geprüft')
  expect(serverFiles().includes('Hinweis-geheim')).toBe(false)
  await udo.page.getByRole('button', { name: 'Abschließen' }).click()
  await expect(udo.page.getByText(/abgeschlossen/)).toBeVisible()
})

test('Freiwillige Prüfung: Scannen markiert als geprüft, ein fremder Code nicht', async ({ browser }) => {
  const admin = await device(browser, ADMIN)
  const uwe = await device(browser, UWE)
  const uta = await device(browser, UTA)
  await open(admin, 'Uwe Eins')
  await open(uwe, 'E2E Admin')
  await open(uta, 'E2EE Gruppe')
  for (const p of [admin, uwe, uta]) {
    await lock(p).click()
    await p.page.getByRole('button', { name: 'Person prüfen (optional)' }).click()
  }
  const digits = (p: Person, other: Person) => p.page.getByTestId(`safety-${other.id}`).innerText()
  expect(await digits(admin, uwe)).toBe(await digits(uwe, admin))

  await uta.page.getByRole('dialog').getByRole('button', { name: /^Udo/ }).click()
  await pointCameraAt(admin, await shownCode(uta))
  await admin.page.getByRole('button', { name: 'Code scannen' }).click()
  await expect(admin.page.getByRole('alert')).toContainText('anderen Chat-Partner')

  await pointCameraAt(admin, await shownCode(uwe))
  await admin.page.getByRole('button', { name: 'Code scannen' }).click()
  await expect(admin.page.getByRole('status').filter({ hasText: 'Die Codes stimmen überein' })).toBeVisible()
  // Die Kamera ist danach aus.
  expect(await admin.page.evaluate(() => (window as unknown as { testStream: MediaStream }).testStream.active)).toBe(false)
  await close(admin)

  // Ein neues Gerät hält nichts auf: ein leiser Hinweis, die Nachricht geht raus.
  const uwe2 = await device(browser, UWE)
  await open(uwe2, 'E2E Admin')
  const text = `Neues-Handy-${randomUUID()}`
  await send(admin, text)
  await sees(uwe2, text)
  await expect(admin.page.getByText(/Uwe Eins nutzt ein neues Gerät/)).toBeVisible()
})
