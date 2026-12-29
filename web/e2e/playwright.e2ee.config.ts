import { defineConfig } from '@playwright/test'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import base from './playwright.config'

// Wie playwright.config.ts, aber mit eingeschalteter Chat-Verschlüsselung
// (CHAT_E2EE=on), eigener Datenbank, eigenem Bild-Ordner und eigenem Port.
const __dirname = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(__dirname, '..', '..')
const PORT = 18081
export const DB = path.join(ROOT, 'e2e.db-e2ee')
export const MEDIA = path.join(ROOT, 'e2e.db-e2ee-media')

export default defineConfig({
  ...base,
  testDir: './e2ee',
  testIgnore: [],
  timeout: 90_000,
  outputDir: path.join(__dirname, 'test-results', 'e2ee'),
  reporter: [['list']],
  use: { ...base.use, actionTimeout: 10_000, baseURL: `http://localhost:${PORT}` },
  webServer: {
    command:
      `rm -rf ${DB}* && go build -o ./bin/teamwerk-e2e ./cmd/teamwerk && ./bin/teamwerk-e2e e2e-seed --db=${DB} && ` +
      `DB_PATH=${DB} MEDIA_DIR=${MEDIA} PORT=${PORT} CHAT_E2EE=on LOG_FORMAT=text ` +
      'JWT_SECRET=e2e-test-secret-at-least-32-bytes-long MAILER_DISABLED=true AUTH_RATE_LIMIT_PER_MIN=0 ' +
      'VIDEO_STORAGE_DIR=./storage/videos ./bin/teamwerk-e2e',
    cwd: ROOT,
    url: `http://localhost:${PORT}/login`,
    reuseExistingServer: false,
    timeout: 120_000,
    stdout: 'pipe',
    stderr: 'pipe',
  },
})
