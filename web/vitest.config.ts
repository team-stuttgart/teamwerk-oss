import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import { resolve } from 'path'

const ISOLIERT = [
  'src/components/__tests__/LinkifiedText.test.tsx',
  'src/contexts/__tests__/VaultContext.logout.test.tsx',
  'src/contexts/__tests__/VaultContext.test.tsx',
  'src/lib/bankCrypto.test.ts',
  'src/lib/chatE2ee/__tests__/crypto.test.ts',
  'src/lib/chatE2ee/__tests__/session.test.ts',
  'src/lib/crypto.test.ts',
  'src/lib/memberExport.test.ts',
  'src/lib/reload.test.ts',
  'src/pages/__tests__/DocumentFileLinkPage.test.tsx',
]

export default defineConfig({
  plugins: [react()],
  test: {
    // Vitest nur in src/ — die Playwright-E2E-Specs in e2e/ (import '@playwright/test')
    // dürfen NICHT vom Vitest-Runner gesammelt werden (sonst „Failed Suite" beim Laden).
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    globals: true,
    css: true,
    // Zwei Projekte: Der Großteil läuft in vmThreads (jsdom wird je Worker statt je Datei
    // aufgebaut, ~4× schneller als der Standard-Pool). Dateien, die echtes WebCrypto, echte
    // Realm-Identität (instanceof Uint8Array) oder globale Browser-Objekte brauchen, bleiben
    // im Standard-Pool: im VM-Kontext scheitern sie (gemessen: 21 Tests). Neue Datei mit
    // solchen Fehlern → hier eintragen.
    projects: [
      {
        extends: true,
        test: {
          name: 'vm',
          include: ['src/**/*.{test,spec}.{ts,tsx}'],
          exclude: ISOLIERT,
          pool: 'vmThreads',
        },
      },
      {
        extends: true,
        test: {
          name: 'isoliert',
          include: ISOLIERT,
        },
      },
    ],
    alias: {
      'virtual:pwa-register/react': resolve(__dirname, 'src/test/mocks/pwaRegister.ts'),
    },
  },
})
