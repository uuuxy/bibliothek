import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import { tippe } from '../../utils/scanTippen.js';
import ThekenAuskunft from './ThekenAuskunft.svelte';

// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den Bindestrich
// als ß (FACHKONZEPT §1); die Auskunft schlägt die Nummer nach, die die Theke nachschlägt.
describe('Theken-Auskunft', () => {
	it('liest in einem gescannten Etikett ein ß hinter der Vorsilbe als Bindestrich', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ barcode: 'B-00123', exemplare: [], ereignisse: [] })
			})
		);
		const screen = render(ThekenAuskunft);

		const feld = screen.getByLabelText('Buch-Barcode');
		await fireEvent.input(feld, { target: { value: 'Bß00123' } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld.closest('form')));

		expect(vi.mocked(apiFetch)).toHaveBeenCalledWith('/api/audit/tresen-auskunft?barcode=B-00123');
	});

	it.each([
		['ein altes Etikett mit der gedruckten Nummer', '9152400012358', '91524'],
		['eine ISBN vom Verlag ganz', '9783100012357', '9783100012357']
	])('nennt ohne Treffer %s', async (_name, barcode, genannt) => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ barcode, exemplare: [], ereignisse: [] })
			})
		);
		const screen = render(ThekenAuskunft);
		const feld = screen.getByLabelText('Buch-Barcode');
		await fireEvent.input(feld, { target: { value: barcode } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld.closest('form')));

		expect(await screen.findByText(genannt)).toBeTruthy();
	});

	// Nach dem ersten Buch steht seine Nummer noch im Feld. Hinge sich die zweite daran, hieße es von
	// einem Buch aus dem Bestand, seine Nummer sei nie vergeben worden.
	it('schlägt beim zweiten Scan das zweite Buch nach, auch wenn die erste Antwort später kommt', async () => {
		/** @type {((titel: string) => void)[]} */
		const antworte = [];
		vi.mocked(apiFetch)
			.mockClear()
			.mockImplementation(
				() =>
					new Promise((ja) =>
						antworte.push((titel) =>
							ja(
								/** @type {any} */ ({
									ok: true,
									json: async () => ({
										barcode: 'B-1',
										exemplare: [{ titel, status: 'im_bestand' }],
										ereignisse: []
									})
								})
							)
						)
					)
			);
		const screen = render(ThekenAuskunft);
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Buch-Barcode'));

		tippe(feld, 'B-00123');
		tippe(feld, 'B-00456');
		expect(vi.mocked(apiFetch).mock.calls.map(([pfad]) => pfad)).toEqual([
			'/api/audit/tresen-auskunft?barcode=B-00123',
			'/api/audit/tresen-auskunft?barcode=B-00456'
		]);
		expect(feld.value).toBe('B-00456');

		antworte[1]('Das zweite Buch');
		expect(await screen.findByText('Das zweite Buch')).toBeTruthy();
		antworte[0]('Das erste Buch');
		await new Promise((fertig) => setTimeout(fertig, 0));
		expect(screen.queryByText('Das erste Buch')).toBeNull();
		expect(screen.getByText('Das zweite Buch')).toBeTruthy();
	});

	it('zeigt den Fehler einer überholten Anfrage nicht, den der letzten schon, und lässt danach weiter nachschlagen', async () => {
		/** @type {((grund: Error) => void)[]} */
		const scheitere = [];
		vi.mocked(apiFetch)
			.mockReset()
			.mockImplementation(() => new Promise((_, nein) => scheitere.push(nein)));
		const screen = render(ThekenAuskunft);
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Buch-Barcode'));
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: /Nachschlagen/ })
		);
		tippe(feld, 'B-00123');
		tippe(feld, 'B-00456');

		scheitere[0](new Error('erste Anfrage'));
		await new Promise((fertig) => setTimeout(fertig, 0));
		expect(screen.queryByRole('alert')).toBeNull();
		expect(knopf.disabled, 'die zweite läuft noch').toBe(true);

		scheitere[1](new Error('zweite Anfrage'));
		expect((await screen.findByRole('alert')).textContent).toContain('zweite Anfrage');
		await vi.waitFor(() => expect(knopf.disabled).toBe(false));
	});

	// Ein bestelltes Exemplar hat seine Nummer schon; es heißt wie in der Buchakte, nicht „Im Bestand“.
	it('nennt ein bestelltes Exemplar „Bestellt“', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					barcode: 'B-00123',
					exemplare: [{ titel: 'Natura 2', status: 'bestellt' }],
					ereignisse: []
				})
			})
		);
		const screen = render(ThekenAuskunft);
		const feld = screen.getByLabelText('Buch-Barcode');
		await fireEvent.input(feld, { target: { value: 'B-00123' } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld.closest('form')));

		expect(await screen.findByText('Bestellt')).toBeTruthy();
		expect(screen.queryByText('Im Bestand')).toBeNull();
	});
});
