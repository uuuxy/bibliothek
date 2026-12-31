import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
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
