import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

const { gerufen } = vi.hoisted(() => ({ gerufen: /** @type {string[]} */ ([]) }));

// Beide Türen, durch die der Bildschirm lädt: die Bücher über apiFetch, Lieferanten und
// Preis-Schalter über apiGet.
vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async (/** @type {string} */ url) => {
		gerufen.push(url);
		return {
			ok: true,
			// Die Statistik wie in Statistik.test.js: ohne Ausleihen und ohne Ladenhüter.
			json: async () => {
				if (url.startsWith('/api/dashboard/summary'))
					return { total_overdue: 0, overdue_buckets: [] };
				if (url.startsWith('/api/statistiken')) {
					return {
						popular_titles: [],
						shelf_warmers: [],
						monats_trend: [],
						loss_stats: { gesamt_bestand: 0, verlorene_exemplare: 0, verlust_quote: 0 },
						nicht_gelesen: []
					};
				}
				if (url === '/api/bestand/schulbuecher') {
					return {
						anzahl_titel: 0,
						faecher: [],
						aussonderungen: { titel: 'Aussonderungen', exemplare: 0, zeilen: [] }
					};
				}
				return { von: '2026-03-16', bis: '2026-09-15', abschnitte: [], gesamt: 0 };
			}
		};
	}),
	apiGet: vi.fn(async (/** @type {string} */ url) => {
		gerufen.push(url);
		return url.startsWith('/api/lieferanten') ? [] : { preise_erfassen: true };
	})
}));

import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { appState, beginneBerichteVorn } from '../../../inventur/lib/store.svelte.js';
import Berichte from './Berichte.svelte';

/** @param {string[]} permissions */
const meldeAn = (permissions) => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
};
const reiter = () => screen.getAllByRole('tab').map((r) => r.textContent?.trim());
const gewaehlt = () =>
	screen
		.getAllByRole('tab')
		.filter((r) => r.getAttribute('aria-selected') === 'true')
		.map((r) => r.textContent?.trim());
/** @param {string} name */
const waehle = (name) => fireEvent.click(screen.getByRole('tab', { name }));
const druckAdresse = () => screen.getByRole('link', { name: /Ausdrucken/ }).getAttribute('href');

describe('Berichte', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		gerufen.length = 0;
		beginneBerichteVorn();
		meldeAn(['view_stock_books', 'view_orders']);
	});
	afterEach(() => {
		beginneBerichteVorn();
		authStore.currentUser = vorher;
	});

	// Die Nummern gelöschter Exemplare führen in die System-Logs. Berichte gibt weiter, ob das Konto
	// sie öffnen darf; ohne das Recht nennt der Satz es.
	it.each([
		[['view_stock_books', 'audit_logs'], false],
		[['view_stock_books'], true]
	])(
		'mit %j nennt der Satz zu gelöschten Exemplaren das Recht: %s',
		async (permissions, nenntRecht) => {
			meldeAn(permissions);
			const sonst = vi.mocked(apiFetch).getMockImplementation();
			vi.mocked(apiFetch).mockImplementation(
				async () =>
					/** @type {any} */ ({
						ok: true,
						json: async () => ({
							von: '2026-03-16',
							bis: '2026-09-15',
							abschnitte: [],
							gesamt: 0,
							aus_katalog_geloescht: 1
						})
					})
			);
			try {
				render(Berichte);
				const satz =
					(await screen.findByText(/in den System-Logs nachschlagbar/)).textContent ?? '';
				expect(satz.includes('braucht das Recht „System-Logs einsehen“')).toBe(nenntRecht);
			} finally {
				vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (sonst));
			}
		}
	);

	it('trägt vier Reiter und beginnt mit dem Zugangsbuch', async () => {
		render(Berichte);
		expect(screen.getByRole('tablist', { name: 'Berichte' })).toBeTruthy();
		expect(reiter()).toEqual([
			'Zugangsbuch',
			'Abgangsbuch',
			'Schulbuch-Bestand',
			'Bestellberichte'
		]);
		expect(gewaehlt()).toEqual(['Zugangsbuch']);
		await waitFor(() => expect(gerufen).toContain('/api/bestand/zugangsbuch'));
		expect(druckAdresse()).toMatch(/^\/api\/bestand\/zugangsbuch\/pdf/);
	});

	it('zeigt je Reiter das Blatt, das er nennt', async () => {
		render(Berichte);
		await waehle('Abgangsbuch');
		expect(gewaehlt()).toEqual(['Abgangsbuch']);
		await waitFor(() => expect(gerufen).toContain('/api/bestand/abgangsbuch'));
		expect(druckAdresse()).toMatch(/^\/api\/bestand\/abgangsbuch\/pdf/);
		expect(screen.queryByText('Bestellbericht erstellen')).toBeNull();

		await waehle('Schulbuch-Bestand');
		expect(gewaehlt()).toEqual(['Schulbuch-Bestand']);
		await waitFor(() => expect(gerufen).toContain('/api/bestand/schulbuecher'));
		expect(druckAdresse()).toBe('/api/bestand/schulbuecher/pdf');

		await waehle('Bestellberichte');
		expect(gewaehlt()).toEqual(['Bestellberichte']);
		expect(screen.getByText('Bestellbericht erstellen')).toBeTruthy();
		expect(screen.queryByRole('link', { name: /Ausdrucken/ })).toBeNull();
	});

	// Der Server gibt die Bestellberichte nur mit view_orders her, die Bücher nur mit view_stock_books; ein
	// Reiter ohne sein Recht erntete 403 (frontend/e2e/rundgang-rechte.spec.js).
	it('ohne view_orders stehen nur die drei Nachweise da, wie beim Helfer ab Werk', () => {
		meldeAn(['view_stock_books']);
		render(Berichte);
		expect(reiter()).toEqual(['Zugangsbuch', 'Abgangsbuch', 'Schulbuch-Bestand']);
	});

	// Die Statistiken hängen an view_stats wie ihre Route (GET /api/statistiken); der Helfer hat das
	// Recht ab Werk nicht.
	it('trägt mit view_stats die Statistiken als letzten Reiter', async () => {
		meldeAn(['view_stock_books', 'view_orders', 'view_stats']);
		render(Berichte);
		expect(reiter()).toEqual([
			'Zugangsbuch',
			'Abgangsbuch',
			'Schulbuch-Bestand',
			'Bestellberichte',
			'Statistiken'
		]);
		await waehle('Statistiken');
		expect(gewaehlt()).toEqual(['Statistiken']);
		await waitFor(() =>
			expect(gerufen.some((url) => url.startsWith('/api/statistiken'))).toBe(true)
		);
		expect(screen.getByRole('group', { name: 'Bestand filtern' })).toBeTruthy();
		expect(screen.queryByRole('link', { name: /Ausdrucken/ })).toBeNull();
	});

	it('ohne view_stock_books stehen nur die Bestellberichte da, und kein Buch lädt', async () => {
		meldeAn(['view_books', 'view_orders']);
		const lade = vi.spyOn(bestellStore, 'loadSuppliers').mockResolvedValue(true);
		render(Berichte);
		expect(reiter()).toEqual(['Bestellberichte']);
		expect(gewaehlt()).toEqual(['Bestellberichte']);
		await waitFor(() => expect(lade).toHaveBeenCalled());
		expect(gerufen.filter((url) => url.startsWith('/api/bestand/'))).toEqual([]);
		lade.mockRestore();
	});

	// Ein alter Link und der Weg zurück aus der Buchakte setzen den Reiter, bevor die Seite steht.
	it('öffnet auf dem gemerkten Reiter; vorn beginnt, wer die Seite verlassen hat', async () => {
		appState.berichteReiter = 'bestellberichte';
		const { unmount } = render(Berichte);
		expect(gewaehlt()).toEqual(['Bestellberichte']);
		// Das Zugangsbuch lädt davor nicht: Es kann Zehntausende Zeilen lang sein.
		expect(gerufen.filter((url) => url.startsWith('/api/bestand/'))).toEqual([]);
		unmount();

		beginneBerichteVorn();
		render(Berichte);
		expect(gewaehlt()).toEqual(['Zugangsbuch']);
	});

	// Die Zurück-Taste des Browsers führt auf die alte Adresse, während die Seite offen ist.
	it('wechselt auf einen Reiter, den bei offener Seite ein alter Link nennt', async () => {
		render(Berichte);
		expect(gewaehlt()).toEqual(['Zugangsbuch']);
		appState.berichteReiter = 'bestellberichte';
		await waitFor(() => expect(gewaehlt()).toEqual(['Bestellberichte']));
	});

	// Ein alter Link auf die Bestellberichte, aber ohne ihr Recht: Es öffnet, was da ist.
	it('ein gemerkter Reiter ohne sein Recht öffnet den ersten erlaubten', () => {
		meldeAn(['view_stock_books']);
		appState.berichteReiter = 'bestellberichte';
		render(Berichte);
		expect(gewaehlt()).toEqual(['Zugangsbuch']);
	});
});
