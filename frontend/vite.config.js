import { defineConfig } from 'vite';
import { configDefaults } from 'vitest/config';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { VitePWA } from 'vite-plugin-pwa';
import path from 'node:path';

// Wohin der Entwicklungs-Server durchreicht.
//
// Vorgabe ist der lokale Stack auf 8084 (docker-compose.local.yml), nicht 8083, der Port
// des Stacks auf dem Server (docker-compose.yml): Mit dem falschen Port liefen auf
// http://localhost:5173 alle API-Aufrufe ins Leere, ohne Meldung, die auf den Port zeigt.
// Wer sein Backend woanders hat, überschreibt:
//   VITE_API_TARGET=http://127.0.0.1:8081 npm run dev
const apiZiel = process.env.VITE_API_TARGET || 'http://127.0.0.1:8084';
const durchreichen = { target: apiZiel, changeOrigin: true, secure: false };

// https://vite.dev/config/
export default defineConfig({
	plugins: [
		svelte(),
		tailwindcss(),
		VitePWA({
			registerType: 'autoUpdate',
			injectRegister: 'auto',
			workbox: {
				// Mit den Schriften: Die Icons sind eine Schrift (ui/Icon). Fällt das Programm hinter
				// dem Proxy aus, stünden ohne sie die Namen der Icons in den Knöpfen.
				globPatterns: ['**/*.{js,css,html,ico,png,svg,woff2}'],
				// Jede Navigation geht zuerst zum Server: Ein Fenster, das nach einem Update öffnet,
				// startet gleich mit der neuen Fassung. Die App-Shell aus dem Vorrat kommt nur, wenn
				// der Server nicht antwortet (kein Netz, 5xx vom Proxy, nach 3 s nichts); dann startet
				// die Theke ohne ihn. Aus dem Vorrat geliefert, würden Updates erst erkannt, „until the
				// updated service worker takes control" (Workbox, Handling service worker updates).
				// directoryIndex: null, sonst beantwortet der Vorrat „/" selbst mit index.html.
				directoryIndex: null,
				navigateFallback: null,
				runtimeCaching: [
					{
						// Nur Pfade, die die App meinen. Ein Klick auf „PDF herunterladen" ist eine
						// Navigation (target="_blank"); bekäme sie die App-Shell, landete der Benutzer
						// in der Ausleihe statt beim Bericht.
						urlPattern: ({ request, url }) =>
							request.mode === 'navigate' &&
							!/^\/(api|uploads)\/|^\/(events|health)$/.test(url.pathname),
						handler: 'NetworkOnly',
						options: {
							precacheFallback: { fallbackURL: 'index.html' },
							plugins: [
								{
									requestWillFetch: async ({ request }) =>
										new Request(request, { signal: AbortSignal.timeout(3000) }),
									// Erst die ganze Seite gilt: Bräche die Frist mitten im Lesen ab, bekäme
									// der Browser eine halbe Seite statt der aus dem Vorrat.
									fetchDidSucceed: async ({ response }) => {
										if (response.status >= 500) throw new Error(`HTTP ${response.status}`);
										if (response.status !== 200 || response.type !== 'basic') return response;
										const { status, statusText, headers } = response;
										return new Response(await response.blob(), { status, statusText, headers });
									}
								}
							]
						}
					}
				]
			},
			// Der Name wie Fenstertitel und Seitenleiste; die Farben sind die Rolle surface aus
			// styles/rollen.css, der Grund der Seite und der Seitenleiste, damit Titelleiste und
			// Startbild des installierten Fensters zur Anwendung passen.
			manifest: {
				name: 'Bibliosys',
				short_name: 'Bibliosys',
				description: 'Verwaltungssystem für die Schulbibliothek',
				theme_color: '#faf9fd',
				background_color: '#faf9fd',
				start_url: '/',
				display: 'standalone',
				icons: [
					{
						src: 'favicon.svg',
						sizes: 'any',
						type: 'image/svg+xml',
						purpose: 'any maskable'
					}
				]
			}
		})
	],
	build: {
		// Schriften immer als eigene Datei: Vite bettet Dateien unter 4 KB als data:-Adresse ins
		// CSS ein, und die CSP lädt keine Schrift aus data: (font-src 'self',
		// internal/middleware/sicherheitskopfzeilen.go). Die kleinen Zeichenbereiche von Roboto
		// blieben sonst gesperrt, und die Konsole meldete jeden als Verstoß.
		assetsInlineLimit: (datei) => (/\.woff2?$/.test(datei) ? false : undefined)
	},
	test: {
		// Playwright-Specs (e2e/) laufen über `npm run test:e2e`, nicht über Vitest
		exclude: [...configDefaults.exclude, 'e2e/**']
	},
	resolve: {
		alias: {
			$lib: path.resolve('src/inventur/lib')
		}
	},
	server: {
		proxy: {
			'/login': durchreichen,
			'/api': durchreichen,
			'/uploads': durchreichen,
			'/events': { ...durchreichen, ws: true }
		}
	}
});
