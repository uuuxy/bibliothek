import { describe, it, expect, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import Kartenseite from './Kartenseite.svelte';
import { idStore } from './idDesignerStore.svelte.js';
import { strichcodeBildOptionenFuerElement } from '../utils/strichcodeBild.js';

/**
 * Der Testdruck des Ausweis-Designers und der echte Ausweis rendern beide über
 * Kartenseite — und müssen sich an genau EINER Stelle unterscheiden: bei leeren Bild-,
 * Logo- und Passbildfeldern.
 *
 * Der gemeldete Fehler (24.08.2026): „Testausdruck im Druck-Center bringt nicht das,
 * was man sieht — beim Schüler stimmt es." Ursache war kein Layoutfehler, sondern
 * genau dieser Unterschied ins Leere gedreht. Die Leinwand zeichnet für Logo und
 * Passbild einen gestrichelten Rahmen; Kartenseite liess beide Felder ersatzlos weg,
 * wenn kein Inhalt da war. Der Platzhalter-Schüler des Designers hat kein Foto, ein
 * frisch aufgesetztes Design kein Logo — auf dem Testdruck fehlten deshalb ausgerechnet
 * die zwei flächenkritischen Felder, die man darauf prüfen will. Beim echten Schüler
 * fiel nichts auf, weil der ein Foto hat.
 *
 * Die Gegenrichtung ist der wichtigere Teil der Zusicherung: Ein ECHTER Ausweis darf
 * niemals einen Rahmen mit der Aufschrift „PASSBILD" tragen, nur weil beim Schüler
 * kein Foto hinterlegt ist. Deshalb steht `platzhalter` auf false, wenn es niemand setzt.
 */

const SCHUELER_OHNE_FOTO = {
	id: 's-1',
	vorname: 'Max',
	nachname: 'Mustermann',
	barcode_id: 'DEMO-S-001',
	ausweis_gueltig_bis: 2027
};

beforeEach(() => {
	idStore.front.elements = [
		{
			id: 'logo',
			type: 'logo',
			content: '',
			x: 65,
			y: 3,
			width: 15,
			height: 13,
			zIndex: 2,
			show: true
		},
		{
			id: 'photo',
			type: 'photo',
			content: '',
			x: 5,
			y: 21,
			width: 22,
			height: 25,
			zIndex: 2,
			show: true
		}
	];
});

describe('Kartenseite: leere Bildfelder', () => {
	it('zeigt sie im Testdruck des Designers als beschrifteten Rahmen', () => {
		const { getByText } = render(Kartenseite, {
			props: {
				side: 'front',
				leser: SCHUELER_OHNE_FOTO,
				barcodeType: 'code39',
				platzhalter: true
			}
		});

		expect(getByText('LOGO')).toBeTruthy();
		expect(getByText('PASSBILD')).toBeTruthy();
	});

	it('lässt sie auf dem echten Ausweis leer — ohne Rahmen und ohne Aufschrift', () => {
		const { queryByText } = render(Kartenseite, {
			props: { side: 'front', leser: SCHUELER_OHNE_FOTO, barcodeType: 'code39' }
		});

		expect(queryByText('LOGO')).toBeNull();
		expect(queryByText('PASSBILD')).toBeNull();
	});

	it('rendert Farbflächen (box) als gefüllte Fläche — auch ohne Schüler (statisch)', () => {
		idStore.front.elements = [
			{
				id: 'kopfband',
				type: 'box',
				content: '',
				x: 0,
				y: 0,
				width: 85.6,
				height: 13.4,
				zIndex: 0,
				show: true,
				proportional: false,
				style: { color: '#101410', radius: 0 }
			}
		];

		const { container } = render(Kartenseite, {
			props: { side: 'front', leser: null, barcodeType: 'code39' }
		});

		const flaeche = container.querySelector('div[style*="background-color"]');
		expect(flaeche).toBeTruthy();
		// jsdom normalisiert Hex zu rgb() — #101410 = rgb(16, 20, 16)
		expect(flaeche?.getAttribute('style')).toContain('rgb(16, 20, 16)');
	});

	it('zeigt das echte Logo statt des Rahmens, sobald eines hinterlegt ist', () => {
		idStore.front.elements[0].content = 'data:image/png;base64,AAAA';

		const { queryByText, container } = render(Kartenseite, {
			props: {
				side: 'front',
				leser: SCHUELER_OHNE_FOTO,
				barcodeType: 'code39',
				platzhalter: true
			}
		});

		expect(queryByText('LOGO')).toBeNull();
		expect(container.querySelector('img[src="data:image/png;base64,AAAA"]')).toBeTruthy();
	});
});

describe('Kartenseite: Bild im Rahmen', () => {
	it('ein Bild ohne den Haken „Proportionale Skalierung“ füllt seinen Rahmen, die übrigen nicht', () => {
		idStore.front.elements[0].content = 'data:image/png;base64,AAAA';
		idStore.front.elements.push({
			...idStore.front.elements[0],
			id: 'band',
			type: 'image',
			content: 'data:image/png;base64,BBBB',
			proportional: false,
			stretch: true
		});

		const { container } = render(Kartenseite, {
			props: { side: 'front', leser: SCHUELER_OHNE_FOTO, barcodeType: 'code39' }
		});

		const klassen = (/** @type {string} */ ende) =>
			container.querySelector(`img[src$="${ende}"]`)?.classList;
		expect(klassen('AAAA')?.contains('object-contain')).toBe(true);
		expect(klassen('BBBB')?.contains('object-fill')).toBe(true);
	});
});

// Auf dem Papier war die Barcode-Höhe fest (8 mm, QR 11 mm),
// während die Leinwand das Bild ins Element skalierte. Wer das Element im Designer höher
// zog, sah es auf dem Bildschirm größer und auf dem Ausweis unverändert. Jetzt füllt das
// Bild das Element, und seine Pixelgröße kommt aus den Millimetern des Elements — für
// beide Renderer aus strichcodeBildOptionenFuerElement.
describe('Kartenseite: Strichcode folgt dem Element', () => {
	const barcodeElement = (/** @type {number} */ hoehe) => ({
		id: 'barcode',
		type: 'barcode',
		content: '',
		x: 28,
		y: 40,
		width: 30,
		height: hoehe,
		zIndex: 1,
		show: true
	});

	it('fordert das Bild in der Größe des Elements an, nicht in festen Pixeln', () => {
		idStore.front.elements = [barcodeElement(20)];
		const { container } = render(Kartenseite, {
			props: { side: 'front', leser: SCHUELER_OHNE_FOTO, barcodeType: 'code39' }
		});
		const img = /** @type {HTMLImageElement} */ (container.querySelector('img[alt="Barcode"]'));
		const erwartet = strichcodeBildOptionenFuerElement(barcodeElement(20), 'code39');
		expect(img.getAttribute('src')).toContain(`width=${erwartet.width}&height=${erwartet.height}`);
	});

	it('gibt dem Bild keine feste Höhe mehr — es füllt das Element', () => {
		idStore.front.elements = [barcodeElement(20)];
		const { container } = render(Kartenseite, {
			props: { side: 'front', leser: SCHUELER_OHNE_FOTO, barcodeType: 'code39' }
		});
		const img = /** @type {HTMLImageElement} */ (container.querySelector('img[alt="Barcode"]'));
		expect(img.className).not.toMatch(/h-\[\d+mm\]/);
		expect(img.className).toContain('max-h-full');
	});
});

// Ein Bild, das nicht lud, gilt nur für seine Adresse: Nach einem neuen Foto und beim nächsten Leser muss es
// auf dem Ausweis stehen, obwohl die Akte dieselbe Karte weiterzeichnet.
describe('Kartenseite: Passbild nach einem Ladefehler', () => {
	/** @param {string} foto_url @param {number} timestamp */
	const props = (foto_url, timestamp) => ({
		side: /** @type {const} */ ('front'),
		barcodeType: /** @type {const} */ ('code39'),
		leser: { ...SCHUELER_OHNE_FOTO, foto_url },
		timestamp
	});
	/** @param {any} screen */
	const bild = (screen) => screen.container.querySelector('img[alt="Passbild"]');

	it('zeigt das neue Foto und das des nächsten Lesers', async () => {
		const screen = render(Kartenseite, { props: props('/api/schueler/1/photo', 1) });
		expect(bild(screen)?.getAttribute('src')).toBe('/api/schueler/1/photo?t=1');
		await fireEvent.error(bild(screen));
		expect(bild(screen)).toBeNull();

		await screen.rerender(props('/api/schueler/1/photo', 2));
		expect(bild(screen)?.getAttribute('src')).toBe('/api/schueler/1/photo?t=2');
		expect(bild(screen)?.style.display).not.toBe('none');
		await fireEvent.error(bild(screen));

		await screen.rerender(props('/api/schueler/2/photo', 2));
		expect(bild(screen)?.getAttribute('src')).toBe('/api/schueler/2/photo?t=2');
		expect(bild(screen)?.style.display).not.toBe('none');
	});

	it('zeigt auch auf dem Testdruck nach einem Ladefehler keinen Rahmen', async () => {
		const screen = render(Kartenseite, {
			props: { ...props('/api/schueler/1/photo', 1), platzhalter: true }
		});
		await fireEvent.error(bild(screen));
		expect(bild(screen)).toBeNull();
		expect(screen.queryByText('PASSBILD')).toBeNull();
	});
});
