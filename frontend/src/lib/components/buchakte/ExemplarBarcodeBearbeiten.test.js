import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { put: vi.fn() },
	leseApiFehler: vi.fn()
}));

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import ExemplarBarcodeBearbeiten from './ExemplarBarcodeBearbeiten.svelte';

// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den Bindestrich
// als ß (FACHKONZEPT §1): Gespeichert wird, was die Theke beim Scan nachschlägt.
describe('Barcode eines Exemplars', () => {
	it('speichert eine gescannte Nummer so, wie die Theke sie liest', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(/** @type {any} */ ({ ok: true }));
		const ex = { id: 'e1', barcode_id: '4711' };
		const onDone = vi.fn();
		const screen = render(ExemplarBarcodeBearbeiten, { ex, vorgabe: '', onDone });

		await fireEvent.input(screen.getByLabelText('Barcode des Exemplars'), {
			target: { value: 'Bß00123' }
		});
		await fireEvent.click(screen.getByText('Speichern'));

		expect(vi.mocked(apiClient.put)).toHaveBeenCalledWith('/api/buecher/exemplare/e1/barcode', {
			barcode: 'B-00123'
		});
		await vi.waitFor(() => expect(onDone).toHaveBeenCalled());
		expect(ex.barcode_id).toBe('B-00123');
	});

	// Das Feld ist mit der gedruckten Nummer vorbelegt. Ginge sie unverändert hinaus, verlöre das Buch
	// seinen Strichcode.
	it.each(['76887', '7688700012351'])(
		'schickt nichts, wenn die Nummer des Buchs stehen bleibt: %s',
		async (nummer) => {
			vi.mocked(apiClient.put).mockClear();
			const ex = { id: 'e1', barcode_id: '7688700012351' };
			const onDone = vi.fn();
			const screen = render(ExemplarBarcodeBearbeiten, { ex, vorgabe: nummer, onDone });

			await fireEvent.click(screen.getByText('Speichern'));

			expect(onDone).toHaveBeenCalledTimes(1);
			expect(apiClient.put).not.toHaveBeenCalled();
			expect(ex.barcode_id).toBe('7688700012351');
		}
	);

	it('nennt nach dem Scan eines alten Etiketts die Nummer, die darauf gedruckt ist', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.put).mockReturnValue(new Promise((ja) => (antworte = ja)));
		const ex = { id: 'e1', barcode_id: 'B-00123' };
		const screen = render(ExemplarBarcodeBearbeiten, { ex, vorgabe: '', onDone: vi.fn() });

		await fireEvent.input(screen.getByLabelText('Barcode des Exemplars'), {
			target: { value: '7688700012351' }
		});
		await fireEvent.click(screen.getByText('Speichern'));
		// Nur ein Editor, der vor der Antwort zu ist, braucht die Meldung.
		screen.unmount();
		antworte({ ok: true });

		await vi.waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Barcode 76887 gespeichert', 'success')
		);
		expect(ex.barcode_id, 'an den Server und in die Akte geht der Strichcode').toBe(
			'7688700012351'
		);
	});
});
