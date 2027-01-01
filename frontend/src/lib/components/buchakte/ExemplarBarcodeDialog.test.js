import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { put: vi.fn() },
	leseApiFehler: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({ nichtGespeichert: vi.fn() }));

import { apiClient, apiFetch, leseApiFehler } from '../../apiFetch.js';
import { nichtGespeichert } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import ExemplarBarcodeDialog from './ExemplarBarcodeDialog.svelte';

const OK = /** @type {any} */ ({ ok: true });

/** Wer das Fenster öffnet, kann sofort scannen. @param {any} ex */
async function oeffne(ex) {
	const onclose = vi.fn();
	const screen = render(ExemplarBarcodeDialog, { ex, onclose });
	const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Barcode'));
	await vi.waitFor(() => expect(document.activeElement).toBe(feld));
	return { ...screen, feld, onclose };
}

beforeEach(() => {
	vi.mocked(apiClient.put).mockReset().mockResolvedValue(OK);
});

describe('Barcode eines Exemplars', () => {
	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den Bindestrich
	// als ß (FACHKONZEPT §1): Gespeichert wird, was die Theke beim Scan nachschlägt.
	it('ein Scan ersetzt die Nummer und speichert sofort, so, wie die Theke sie liest', async () => {
		const ex = { id: 'e1', barcode_id: 'B-4711' };
		const { feld, onclose } = await oeffne(ex);

		tippe(feld, 'Bß00123');

		expect(vi.mocked(apiClient.put).mock.calls).toEqual([
			['/api/buecher/exemplare/e1/barcode', { barcode: 'B-00123' }]
		]);
		await vi.waitFor(() => expect(onclose).toHaveBeenCalled());
		expect(ex.barcode_id).toBe('B-00123');
	});

	it('beginnt mit der markierten Nummer: Was jemand tippt, ersetzt sie', async () => {
		const { feld, getByRole } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		expect(getByRole('dialog', { name: 'Barcode ändern' })).toBeTruthy();
		expect([feld.value, feld.selectionStart, feld.selectionEnd]).toEqual(['B-4711', 0, 6]);
	});

	// Ein Klick ins Feld nimmt die Markierung weg, und der Scanner tippt an die Stelle des Cursors.
	it('auch nach einem Klick ins Feld', async () => {
		const { feld } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		feld.setSelectionRange(6, 6);

		tippe(feld, 'B-00123');

		expect(vi.mocked(apiClient.put).mock.calls).toEqual([
			['/api/buecher/exemplare/e1/barcode', { barcode: 'B-00123' }]
		]);
	});

	it.each(['Abbrechen', 'Interne ID generieren'])(
		'auch mit dem Fokus auf „%s“, ohne den Knopf zu drücken',
		async (name) => {
			const { getByRole, feld } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
			const knopf = getByRole('button', { name });
			knopf.focus();

			expect(tippe(knopf, 'B-00123').defaultPrevented).toBe(true);

			expect(apiClient.put).toHaveBeenCalledWith('/api/buecher/exemplare/e1/barcode', {
				barcode: 'B-00123'
			});
			await vi.waitFor(() => expect(feld.value).toBe('B-00123'));
		}
	);

	// Das Feld ist mit der gedruckten Nummer vorbelegt. Ginge sie unverändert hinaus, verlöre das Buch
	// seinen Strichcode.
	it.each(['76887', '7688700012351'])(
		'schickt nichts, wenn die Nummer des Buchs stehen bleibt: %s',
		async (nummer) => {
			const ex = { id: 'e1', barcode_id: '7688700012351' };
			const { feld, onclose, getByText } = await oeffne(ex);
			expect(feld.value).toBe('76887');
			await fireEvent.input(feld, { target: { value: nummer } });

			await fireEvent.click(getByText('Speichern'));

			expect(onclose).toHaveBeenCalledTimes(1);
			expect(apiClient.put).not.toHaveBeenCalled();
			expect(ex.barcode_id).toBe('7688700012351');
		}
	);

	it('nennt nach dem Scan eines alten Etiketts die Nummer, die darauf gedruckt ist', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.put).mockReturnValue(new Promise((ja) => (antworte = ja)));
		const ex = { id: 'e1', barcode_id: 'B-00123' };
		const { feld, unmount } = await oeffne(ex);

		tippe(feld, '7688700012351');
		// Nur ein Fenster, das vor der Antwort zu ist, braucht die Meldung.
		unmount();
		antworte(OK);

		await vi.waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Barcode 76887 gespeichert', 'success')
		);
		expect(ex.barcode_id, 'an den Server und in die Akte geht der Strichcode').toBe(
			'7688700012351'
		);
	});

	// Nach einem Klick auf „Speichern“ stünde der Fokus auf dem Knopf, und der nächste Scan fiele ins Leere.
	it('führt nach einer Ablehnung zurück ins Feld und markiert die Nummer', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(/** @type {any} */ ({ ok: false }));
		vi.mocked(leseApiFehler).mockResolvedValue('schon vergeben');
		const { feld, getByRole } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		await fireEvent.input(feld, { target: { value: 'B-00123' } });
		const speichern = getByRole('button', { name: 'Speichern' });
		speichern.focus();
		await fireEvent.click(speichern);

		await vi.waitFor(() => expect(document.activeElement).toBe(feld));
		expect([feld.selectionStart, feld.selectionEnd]).toEqual([0, 7]);
	});

	it('der nächste Versuch beginnt ohne den Satz des letzten', async () => {
		vi.mocked(apiClient.put).mockResolvedValueOnce(/** @type {any} */ ({ ok: false }));
		vi.mocked(leseApiFehler).mockResolvedValueOnce('schon vergeben');
		const { feld, findByText, queryByText } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		tippe(feld, 'B-00123');
		expect(await findByText('schon vergeben')).toBeTruthy();

		vi.mocked(apiClient.put).mockReturnValueOnce(new Promise(() => {}));
		tippe(feld, 'B-00124');
		await vi.waitFor(() => expect(queryByText('schon vergeben')).toBeNull());
	});

	it('sagt am Feld, warum keine interne Nummer kam', async () => {
		const { getByRole, findByText } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		const knopf = getByRole('button', { name: 'Interne ID generieren' });

		vi.mocked(apiFetch).mockResolvedValueOnce(/** @type {any} */ ({ ok: false }));
		vi.mocked(leseApiFehler).mockResolvedValueOnce('keine Nummer frei');
		await fireEvent.click(knopf);
		expect(await findByText('keine Nummer frei')).toBeTruthy();

		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('offline'));
		await fireEvent.click(knopf);
		expect(await findByText('Netzwerkfehler')).toBeTruthy();
	});

	// Der Knopf steht im Formular: Ohne eigene Art schickte er es ab.
	it('„Interne ID generieren“ füllt das Feld und speichert noch nicht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ next_barcode: 'B-00777' }) })
		);
		const { feld, getByRole } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		await fireEvent.click(getByRole('button', { name: 'Interne ID generieren' }));
		await vi.waitFor(() => expect(feld.value).toBe('B-00777'));
		expect(apiClient.put).not.toHaveBeenCalled();
	});

	it('fragt ohne Antwort des Servers, ob es noch einmal versuchen soll', async () => {
		vi.mocked(apiClient.put).mockRejectedValueOnce(new Error('offline'));
		vi.mocked(nichtGespeichert).mockResolvedValueOnce(true);
		const { feld, onclose } = await oeffne({ id: 'e1', barcode_id: 'B-4711' });
		tippe(feld, 'B-00123');

		await vi.waitFor(() => expect(onclose).toHaveBeenCalled());
		expect(nichtGespeichert).toHaveBeenCalledWith(
			'Netzwerkfehler beim Speichern',
			'Nicht gespeichert'
		);
		expect(apiClient.put).toHaveBeenCalledTimes(2);
	});
});
