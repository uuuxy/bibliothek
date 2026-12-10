import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import Eigenschaften from './Eigenschaften.svelte';
import Werkzeugleiste from './Werkzeugleiste.svelte';
import { fuegeBilderHinzu, idStore, resetDesign } from './idDesignerStore.svelte.js';
import { snackbars } from '../stores/snackbars.svelte.js';

vi.mock('../apiFetch.js', () => ({ apiFetch: vi.fn() }));
// jsdom zeichnet kein Bild: Das Verkleinern einer großen Datei scheitert hier wie an einer
// Datei, die der Browser nicht lesen kann.
vi.mock('../utils/bildVerkleinern.js', () => ({
	verkleinereBild: vi.fn(async () => {
		throw new Error('Invalid image');
	})
}));

// Ein Bild für die Karte kommt nur über das Dateifeld: Ein Schul-Logo lässt sich sonst nicht
// auf den Ausweis bringen.
const datei = () => new File(['png'], 'logo.png', { type: 'image/png' });

/** @param {string} kennung */
const inhalt = (kennung) => idStore.front.elements.find((e) => e.id === kennung)?.content;

function fuegeZweiBilderHinzu() {
	fuegeBilderHinzu('front', ['data:image/gif;base64,erstes', 'data:image/gif;base64,zweites']);
	return idStore.front.elements.slice(-2).map((e) => e.id);
}

const LEISTE = {
	zoom: 100,
	onZoom: vi.fn(),
	side: /** @type {'front'} */ ('front'),
	onSide: vi.fn(),
	druckArt: /** @type {'card'} */ ('card'),
	onDruckArt: vi.fn(),
	onPrint: vi.fn(),
	barcodeType: /** @type {'code39'} */ ('code39'),
	onBarcodeType: vi.fn(),
	onVorlage: vi.fn(),
	muster: null
};

describe('Ausweis-Designer: Bild hochladen', () => {
	beforeEach(() => resetDesign());

	// Ein Bild, das nicht ankommt, wird beim Namen gemeldet und hält die übrigen nicht auf.
	it('die Werkzeugleiste meldet die Datei, die nicht ankommt, und nimmt die übrigen', async () => {
		const melden = vi.spyOn(snackbars, 'addToast');
		const vorher = idStore.front.elements.length;
		const { container } = render(Werkzeugleiste, LEISTE);
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		const gross = new File([new Uint8Array(400_000)], 'plakat.png', { type: 'image/png' });

		await fireEvent.change(feld, { target: { files: [datei(), gross] } });

		await waitFor(() =>
			expect(melden).toHaveBeenCalledWith(
				'„plakat.png“ ist kein Bild, das der Browser lesen kann',
				'error'
			)
		);
		expect(idStore.front.elements).toHaveLength(vorher + 1);
		melden.mockRestore();
	});

	it('die Werkzeugleiste legt je Datei ein Bild auf die Karte', async () => {
		const vorher = idStore.front.elements.length;
		const { container } = render(Werkzeugleiste, LEISTE);
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));

		await fireEvent.change(feld, { target: { files: [datei(), datei()] } });

		await waitFor(() => expect(idStore.front.elements).toHaveLength(vorher + 2));
	});

	// Bliebe die Datei im Feld stehen, meldete der Browser beim zweiten Wählen derselben Datei
	// keine Änderung, und ein gelöschtes Logo käme nicht mehr auf die Karte.
	it('die Werkzeugleiste leert das Feld nach dem Einlesen', async () => {
		const { container } = render(Werkzeugleiste, LEISTE);
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		const geleert = vi.fn();
		Object.defineProperty(feld, 'value', { configurable: true, set: geleert });

		await fireEvent.change(feld, { target: { files: [datei()] } });

		await waitFor(() => expect(geleert).toHaveBeenCalledWith(''));
	});

	// Ohne Leeren käme dasselbe Bild für ein zweites Element nicht an: Das Feld bleibt beim Wechsel
	// des Elements dasselbe, und der Browser meldet keine Änderung.
	it('die Eigenschaften leeren das Feld nach dem Wählen', async () => {
		const element = idStore.front.elements.find((e) => e.type === 'logo' || e.type === 'image');
		const kennung = /** @type {any} */ (element).id;
		const { container } = render(Eigenschaften, { gewaehlteKennung: kennung, side: 'front' });
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		const geleert = vi.fn();
		Object.defineProperty(feld, 'value', { configurable: true, set: geleert });

		await fireEvent.change(feld, { target: { files: [datei()] } });

		expect(geleert).toHaveBeenCalledWith('');
	});

	it('das Bild geht an das Element, das beim Wählen gewählt war', async () => {
		const [erstes, zweites] = fuegeZweiBilderHinzu();
		const screen = render(Eigenschaften, { gewaehlteKennung: erstes, side: 'front' });
		const feld = /** @type {HTMLInputElement} */ (
			screen.container.querySelector('input[type="file"]')
		);

		await fireEvent.change(feld, { target: { files: [datei()] } });
		await screen.rerender({ gewaehlteKennung: zweites });

		await waitFor(() => expect(inhalt(erstes)).toMatch(/^data:image\/png/));
		expect(inhalt(zweites)).toBe('data:image/gif;base64,zweites');
	});

	it('die Eigenschaften tauschen das Bild des gewählten Elements', async () => {
		const element = idStore.front.elements.find((e) => e.type === 'logo' || e.type === 'image');
		const kennung = /** @type {any} */ (element).id;
		const { container } = render(Eigenschaften, { gewaehlteKennung: kennung, side: 'front' });
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));

		await fireEvent.change(feld, { target: { files: [datei()] } });

		await waitFor(() =>
			expect(idStore.front.elements.find((e) => e.id === kennung)?.content).toMatch(
				/^data:image\/png/
			)
		);
	});
});

// Der Rahmen legt sich eng um das Bild, nach dem Hochladen wie nach dem Tausch der Datei.
describe('Ausweis-Designer: der Rahmen in der Form des Bildes', () => {
	beforeEach(() => {
		resetDesign();
		// jsdom liest keine Bilder: Dieses meldet 4:1, sobald es eine Quelle bekommt.
		vi.stubGlobal(
			'Image',
			class {
				naturalWidth = 400;
				naturalHeight = 100;
				/** @type {(() => void) | null} */
				onload = null;
				/** @type {(() => void) | null} */
				onerror = null;
				set src(/** @type {string} */ _quelle) {
					queueMicrotask(() => this.onload?.());
				}
			}
		);
	});
	afterEach(() => vi.unstubAllGlobals());

	it('nach dem Hochladen', async () => {
		const { container } = render(Werkzeugleiste, LEISTE);
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		await fireEvent.change(feld, { target: { files: [datei()] } });
		await waitFor(() =>
			expect(idStore.front.elements.at(-1)).toMatchObject({ x: 10, y: 12.5, width: 20, height: 5 })
		);
	});

	it('nach dem Tausch der Datei, wo das Bild stand', async () => {
		const [kennung] = fuegeZweiBilderHinzu();
		const { container } = render(Eigenschaften, { gewaehlteKennung: kennung, side: 'front' });
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		await fireEvent.change(feld, { target: { files: [datei()] } });
		await waitFor(() =>
			expect(idStore.front.elements.find((e) => e.id === kennung)).toMatchObject({
				x: 10,
				y: 12.5,
				width: 20,
				height: 5,
				proportional: true
			})
		);
	});

	it('ohne den Haken sind Breite und Höhe frei, mit ihm liegt der Rahmen wieder eng', async () => {
		const [kennung] = fuegeZweiBilderHinzu();
		const bild = /** @type {any} */ (idStore.front.elements.find((e) => e.id === kennung));
		const ansicht = render(Eigenschaften, { gewaehlteKennung: kennung, side: 'front' });
		const haken = /** @type {HTMLInputElement} */ (
			ansicht.getByLabelText('Proportionale Skalierung')
		);
		expect(haken.checked).toBe(true);

		await fireEvent.click(haken);
		expect(bild).toMatchObject({ proportional: false, stretch: true });
		await fireEvent.input(ansicht.getByLabelText('Höhe'), { target: { value: '8' } });
		expect([bild.width, bild.height]).toEqual([20, 8]);

		await fireEvent.click(haken);
		await waitFor(() =>
			expect(bild).toMatchObject({ x: 10, y: 11.5, width: 20, height: 5, proportional: true })
		);
		expect('stretch' in bild).toBe(false);
	});

	it('ohne den Haken füllt auch ein getauschtes Bild den Rahmen', async () => {
		const [kennung] = fuegeZweiBilderHinzu();
		const bild = /** @type {any} */ (idStore.front.elements.find((e) => e.id === kennung));
		Object.assign(bild, { proportional: false, stretch: true });
		const ansicht = render(Eigenschaften, { gewaehlteKennung: kennung, side: 'front' });
		const haken = /** @type {HTMLInputElement} */ (
			ansicht.getByLabelText('Proportionale Skalierung')
		);
		expect(haken.checked).toBe(false);
		const feld = /** @type {HTMLInputElement} */ (
			ansicht.container.querySelector('input[type="file"]')
		);
		await fireEvent.change(feld, { target: { files: [datei()] } });
		await waitFor(() => expect(bild.content).toMatch(/^data:image\/png/));
		// Das Bild meldet seine Maße erst danach.
		await new Promise((weiter) => setTimeout(weiter));
		expect(bild).toMatchObject({ x: 10, y: 10, width: 20, height: 10, stretch: true });
	});
});
