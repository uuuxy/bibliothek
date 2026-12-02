import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { snackbars } from './snackbars.svelte.js';
import { bestellStore } from './bestellStore.svelte.js';
import { warenkorb } from './warenkorb.svelte.js';

// Der Preisvorschlag kommt im Hintergrund, wenn jemand einen Titel in den Warenkorb legt. Bleibt er
// aus, tippt die Bibliothek den Preis selbst: Eine Fehlermeldung stünde neben einem Buch, das richtig
// im Korb liegt. Mit dem echten apiFetch, denn die Meldung entstünde dort.
describe('bestellStore: ein gescheiterter Preisvorschlag', () => {
	/** @type {ReturnType<typeof vi.fn>} */
	let netz;

	beforeEach(() => {
		vi.mocked(snackbars.addToast).mockReset();
		warenkorb.verwirf();
		bestellStore.preiseErfassen = true;
	});
	afterEach(() => vi.unstubAllGlobals());

	/**
	 * @param {() => Promise<Response>} antwort auf die Suche
	 * @returns {Promise<number>} der Preis im Warenkorb, wenn die Suche durch ist
	 */
	async function legeInDenKorb(antwort) {
		// Der Server: Er legt die Zeile ohne Preis an und nimmt den Vorschlag, solange keiner steht.
		/** @param {number} preis */
		const korb = (preis) =>
			json(200, [
				{
					id: 't1',
					titel: 'Atlas',
					menge: 1,
					preis,
					preis_vorschlag: preis,
					mittel: 'schultraeger'
				}
			]);
		netz = vi.fn((url, /** @type {RequestInit} */ optionen) => {
			const pfad = String(url);
			if (pfad.includes('/api/bestellungen/suche')) return antwort();
			if (pfad === '/api/warenkorb' && optionen?.method === 'POST') return korb(0);
			if (pfad === '/api/warenkorb/t1' && optionen?.method === 'PATCH')
				return korb(JSON.parse(String(optionen.body)).preis_vorschlag);
			return json(200, { csrf_token: 'x' });
		});
		vi.stubGlobal('fetch', netz);
		await bestellStore.addToCart({ id: 't1', titel: 'Atlas', autor: 'K', isbn: '978-1' });
		expect(netz.mock.calls.some(([url]) => String(url).includes('/api/bestellungen/suche'))).toBe(
			true
		);
		return bestellStore.cart[0].preis;
	}
	/** @param {number} status @param {unknown} rumpf */
	const json = async (status, rumpf) => new Response(JSON.stringify(rumpf), { status });
	/** @param {number} status @param {unknown} rumpf */
	const antwortMit = (status, rumpf) => () => json(status, rumpf);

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
