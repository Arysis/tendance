import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { VitePWA } from 'vite-plugin-pwa'
import { couleurs, site } from './theme.js'

const cible = process.env.API_URL || 'http://localhost:8090'

export default defineConfig({
  plugins: [
    vue(),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['icon.svg', 'apple-touch-icon.png'],
      manifest: {
        id: '/',
        name: site.nom,
        short_name: site.nom,
        description: site.description,
        lang: 'fr',
        theme_color: couleurs.papier,
        background_color: couleurs.papier,
        display: 'standalone',
        start_url: '/',
        icons: [
          { src: 'icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: 'icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: 'icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
      workbox: {
        globPatterns: ['**/*.{js,css,html,svg,png,woff2}'],
        navigateFallbackDenylist: [/^\/(api|oauth)\//, /^\/(mcp|\.well-known|autoriser-claude)/],
        runtimeCaching: [
          {
            // Lecture : réseau d'abord, dernières données en cache hors ligne.
            urlPattern: ({ url, request }) =>
              request.method === 'GET' && /^\/api\/(me|portail|classement|sujets|pistes|posts)(\/|$)/.test(url.pathname),
            handler: 'NetworkFirst',
            options: { cacheName: 'api', networkTimeoutSeconds: 5 },
          },
        ],
      },
    }),
  ],
  server: { proxy: { '/api': cible, '/oauth': cible, '/mcp': cible } },
})
