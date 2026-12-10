import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import Eigenschaften from './Eigenschaften.svelte';
import { fuegeBilderHinzu, resetDesign } from './idDesignerStore.svelte.js';
import { KARTE_BREITE_MM } from './kartenRand.js';

vi.mock('../apiFetch.js', () => ({ apiFetch: vi.fn() }));

// Im Seitenfeld gilt dieselbe Regel wie beim Ziehen: Kein Element ragt über die Karte, und der
// Rahmen eines Bilds behält dessen Form.
describe('Eigenschaften: Position und Größe', () => {
	beforeEach(() => resetDesign());

	function zeigeBild() {
		const [bild] = fuegeBilderHinzu('front', ['data:image/gif;base64,AA==']);
		const ansicht = render(Eigenschaften, { gewaehlteKennung: bild.id, side: 'front' });
		const feld = (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (ansicht.getByLabelText(name));
		return { bild, feld };
	}

	it('die Höhe eines Bilds folgt der Breite', async () => {
		const { bild, feld } = zeigeBild();
		await fireEvent.input(feld('Breite'), { target: { value: '40' } });
		expect([bild.width, bild.height]).toEqual([40, 20]);
	});

	it('eine Breite über die Karte hinaus endet am Rand, und das Feld zeigt danach, was gilt', async () => {
		const { bild, feld } = zeigeBild();
		await fireEvent.input(feld('Breite'), { target: { value: '100' } });
		expect(bild.x + bild.width).toBeCloseTo(KARTE_BREITE_MM);

		await fireEvent.input(feld('Breite'), { target: { value: '120' } });
		await fireEvent.change(feld('Breite'));
		expect(feld('Breite').value).toBe('75.6');
	});

	it('die Breite eines Bilds folgt der Höhe, eine leere Höhe ändert nichts', async () => {
		const { bild, feld } = zeigeBild();
		await fireEvent.input(feld('Höhe'), { target: { value: '' } });
		expect([bild.width, bild.height]).toEqual([20, 10]);
		await fireEvent.input(feld('Höhe'), { target: { value: '15' } });
		expect([bild.width, bild.height]).toEqual([30, 15]);
	});
});
