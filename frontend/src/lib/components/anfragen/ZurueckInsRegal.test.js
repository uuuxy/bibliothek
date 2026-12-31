import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => (await res.json()).error)
}));
/** Was die Liste auf ein Signal hin tut. @type {Record<string, () => unknown>} */
let bei = {};
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => unknown} */ holeNeu) => {
		bei[name] = holeNeu;
		return () => delete bei[name];
	}
}));

import { apiFetch } from '../../apiFetch.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import ZurueckInsRegal from './ZurueckInsRegal.svelte';

// Die Liste der Bücher, die niemand abgeholt hat und die noch im Abholfach liegen
// (GET /api/vormerkungen/nicht-abgeholt, internal/api/theke/vormerkungen_nicht_abgeholt.go).

const TOR = { id: 'e1', barcode_id: 'B-000123', titel: 'Das schwarze Tor', signatur: 'Jug Pre' };
const MOMO = { id: 'e2', barcode_id: 'B-000456', titel: 'Momo', standort: 'Raum 12' };

/** @param {any} koerper @param {number} [status] */
const antwort = (koerper, status = 200) =>
	/** @type {any} */ ({ ok: status < 400, status, json: async () => koerper });
const zeilen = () =>
	screen.queryAllByRole('listitem').map((z) => z.textContent?.replace(/\s+/g, ' ').trim());
/** @param {string} titel */
const knopf = (titel) =>
	within(
		/** @type {HTMLElement} */ (
			screen.getAllByRole('listitem').find((z) => z.textContent?.includes(titel))
		)
	).getByRole('button', { name: 'Im Regal' });

/** Antwortet auf den Abruf der Liste und auf den Klick. @param {any} liste @param {any} klick */
function server(liste, klick = antwort({ status: 'ok', abholfach_fuer: '' })) {
	vi.mocked(apiFetch).mockImplementation(async (_adresse, optionen) =>
		optionen?.method === 'POST' ? klick : antwort(liste)
	);
}
const abrufe = () =>
	vi
		.mocked(apiFetch)
		.mock.calls.map(([adresse, optionen]) => `${optionen?.method ?? 'GET'} ${adresse}`);

beforeEach(() => {
	vi.clearAllMocks();
	bei = {};
	abholfachStore.verwirf();
	uiStore.zurueckzustellen = 0;
});
afterEach(() => {
	uiStore.zurueckzustellen = 0;
	vi.restoreAllMocks();
});

describe('ZurueckInsRegal', () => {
	it('nennt Buch und Platz, ohne Nummer und ohne Schüler', async () => {
		server([{ ...TOR, schueler_name: 'Mia Muster', klasse: '06B' }, MOMO]);
		render(ZurueckInsRegal);

		await waitFor(() => expect(zeilen()).toHaveLength(2));
		expect(abrufe()).toEqual(['GET /api/vormerkungen/nicht-abgeholt']);
		expect(screen.getByRole('heading', { level: 2 }).textContent).toBe('Zurück ins Regal');
		expect(
			screen.getByText('Nicht abgeholt: Stell das Buch aus dem Abholfach zurück ins Regal')
		).toBeTruthy();
		expect(zeilen()[0]).toMatch(/Das schwarze Tor Signatur Jug Pre Im Regal$/);
		expect(zeilen()[1]).toMatch(/Momo Standort Raum 12 Im Regal$/);
		expect(screen.queryByText(/B-000|Mia|06B/)).toBeNull();
		expect(uiStore.zurueckzustellen).toBe(2);
	});

	it('ist nicht da, solange es nichts zurückzustellen gibt', async () => {
		server([]);
		const { container } = render(ZurueckInsRegal);
		expect(container.textContent?.trim(), 'vor der Antwort').toBe('');
		await waitFor(() => expect(apiFetch).toHaveBeenCalledOnce());
		await new Promise((weiter) => setTimeout(weiter));
		expect(container.textContent?.trim(), 'nach der Antwort').toBe('');
	});

	it('sagt, wenn die Liste nicht geladen ist', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(
			antwort({ error: 'Datenbank nicht erreichbar' }, 503)
		);
		render(ZurueckInsRegal);
		expect(await screen.findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Zurück ins Regal' })).toBeTruthy();

		server([TOR]);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		expect(screen.queryByText('Datenbank nicht erreichbar')).toBeNull();
	});

	it('nimmt mit „Im Regal“ die Zeile weg und zieht die Zahl im Menü nach', async () => {
		server([TOR, MOMO]);
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(2));

		vi.mocked(apiFetch).mockClear();
		server([MOMO]);
		await fireEvent.click(knopf('Das schwarze Tor'));
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		expect(abrufe()).toEqual([
			'POST /api/vormerkungen/nicht-abgeholt/e1/zurueckgestellt',
			'GET /api/vormerkungen/nicht-abgeholt'
		]);
		expect(zeilen()[0]).toContain('Momo');
		expect(uiStore.zurueckzustellen).toBe(1);
		expect(abholfachStore.offen, 'niemand wartet').toBe(false);
	});

	it('nennt den Schüler, der das Buch inzwischen vorgemerkt hat', async () => {
		server([TOR], antwort({ status: 'ok', abholfach_fuer: 'Ben Berg, 06B' }));
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		await fireEvent.click(knopf('Das schwarze Tor'));
		await waitFor(() =>
			expect(abholfachStore.exemplare).toEqual([
				{ barcode_id: 'B-000123', titel: 'Das schwarze Tor', abholfach: 'Ben Berg, 06B' }
			])
		);
	});

	it('lässt die Zeile stehen und sagt es, wenn der Klick scheitert', async () => {
		const meldung = vi.spyOn(snackbars, 'addToast');
		server([TOR], antwort({ error: 'Keine Berechtigung' }, 403));
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		await fireEvent.click(knopf('Das schwarze Tor'));
		await waitFor(() => expect(meldung).toHaveBeenCalledWith('Keine Berechtigung', 'error'));
		expect(zeilen()).toHaveLength(1);
		expect(/** @type {HTMLButtonElement} */ (knopf('Das schwarze Tor')).disabled).toBe(false);
	});

	it('schickt einen zweiten Klick nicht noch einmal', async () => {
		/** @type {(a: any) => void} */
		let fertig = () => {};
		vi.mocked(apiFetch).mockImplementation(async (_adresse, optionen) =>
			optionen?.method === 'POST' ? new Promise((r) => (fertig = r)) : antwort([TOR, MOMO])
		);
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(2));
		await fireEvent.click(knopf('Das schwarze Tor'));
		expect(/** @type {HTMLButtonElement} */ (knopf('Das schwarze Tor')).disabled).toBe(true);
		expect(/** @type {HTMLButtonElement} */ (knopf('Momo')).disabled).toBe(false);
		await fireEvent.click(knopf('Das schwarze Tor'));
		expect(abrufe().filter((a) => a.startsWith('POST'))).toHaveLength(1);
		fertig(antwort({ status: 'ok', abholfach_fuer: '' }));
		await waitFor(() =>
			expect(/** @type {HTMLButtonElement} */ (knopf('Das schwarze Tor')).disabled).toBe(false)
		);
	});

	// Wer mehrere Bücher zurückgestellt hat, hakt sie zügig nacheinander ab.
	it('nimmt den Klick auf das nächste Buch an, bevor das erste gespeichert ist', async () => {
		vi.mocked(apiFetch).mockImplementation(async (_adresse, optionen) =>
			optionen?.method === 'POST' ? new Promise(() => {}) : antwort([TOR, MOMO])
		);
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(2));
		await fireEvent.click(knopf('Das schwarze Tor'));
		await fireEvent.click(knopf('Momo'));
		expect(abrufe().filter((a) => a.startsWith('POST'))).toEqual([
			'POST /api/vormerkungen/nicht-abgeholt/e1/zurueckgestellt',
			'POST /api/vormerkungen/nicht-abgeholt/e2/zurueckgestellt'
		]);
	});

	it('zieht nach, wenn das Buch an der Theke gescannt oder vorgemerkt wird', async () => {
		server([TOR]);
		render(ZurueckInsRegal);
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		server([]);
		expect(await bei.action()).toBe(true);
		await waitFor(() => expect(screen.queryByRole('heading')).toBeNull());
		expect(uiStore.zurueckzustellen).toBe(0);
	});
});
