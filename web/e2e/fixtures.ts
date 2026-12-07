import { test, expect, type Page } from '@playwright/test'

export const ADMIN = { email: 'e2e@test.local', password: 'E2ETestPassword!' }

// loginAsStandard meldet das Admin-Konto an, ohne die Admin-Rolle anzunehmen
// (Change admin-rolle-auf-zeit: jede Anmeldung beginnt als Standard-Nutzer).
export async function loginAsStandard(page: Page) {
  await page.goto('/login')
  await page.locator('input[autocomplete="username"]').fill(ADMIN.email)
  await page.locator('input[autocomplete="current-password"]').fill(ADMIN.password)
  await page.getByRole('button', { name: 'Anmelden' }).click()
  // Nach erfolgreichem Login navigiert LoginPage auf "/" (Dashboard). Großzügiger
  // Timeout: der erste Login nach Server-Start ist durch bcrypt + JWT-Aufwärmen
  // spürbar langsamer (sonst gelegentlich flaky beim Cold-Start).
  await expect(page).toHaveURL(/\/$/, { timeout: 15000 })
}

// takeAdminRole nimmt die Admin-Rolle über den Kontoblock der Seitenleiste an.
export async function takeAdminRole(page: Page) {
  await page.getByRole('button', { name: 'Admin-Rolle annehmen' }).click()
  const dialog = page.getByRole('dialog', { name: 'Admin-Rolle annehmen' })
  await dialog.getByLabel('Passwort').fill(ADMIN.password)
  await dialog.getByRole('button', { name: 'Admin-Rolle annehmen' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Admin-Rolle aktiv bis' })).toBeVisible()
}

// loginAsAdmin meldet an und nimmt die Admin-Rolle an: Specs, die Admin-Rechte
// brauchen, starten damit wie vor admin-rolle-auf-zeit.
export async function loginAsAdmin(page: Page) {
  await loginAsStandard(page)
  await takeAdminRole(page)
}

export { test, expect }
