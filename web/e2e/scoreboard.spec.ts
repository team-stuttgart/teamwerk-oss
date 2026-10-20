import { test, expect, type Browser, type Page } from '@playwright/test'
import { ADMIN, loginAsAdmin } from './fixtures'

// Trainingsspiel-Scoreboard (Change trainingsspiel-scoreboard): der Admin bedient die
// Tafel am Trainingsspiel von heute (Seed: Spiel 1), ein zweiter Nutzer aus dem Kader
// sieht jedes Tor ohne Neuladen. Das Verhalten hängt an SSE und echtem Layout, das
// jsdom nicht liefert.
const GAME = '/termine/spiel/1'
const READER = { email: 'user1@test.local', password: ADMIN.password }

async function loginAs(browser: Browser, who: { email: string; password: string }): Promise<Page> {
  const page = await (await browser.newContext()).newPage()
  await page.goto('/login')
  await page.locator('input[autocomplete="username"]').fill(who.email)
  await page.locator('input[autocomplete="current-password"]').fill(who.password)
  await page.getByRole('button', { name: 'Anmelden' }).click()
  await expect(page).toHaveURL(/\/$/, { timeout: 15000 })
  return page
}

const homeScore = async (page: Page) =>
  Number(await page.locator('[data-side="home"] [aria-label^="Stand"]').innerText())

test('Zeitnehmer erfasst ein Tor, die zweite Sitzung sieht es live', async ({ browser, page }) => {
  await loginAsAdmin(page)
  await page.goto(`${GAME}/tafel`)

  // Erster Lauf: Tafel einrichten (Vorlage „3 Drittel“ ist vorgewählt). Bei einem
  // Wiederholungsversuch steht sie schon.
  const setup = page.getByRole('button', { name: 'Abschnitte einstellen' })
  // isVisible wartet nicht: erst abwarten, ob die Einrichtung erscheint.
  const needsSetup = await setup.waitFor({ state: 'visible', timeout: 5000 }).then(() => true, () => false)
  if (needsSetup) {
    await setup.click()
    await page.getByRole('dialog').getByRole('button', { name: 'Speichern' }).click()
  }
  await expect(page.getByLabel('Spielzeit')).toBeVisible()
  const before = await homeScore(page)

  // Lesesicht in einer zweiten Sitzung: dieselbe Tafel ohne Tasten. Bewusst auf der
  // Vollbild-Seite statt in der App-Hülle: jede SSE-Verbindung belegt bei HTTP/1.1
  // (hier ohne nginx) eine der sechs Browser-Verbindungen, und die Hülle öffnet
  // schon mehrere — das nachladende GET bliebe sonst in der Warteschlange hängen.
  const reader = await loginAs(browser, READER)
  await reader.goto(`${GAME}/tafel`)
  await expect(reader.getByLabel('Spielzeit')).toBeVisible()
  await expect(reader.getByRole('button', { name: 'Tor', exact: true })).toHaveCount(0)
  const readerHome = reader.locator('[data-side="home"] [aria-label^="Stand"]')
  await expect(readerHome).toHaveText(String(before))
  // Der eigene SSE-Kanal der Seite baut sich erst nach dem Einhängen auf; ohne
  // Wartezeit fiele das Tor in diese Lücke zwischen erstem Laden und Verbindung.
  await reader.waitForTimeout(1500)

  // Tor für die Heimseite → die Lesesicht aktualisiert sich von selbst.
  await page.locator('[data-side="home"]').getByRole('button', { name: 'Tor', exact: true }).click()
  await expect(page.locator('[data-side="home"] [aria-label^="Stand"]')).toHaveText(String(before + 1))
  await expect(readerHome).toHaveText(String(before + 1), { timeout: 10000 })

  // 7m getroffen zählt als Tor, 7m nicht getroffen nicht.
  await page.locator('[data-side="home"]').getByRole('button', { name: '7m getroffen' }).click()
  await page.locator('[data-side="home"]').getByRole('button', { name: '7m nicht getroffen' }).click()
  await expect(readerHome).toHaveText(String(before + 2), { timeout: 10000 })

  // Termin-Seite des Trainingsspiels: Karte „Anzeigetafel“ statt Verbands-Hinweis,
  // ohne Bedienung für den Spieler.
  await reader.goto(GAME)
  await expect(reader.getByRole('heading', { name: 'Anzeigetafel' })).toBeVisible()
  await expect(reader.getByLabel('Spielstand')).toHaveText(new RegExp(`^${before + 2} :`))
  await expect(reader.getByRole('button', { name: /Tafel öffnen/ })).toHaveCount(0)
  await expect(reader.getByText(/noch kein Spielbericht/)).toHaveCount(0)
  await reader.context().close()
})
