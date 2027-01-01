import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { put: vi.fn() }
}));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import ExemplarKarte from './ExemplarKarte.svelte';

// Status und Barcode eines Exemplars ändert ein Fenster. „Abbrechen“ und Escape sind beim Speichern
// nicht gesperrt: Was danach ankommt, sagt die Snackbar, und ein neu geöffnetes Fenster bleibt offen.

/** @type {(wert?: any) => void} */
let gib = () => {};
const spaeter = () => /** @type {any} */ (new Promise((ja) => (gib = ja)));
const warte = () => new Promise((r) => setTimeout(r, 20));
const meldungen = () => snackbars.toasts.map((t) => [t.message, t.type]);
const klicke = (/** @type {string} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));
const statusFeld = () => screen.queryByRole('combobox', { name: 'Status des Exemplars' });
const barcodeFeld = () => /** @type {HTMLInputElement} */ (screen.queryByLabelText('Barcode'));

function karte() {
	const onAbholfach = vi.fn();
	render(ExemplarKarte, {
		ex: {
			id: 'e1',
			barcode_id: 'B-1',
			ist_ausleihbar: false,
			ist_ausgesondert: false,
			im_bestand: true,
			zustand_notiz: 'Wasserschaden'
		},
		gewaehlt: false,
		darfBearbeiten: true,
		onToggleSelect: () => {},
		onDelete: () => {},
		onAbholfach
	});
	return onAbholfach;
}

beforeEach(() => {
	vi.mocked(apiClient.put).mockReset().mockImplementation(spaeter);
	vi.mocked(apiFetch).mockReset().mockImplementation(spaeter);
});
afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
});

describe('Exemplarkarte: der Status, dessen Antwort nach „Abbrechen“ kommt', () => {
	it('nennt die Ablehnung in der Snackbar', async () => {
		karte();
		await klicke('Status ändern');
		await klicke('Speichern');
		await klicke('Abbrechen');

		gib(serverAntwort(409, { error: 'Das Exemplar ist inzwischen ausgesondert' }));
		await waitFor(() =>
			expect(meldungen()).toEqual([['Das Exemplar ist inzwischen ausgesondert', 'error']])
		);
	});

	it('lässt ein neu geöffnetes Fenster offen und nennt den Wartenden trotzdem', async () => {
		const onAbholfach = karte();
		await klicke('Status ändern');
		await klicke('Speichern');
		await klicke('Abbrechen');
		await klicke('Status ändern');

		gib(serverAntwort(200, { abholfach_fuer: 'Nora Eiche, 07A' }));
		await waitFor(() => expect(onAbholfach).toHaveBeenCalledWith('Nora Eiche, 07A'));
		await warte();
		expect(statusFeld()).not.toBeNull();
	});

	// Der zweite Auftrag trüge den Status vom Öffnen und käme als „inzwischen geändert“ zurück.
	it('nimmt bis zur Antwort keinen zweiten Auftrag an', async () => {
		karte();
		await klicke('Status ändern');
		const notiz = screen.getByLabelText('Notiz zum Status');
		tippe(notiz, ' am Rand', 120);
		tippe(notiz, '', 120);
		const knopf = await screen.findByRole('button', { name: 'Wird gespeichert …' });
		expect(/** @type {HTMLButtonElement} */ (knopf).disabled).toBe(true);
		await fireEvent.click(knopf);
		expect(apiClient.put).toHaveBeenCalledTimes(1);

		gib(serverAntwort(500, { error: 'Nicht gespeichert' }));
		expect((await screen.findByRole('alert')).textContent).toBe('Nicht gespeichert');
		await klicke('Speichern');
		expect(apiClient.put).toHaveBeenCalledTimes(2);
	});
});

describe('Exemplarkarte: der Barcode, dessen Antwort nach Escape kommt', () => {
	async function speichereUndSchliesse() {
		karte();
		await klicke('Barcode zuweisen oder ändern');
		await fireEvent.input(barcodeFeld(), { target: { value: 'B-2' } });
		await klicke('Speichern');
		await fireEvent.keyDown(barcodeFeld(), { key: 'Escape' });
		expect(barcodeFeld()).toBeNull();
	}

	it('nennt die Ablehnung in der Snackbar', async () => {
		await speichereUndSchliesse();
		gib(serverAntwort(409, { error: 'Der Barcode B-2 ist schon vergeben' }));
		await waitFor(() =>
			expect(meldungen()).toEqual([['Der Barcode B-2 ist schon vergeben', 'error']])
		);
	});

	it('nennt den Erfolg und lässt ein neu geöffnetes Feld offen', async () => {
		await speichereUndSchliesse();
		await klicke('Barcode zuweisen oder ändern');
		gib(serverAntwort(200, {}));
		await waitFor(() => expect(meldungen()).toEqual([['Barcode B-2 gespeichert', 'success']]));
		expect(barcodeFeld()).not.toBeNull();
	});

	it('die interne ID ersetzt nicht, was inzwischen im Feld steht', async () => {
		karte();
		await klicke('Barcode zuweisen oder ändern');
		await klicke('Interne ID generieren');
		await fireEvent.input(barcodeFeld(), { target: { value: 'B-7' } });
		gib(serverAntwort(200, { next_barcode: 'INT-1' }));
		await warte();
		expect(barcodeFeld().value).toBe('B-7');
	});
});
