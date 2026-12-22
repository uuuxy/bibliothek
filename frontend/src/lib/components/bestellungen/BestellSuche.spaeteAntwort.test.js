import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// Warenkorb und Bestell-Store bleiben echt: Geprüft wird, was an den Server geht.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiPut: vi.fn(),
	apiPost: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiPut, apiPost } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import BestellSuche from './BestellSuche.svelte';

// „In den Warenkorb“ speichert erst Signatur, Schlagworte und Kennzeichen und legt dann hinein. Bis
// dahin kann jemand abbrechen, den nächsten Titel wählen oder die nächste Suche tippen.

const treffer = (/** @type {string} */ id, /** @type {string} */ titel) => ({
	...{ id, titel, source: 'local', isbn: `978-${id}`, signatur: `S ${id}`, preis_vorschlag: 10 },
	...{ ist_lernmittel: false, dnb_vorschlag_da: true }
});

/** Gibt die erste Antwort auf ein PUT frei; sie steht bis dahin aus. */
let gib = () => {};
const warte = () => new Promise((r) => setTimeout(r, 20));
const geschrieben = () => vi.mocked(apiPut).mock.calls.map(([pfad, rumpf]) => [pfad, rumpf]);
const imWarenkorb = () =>
	vi
		.mocked(apiPost)
		.mock.calls.filter(([pfad]) => pfad === '/api/warenkorb')
		.map(([, rumpf]) => /** @type {any} */ (rumpf));
const klicke = (/** @type {string | RegExp} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));

const suchfeld = () =>
	/** @type {HTMLInputElement} */ (
		screen.getByLabelText('Titel suchen & hinzufügen', { selector: 'input' })
	);
const signatur = () => /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Signatur/));

/** @param {string} id @param {string} titel @param {'local' | 'dnb'} [source] */
async function waehle(id, titel, source = 'local') {
	bestellStore.searchResults = [{ ...treffer(id, titel), source }];
	bestellStore.showDropdown = true;
	await fireEvent.click(await screen.findByRole('button', { name: new RegExp(titel) }));
}

/** Titel a mit neuer Signatur, ohne sein Schlagwort und als Lernmittel: Das erste PUT steht aus. */
async function uebernimmA() {
	render(BestellSuche);
	await waehle('a', 'Erster Band');
	await fireEvent.click(await screen.findByRole('button', { name: '„Tiere“ entfernen' }));
	await fireEvent.input(signatur(), { target: { value: 'S neu' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Lernmittel' }));
	await klicke('In den Warenkorb');
	await waitFor(() => expect(apiPut).toHaveBeenCalled());
}

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockImplementation(async (url) =>
		serverAntwort(
			200,
			/titel\/.+\/schlagworte$/.test(String(url)) ? { schlagworte: ['Tiere'] } : []
		)
	);
	vi.mocked(apiPut)
		.mockReset()
		.mockResolvedValue({})
		.mockImplementationOnce(() => new Promise((ja) => (gib = () => ja({}))));
	vi.mocked(apiPost).mockReset().mockResolvedValue([]);
	bestellStore.resetSearch();
});
afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	authStore.currentUser = null;
});

describe('BestellSuche: der Titel wird noch gespeichert', () => {
	it('der nächste gewählte behält sein Fenster und seine Angaben', async () => {
		await uebernimmA();
		await waehle('b', 'Zweiter Band');

		gib();
		await waitFor(() => expect(imWarenkorb()).toHaveLength(1));
		await warte();

		expect(imWarenkorb()[0]).toMatchObject({ titel_id: 'a', mittel: 'land' });
		expect(geschrieben()).toHaveLength(3);
		expect(geschrieben()).toEqual(
			expect.arrayContaining([
				['/api/buecher/titel/a/signatur', { signatur: 'S neu' }],
				['/api/buecher/titel/a/schlagworte', { schlagworte: [] }],
				['/api/buecher/titel/a/lernmittel', { ist_lernmittel: true }]
			])
		);
		expect(screen.getByText('Zweiter Band')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'In den Warenkorb' })).toBeTruthy();
	});

	it('nach „Abbrechen“ kommt er nicht in den Warenkorb', async () => {
		await uebernimmA();
		await klicke('Abbrechen');

		gib();
		await warte();

		expect(imWarenkorb()).toEqual([]);
		expect(snackbars.toasts.map((t) => t.message)).toEqual([]);
	});

	it('die nächste Suche bleibt im Feld stehen', async () => {
		await uebernimmA();
		await fireEvent.input(suchfeld(), { target: { value: 'Zw' } });

		gib();
		await waitFor(() => expect(imWarenkorb()).toHaveLength(1));
		await warte();

		expect(suchfeld().value).toBe('Zw');
	});
});

// Einen Treffer aus der DNB legt erst der Server im Katalog an, und das dauert Sekunden.
describe('BestellSuche: der Titel aus der DNB wird noch angelegt', () => {
	const ANLEGEN = 'Titel wird im Katalog angelegt …';
	/** @type {Record<string, () => void>} */
	let angelegt = {};

	beforeEach(() => {
		angelegt = {};
		vi.mocked(apiPost).mockImplementation(
			(_pfad, /** @type {any} */ rumpf) =>
				new Promise((ja) => {
					const id = rumpf.isbn.replace('978-', '');
					angelegt[id] = () => ja({ titel_id: id, titel: `Titel ${id}`, isbn: rumpf.isbn });
				})
		);
	});

	it('das Fenster des danach gewählten bleibt mit der Eingabe stehen', async () => {
		render(BestellSuche);
		await waehle('n', 'Neuer Band', 'dnb');
		await waehle('b', 'Zweiter Band');
		expect(screen.queryByText(ANLEGEN)).toBeNull();
		await fireEvent.input(signatur(), { target: { value: 'S getippt' } });

		angelegt.n();
		await warte();

		expect(screen.getByText('Zweiter Band')).toBeTruthy();
		expect(signatur().value).toBe('S getippt');
	});

	it('von zweien aus der DNB öffnet der zuletzt gewählte sein Fenster', async () => {
		render(BestellSuche);
		await waehle('n', 'Neuer Band', 'dnb');
		await waehle('m', 'Noch ein Band', 'dnb');

		angelegt.n();
		await warte();
		expect(screen.queryByRole('button', { name: 'In den Warenkorb' })).toBeNull();
		expect(screen.getByText(ANLEGEN)).toBeTruthy();

		angelegt.m();
		expect(await screen.findByText('Titel m')).toBeTruthy();
		expect(screen.queryByText(ANLEGEN)).toBeNull();
	});

	it('eine danach getippte Suche bleibt stehen, das Fenster öffnet sich darunter', async () => {
		render(BestellSuche);
		await waehle('n', 'Neuer Band', 'dnb');
		await fireEvent.input(suchfeld(), { target: { value: 'Zw' } });

		angelegt.n();

		expect(await screen.findByText('Titel n')).toBeTruthy();
		expect(suchfeld().value).toBe('Zw');
	});
});
