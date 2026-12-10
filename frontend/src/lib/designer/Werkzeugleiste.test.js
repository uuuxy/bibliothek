import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('./kartenBild.js', () => ({ leseKartenBild: vi.fn(), passeRahmenAnsBild: vi.fn() }));

import Werkzeugleiste from './Werkzeugleiste.svelte';
import { idStore, resetDesign } from './idDesignerStore.svelte.js';
import { leseKartenBild } from './kartenBild.js';
import { snackbars } from '../stores/snackbars.svelte.js';

const leer = () => {};

/** @param {'front'|'back'} side */
function leiste(side) {
	return render(Werkzeugleiste, {
		zoom: 1,
		onZoom: leer,
		side,
		onSide: leer,
		druckArt: 'card',
		onDruckArt: leer,
		onPrint: leer,
		barcodeType: 'code39',
		onBarcodeType: leer,
		onVorlage: leer,
		muster: null
	});
}

// Vorder- und Rückseite tragen je einen eigenen Hintergrund; die Auswahl gilt der Seite, die
// gerade offen ist.
describe('Werkzeugleiste: Karten-Hintergrund', () => {
	beforeEach(() => resetDesign());

	it('färbt die offene Seite, die andere bleibt', async () => {
		const vorn = idStore.front.theme;
		const screen = leiste('back');

		await fireEvent.click(screen.getByRole('combobox', { name: 'Karten-Hintergrund' }));
		await fireEvent.click(await screen.findByRole('option', { name: 'Smaragd' }));

		expect(idStore.back.theme).toBe('smaragd');
		expect(idStore.front.theme).toBe(vorn);
	});
});

// Je Datei eine Meldung: Die letzte ersetzt die übrigen, und welche Bilder noch fehlen, erführe niemand.
describe('Werkzeugleiste: Bilder', () => {
	it('sagt nichts, wenn alle ankommen', async () => {
		resetDesign();
		const meldung = vi.spyOn(snackbars, 'addToast');
		meldung.mockClear();
		vi.mocked(leseKartenBild).mockResolvedValue('data:image/png;base64,AA==');
		const screen = leiste('front');
		const feld = /** @type {HTMLInputElement} */ (
			screen.container.querySelector('input[type="file"]')
		);
		const vorher = idStore.front.elements.length;
		Object.defineProperty(feld, 'files', { value: [new File(['x'], 'gut.png')] });
		await fireEvent.change(feld);
		await vi.waitFor(() => expect(idStore.front.elements).toHaveLength(vorher + 1));
		expect(meldung).not.toHaveBeenCalled();
	});

	it('nennt jedes Bild, das nicht ankam, in einer Meldung', async () => {
		resetDesign();
		const meldung = vi.spyOn(snackbars, 'addToast');
		vi.mocked(leseKartenBild).mockImplementation(async (/** @type {File} */ datei) => {
			if (datei.name === 'gut.png') return 'data:image/png;base64,AA==';
			throw new Error(`${datei.name} ist zu groß`);
		});
		const screen = leiste('front');
		const feld = /** @type {HTMLInputElement} */ (
			screen.container.querySelector('input[type="file"]')
		);
		const vorher = idStore.front.elements.length;
		Object.defineProperty(feld, 'files', {
			value: ['eins.png', 'gut.png', 'zwei.png'].map((name) => new File(['x'], name))
		});
		await fireEvent.change(feld);
		await vi.waitFor(() => expect(meldung).toHaveBeenCalled());
		expect(meldung).toHaveBeenCalledOnce();
		expect(meldung).toHaveBeenCalledWith('eins.png ist zu groß · zwei.png ist zu groß', 'error');
		expect(idStore.front.elements).toHaveLength(vorher + 1);
	});
});
