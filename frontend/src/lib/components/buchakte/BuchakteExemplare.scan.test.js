import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import BuchakteExemplare from './BuchakteExemplare.svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {object} */ (await importOriginal()),
	apiClient: { put: vi.fn() }
}));

// Wer Etiketten klebt, scannt ein Buch nach dem anderen. Der Scan speichert und schließt das Fenster,
// der Fokus steht wieder auf dem Stift. Öffnete ihn das Enter des nächsten Scans, bekäme dasselbe
// Exemplar mit dem übernächsten die Nummer eines anderen Buchs.

/** @type {(wert?: any) => void} */
let antworte = () => {};
const fenster = () => screen.queryByRole('dialog');
const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText('Barcode'));
const stift = () => screen.getByRole('button', { name: 'Barcode zuweisen oder ändern' });

async function oeffneBarcode() {
	render(BuchakteExemplare, {
		exemplare: [{ id: 'e1', barcode_id: 'B-1', ist_ausleihbar: true, ist_verfuegbar: true }],
		titel: { id: 't1', title: 'Sternenfahrt' },
		ladeAlles: vi.fn()
	});
	stift().focus();
	await fireEvent.click(stift());
	await waitFor(() => expect(document.activeElement).toBe(feld()));
}

beforeEach(() => {
	authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['edit_copies', 'view_books'] };
	vi.mocked(apiClient.put)
		.mockReset()
		.mockImplementation(() => /** @type {any} */ (new Promise((ja) => (antworte = ja))));
});

describe('Exemplare der Buchakte: ein Scan nach dem anderen', () => {
	it('der nächste Scan öffnet das Fenster nicht noch einmal', async () => {
		await oeffneBarcode();
		tippe(feld(), 'B-0041873');
		expect(apiClient.put, 'im Fenster speichert er').toHaveBeenCalledTimes(1);
		antworte({ ok: true });
		await waitFor(() => expect(fenster()).toBeNull());
		expect(document.activeElement).toBe(stift());

		expect(tippe(stift(), 'B-0041874').defaultPrevented).toBe(true);
		expect(snackbars.toasts.map((t) => t.message)).toEqual([
			'Der Scan zählt nicht: Erst am Exemplar den Barcode wählen, dann scannen'
		]);
		expect(tippe(stift(), '').defaultPrevented, 'Enter von Hand').toBe(false);
		expect(apiClient.put).toHaveBeenCalledTimes(1);
	});

	// Antwortet der Server langsam, scannt man noch einmal, und das Fenster schließt mitten im Scan.
	it('auch nicht, wenn es mitten im Scan schließt', async () => {
		await oeffneBarcode();
		let zeit = 1000;
		const taste = (/** @type {string} */ key) => {
			const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
			Object.defineProperty(e, 'timeStamp', { value: (zeit += 5) });
			document.activeElement?.dispatchEvent(e);
			return e;
		};
		tippe(feld(), 'B-0041873');
		zeit = 5000;
		for (const key of 'B-00418') taste(key);
		antworte({ ok: true });
		await waitFor(() => expect(document.activeElement).toBe(stift()));
		taste('7');
		taste('3');
		expect(taste('Enter').defaultPrevented).toBe(true);
	});

	it('und auf dem Stift für den Status auch nicht', async () => {
		await oeffneBarcode();
		await fireEvent.keyDown(feld(), { key: 'Escape' });
		await waitFor(() => expect(fenster()).toBeNull());
		const status = screen.getByRole('button', { name: 'Status ändern' });
		expect(tippe(status, 'B-0041873').defaultPrevented).toBe(true);
	});
});
