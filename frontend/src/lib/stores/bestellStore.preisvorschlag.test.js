import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { snackbars } from './snackbars.svelte.js';
import { bestellStore } from './bestellStore.svelte.js';

// Der Preisvorschlag kommt im Hintergrund, wenn jemand einen Titel in den Warenkorb legt. Bleibt er
// aus, tippt die Bibliothek den Preis selbst: Eine Fehlermeldung stünde neben einem Buch, das richtig
// im Korb liegt. Mit dem echten apiFetch, denn die Meldung entstünde dort.
describe('bestellStore: ein gescheiterter Preisvorschlag', () => {
	/** @type {ReturnType<typeof vi.fn>} */
	let netz;

	beforeEach(() => {
		vi.mocked(snackbars.addToast).mockReset();
		bestellStore.cart = [];
		bestellStore.preiseErfassen = true;
	});
	afterEach(() => vi.unstubAllGlobals());

	/**
	 * @param {() => Promise<Response>} antwort auf die Suche
	 * @returns {Promise<number>} der Preis im Warenkorb, wenn die Suche durch ist
	 */
	async function legeInDenKorb(antwort) {
		netz = vi.fn((url) =>
			String(url).includes('/api/bestellungen/suche')
				? antwort()
				: Promise.resolve(new Response(JSON.stringify({ csrf_token: 'x' })))
		);
		vi.stubGlobal('fetch', netz);
		bestellStore.addToCart({ id: 't1', titel: 'Atlas', autor: 'K', isbn: '978-1' });
		await vi.waitFor(() =>
			expect(netz.mock.calls.some(([url]) => String(url).includes('/api/bestellungen/suche'))).toBe(
				true
			)
		);
		await new Promise((fertig) => setTimeout(fertig, 20));
		return bestellStore.cart[0].preis;
	}
	/** @param {number} status @param {unknown} rumpf */
	const antwortMit = (status, rumpf) => async () => new Response(JSON.stringify(rumpf), { status });

	it.each([
		['Serverfehler', antwortMit(500, { error: 'DNB nicht erreichbar' })],
		['zu viele Anfragen', antwortMit(429, { error: 'Zu viele Anfragen' })],
		['kein Netz', () => Promise.reject(new TypeError('Failed to fetch'))]
	])('meldet nichts: %s', async (_, antwort) => {
		expect(await legeInDenKorb(antwort)).toBe(0);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('trägt den Preis ein, wenn er kommt', async () => {
		expect(await legeInDenKorb(antwortMit(200, [{ preis_vorschlag: 19.9 }]))).toBe(19.9);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});
});
