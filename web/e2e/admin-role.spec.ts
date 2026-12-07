import { test, expect } from '@playwright/test'
import { loginAsStandard, takeAdminRole } from './fixtures'

// Change admin-rolle-auf-zeit: Anmeldung als Standard, Rolle mit Passwort
// annehmen, roter Balken, verlassen.
test('Admin-Rolle annehmen und verlassen', async ({ page }) => {
  await loginAsStandard(page)
  const bar = page.getByRole('status').filter({ hasText: 'Admin-Rolle aktiv bis' })
  await expect(bar).toHaveCount(0)

  // Falsches Passwort: Fehlermeldung, Rolle bleibt aus.
  await page.getByRole('button', { name: 'Admin-Rolle annehmen' }).click()
  const dialog = page.getByRole('dialog', { name: 'Admin-Rolle annehmen' })
  await dialog.getByLabel('Passwort').fill('falsch-falsch')
  await dialog.getByRole('button', { name: 'Admin-Rolle annehmen' }).click()
  await expect(dialog.getByRole('alert')).toContainText('Passwort falsch')
  await dialog.getByRole('button', { name: 'Abbrechen' }).click()
  await expect(bar).toHaveCount(0)

  await takeAdminRole(page)
  // Nach einem Neuladen gilt die Rolle weiter (Refresh übernimmt sie).
  await page.reload()
  await expect(bar).toBeVisible({ timeout: 15000 })

  await bar.getByRole('button', { name: 'Verlassen' }).click()
  await expect(bar).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Admin-Rolle annehmen' })).toBeVisible()
})
