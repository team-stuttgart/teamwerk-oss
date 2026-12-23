import { test, expect } from './fixtures'
import { loginAsAdmin } from './fixtures'

// „Neues Gespräch" mit sehr vielen Empfängern: die Kontakt-Chips wuchsen
// ungebremst und schoben „Gespräch starten" aus dem sichtbaren Bereich, das
// Absenden war dann unmöglich. Jetzt ist das Chip-Feld in der Höhe gedeckelt und
// scrollt, der Dialog selbst ist auf die Viewport-Höhe begrenzt.
// Genuin E2E (docs/agent/07-testing.md): Höhe, Overflow und Viewport sieht jsdom
// nicht.
//
// Der Seed hat nur vier Nutzer; die große Gruppe kommt deshalb gemockt aus
// /api/chat/team-groups und dem zugehörigen Mitglieder-Endpunkt (Pseudonyme).
const MANY = 80
const members = Array.from({ length: MANY }, (_, i) => ({
  id: 10_000 + i,
  name: `Max Mustermann ${String(i + 1).padStart(2, '0')}`,
}))

for (const vp of [
  { name: 'Mobil', width: 375, height: 667 },
  { name: 'Desktop', width: 1280, height: 720 },
]) {
  test(`Neues Gespräch: ${MANY} Empfänger, Senden bleibt erreichbar (${vp.name})`, async ({ page }) => {
    await page.route('**/api/chat/team-groups', (route) =>
      route.fulfill({
        json: [{ groupType: 'team', teamId: 9001, displayShort: 'E2E', kind: 'eltern', count: MANY }],
      }),
    )
    await page.route('**/api/chat/team-groups/9001/eltern/members', (route) =>
      route.fulfill({ json: members }),
    )

    // Anmelden im Desktop-Format: das Fixture nimmt die Admin-Rolle über die
    // Seitenleiste an, die auf Mobil hinter dem Hamburger liegt.
    await loginAsAdmin(page)
    await page.setViewportSize({ width: vp.width, height: vp.height })
    await page.goto('/chat')
    await page.getByRole('button', { name: 'Neues Gespräch' }).click()
    await page.getByRole('button', { name: 'Gruppe', exact: true }).click()
    await page.getByPlaceholder('Gruppenname').fill('E2E Große Gruppe')
    await page.getByRole('button', { name: /Eltern E2E/ }).click()

    const chips = page.getByTestId('selected-contacts')
    await expect(chips.getByRole('listitem')).toHaveCount(MANY)

    // Chip-Feld ist gedeckelt und scrollt selbst.
    const { scrollHeight, clientHeight } = await chips.evaluate((el) => ({
      scrollHeight: el.scrollHeight,
      clientHeight: el.clientHeight,
    }))
    expect(clientHeight).toBeLessThanOrEqual(96)
    expect(scrollHeight).toBeGreaterThan(clientHeight)

    // Der Absende-Button liegt vollständig im Viewport und ist bedienbar.
    const submit = page.getByRole('button', { name: 'Gespräch starten' })
    await expect(submit).toBeInViewport({ ratio: 1 })
    await expect(submit).toBeEnabled()
  })
}
