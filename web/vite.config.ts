import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { VitePWA } from 'vite-plugin-pwa'

// Dev-Server gegen ein anderes Backend (z. B. die lokale Prod-Kopie aus dem
// Ops-Repo): TEAMWERK_API = Backend-Adresse (Default :8080),
// TEAMWERK_UI_VARIANT = data-ui wie UI_VARIANT am Server, TEAMWERK_INSTANCE_ASSETS=1
// holt Logo, Icons und theme.css der Instanz vom Backend. Ohne Variablen
// verhält sich `pnpm dev` wie bisher.
const devApi = process.env.TEAMWERK_API || 'http://localhost:8080'
const devVariant = process.env.TEAMWERK_UI_VARIANT || ''
const devInstanceAssets = process.env.TEAMWERK_INSTANCE_ASSETS === '1'

const devInstance: Plugin = {
  name: 'teamwerk-dev-instance',
  apply: 'serve',
  transformIndexHtml(html) {
    if (devVariant) html = html.replace('<html', `<html data-ui="${devVariant}"`)
    if (devInstanceAssets) html = html.replace('</head>', '<link rel="stylesheet" href="/theme.css" />\n  </head>')
    return html
  },
}

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
    devInstance,
    VitePWA({
      strategies: 'injectManifest',
      srcDir: 'src',
      filename: 'sw.ts',
      registerType: 'autoUpdate',
      injectManifest: {
        // Keep index.html out of the precache — navigations are served via the
        // NetworkFirst 'app-shell' route in sw.ts so a deploy is picked up on
        // the next navigation instead of being pinned to the stale precache.
        globPatterns: ['**/*.{js,css,ico,png,svg,woff2}'],
        // Logo und Icons kann eine Instanz zur Laufzeit ersetzen
        // (INSTANCE_ASSETS_DIR); im Precache bliebe sonst der eingebaute Default.
        // sw.ts cacht sie stattdessen per StaleWhileRevalidate.
        globIgnores: [
          'logo.svg', 'icons/**',
          // Video-Player (hls.js) und PDF-Ansicht laden nur bei Bedarf, Barlow nur
          // in der Variante matchday: zusammen ~1 MB, das sonst jedes Gerät bei
          // jeder Hash-Änderung vorab lädt. Sie kommen aus dem HTTP-Cache
          // (/assets/ ist immutable).
          'assets/hls-*.js', 'assets/PdfRenderer-*.js', 'fonts/barlow-*',
        ],
      },
      manifest: {
        name: 'TeamWERK',
        short_name: 'TeamWERK',
        // Der Server ersetzt die Beschreibung durch den Vereinsnamen der Instanz.
        description: 'TeamWERK – Vereinsverwaltung',
        theme_color: '#000000',
        background_color: '#FFFFFF',
        display: 'standalone',
        start_url: '/',
        icons: [
          {
            src: '/icons/icon-192.png',
            sizes: '192x192',
            type: 'image/png',
            purpose: 'any',
          },
          {
            src: '/icons/icon-512.png',
            sizes: '512x512',
            type: 'image/png',
            purpose: 'any',
          },
          {
            // Eigenes maskable Icon mit weißem Grund und Logo innerhalb der
            // 80%-Safe-Zone — verhindert die Android-Beschneidung des Randes.
            src: '/icons/icon-maskable-512.png',
            sizes: '512x512',
            type: 'image/png',
            purpose: 'maskable',
          },
        ],
      },
    }),
  ],
  server: {
    proxy: {
      '/api': devApi,
      ...(devInstanceAssets ? { '/theme.css': devApi, '/logo.svg': devApi, '/icons': devApi } : {}),
    },
  },
  build: {
    outDir: '../cmd/teamwerk/web/dist',
    emptyOutDir: true,
  },
})
