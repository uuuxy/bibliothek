import { describe, it, expect, beforeEach, vi } from 'vitest';
import { tick } from 'svelte';
import { render } from '@testing-library/svelte';
import CanvasFlaeche from './CanvasFlaeche.svelte';
import { idStore, resetDesign } from './idDesignerStore.svelte.js';
import { KARTE_BREITE_MM, KARTE_HOEHE_MM, SICHERHEITSRAND_MM } from './kartenRand.js';

// Die Leinwand zeigt den sicheren Rand als gestrichelte Linie über den Elementen. Sie fängt
// keinen Zeiger ab: Ein Element unter ihr lässt sich weiter greifen und bis an den Rand ziehen.
const LESER = { id: 's-1', vorname: 'Max', nachname: 'Mustermann', barcode_id: 'DEMO-S-001' };

describe('CanvasFlaeche: der sichere Rand', () => {
	beforeEach(() => resetDesign());

	it.each(/** @type {('front' | 'back')[]} */ (['front', 'back']))(
		'zeigt die Linie auf der Seite %s',
		(side) => {
			const { container } = render(CanvasFlaeche, {
				props: {
					side,
					gewaehlteKennung: null,
					onSelect: () => {},
					leser: LESER,
					zoom: 100,
					barcodeType: 'code39'
				}
			});
			const linie = container.querySelector('[data-sicherheitsrand]');
			expect(linie, 'Die gestrichelte Linie fehlt.').not.toBeNull();
			expect(linie?.getAttribute('style')).toContain(`inset: ${SICHERHEITSRAND_MM}mm`);
			expect(linie?.classList.contains('border-dashed')).toBe(true);
			expect(linie?.classList.contains('pointer-events-none')).toBe(true);
			expect(linie?.getAttribute('aria-hidden')).toBe('true');
		}
	);
});

// Die vier Griffe ziehen je ihre Ecke; die gegenüberliegende bleibt stehen.
describe('CanvasFlaeche: Größe ändern', () => {
	beforeEach(() => resetDesign());

	it('der Griff unten rechts vergrößert, ohne das Element zu verschieben', async () => {
		const element = idStore.front.elements.find((e) => e.type === 'text' || e.id === 'header');
		const el = /** @type {any} */ (element);
		el.proportional = false;
		const { x, y, width, height } = el;
		const { container } = render(CanvasFlaeche, {
			props: {
				side: 'front',
				gewaehlteKennung: el.id,
				onSelect: () => {},
				leser: LESER,
				zoom: 100,
				barcodeType: 'code39'
			}
		});
		// 856 Pixel Breite: 10 Pixel sind 1 mm.
		vi.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, top: 0, width: 856, height: 540 })
		);
		const griff = /** @type {HTMLElement} */ (container.querySelector('.cursor-se-resize'));

		griff.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 0, clientY: 0 }));
		window.dispatchEvent(new MouseEvent('pointermove', { clientX: 40, clientY: 40 }));

		expect(el.width).toBeCloseTo(width + 4);
		expect(el.height).toBeCloseTo(height + 4);
		expect([el.x, el.y]).toEqual([x, y]);
		window.dispatchEvent(new MouseEvent('pointerup'));
		vi.restoreAllMocks();
	});
});

// Nah an der Linie rastet die Kante ein, und die Linie wird Primary; weiter gezogen läuft das
// Element frei über die Linie, sie wird Error, und der Satz darunter sagt warum.
describe('CanvasFlaeche: Einrasten an der Linie', () => {
	beforeEach(() => resetDesign());

	/** @param {any} el  das einzige Element der Vorderseite */
	function zeichne(el) {
		idStore.front.elements = [el];
		const ansicht = render(CanvasFlaeche, {
			props: {
				side: 'front',
				gewaehlteKennung: el.id,
				onSelect: () => {},
				leser: LESER,
				zoom: 100,
				barcodeType: 'code39'
			}
		});
		// 856 Pixel Breite: 10 Pixel sind 1 mm.
		vi.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, top: 0, width: 856, height: 540 })
		);
		const griff = /** @type {HTMLElement} */ (
			ansicht.container.querySelector('[data-ausweis-vorschau] [role="presentation"]')
		);
		griff.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 0, clientY: 0 }));
		return ansicht;
	}
	const linie = (/** @type {HTMLElement} */ c) =>
		/** @type {HTMLElement} */ (c.querySelector('[data-sicherheitsrand]'));
	// Die vier Werte von inset in der Reihenfolge oben, rechts, unten, links, gleich in welcher
	// Kurzform der Stil sie schreibt: Gleiche Werte rechts und links dürfen zu drei Werten werden.
	const inset = (/** @type {HTMLElement} */ c) => {
		const werte = /inset:\s*([^;]+)/.exec(linie(c).getAttribute('style') ?? '')?.[1];
		const [oben, rechts = oben, unten = oben, links = rechts] = werte?.trim().split(/\s+/) ?? [];
		return [oben, rechts, unten, links];
	};
	/** @param {number} x  Zeigerweg in Pixeln */
	const ziehe = async (x) => {
		window.dispatchEvent(new MouseEvent('pointermove', { clientX: x, clientY: 0 }));
		await tick();
	};

	it('die linke Kante rastet ein, weiter gezogen läuft sie über die Linie', async () => {
		const el = { id: 't', type: 'text', content: 'A', x: 10, y: 20, width: 20, height: 5 };
		const { container, getByText } = zeichne({ ...el, zIndex: 1, show: true, style: {} });
		const gezeichnet = /** @type {any} */ (idStore.front.elements[0]);

		await ziehe(-64); // 3,6 mm: 0,6 mm vor der Linie
		expect(gezeichnet.x).toBe(3);
		expect(linie(container).className).toContain('border-primary border-2');

		await ziehe(-85); // 1,5 mm: über die Linie hinaus
		expect(gezeichnet.x).toBe(1.5);
		expect(linie(container).className).toContain('border-error border-2');
		getByText(/Rot: Ein Element steht zu nah am Rand/);

		window.dispatchEvent(new MouseEvent('pointerup'));
		await tick();
		expect(linie(container).className).toContain('border-error border');
		expect(linie(container).className).not.toContain('border-2');
		vi.restoreAllMocks();
	});

	it('eine Farbfläche rastet nicht ein und darf in den Randstreifen', async () => {
		const el = { id: 'f', type: 'box', content: '', x: 10, y: 20, width: 20, height: 5 };
		const { container } = zeichne({ ...el, zIndex: 0, show: true, style: { color: '#dbe3ea' } });
		await ziehe(-65);
		expect(/** @type {any} */ (idStore.front.elements[0]).x).toBe(3.5);
		await ziehe(-100);
		expect(linie(container).className).toContain('border-outline border');
		window.dispatchEvent(new MouseEvent('pointerup'));
		vi.restoreAllMocks();
	});

	it('beim Ziehen des Strichcodes zeigt die Linie die Grenze seiner Striche', async () => {
		const el = { id: 'b', type: 'barcode', content: '', x: 20, y: 20, width: 30, height: 11 };
		const { container } = zeichne({ ...el, zIndex: 1, show: true, proportional: true });
		await ziehe(-142); // 5,8 mm: 0,5 mm vor der Grenze der Striche
		expect(/** @type {any} */ (idStore.front.elements[0]).x).toBe(6.3);
		expect(inset(container)).toEqual(['6.3mm', '6.3mm', '3.3mm', '6.3mm']);
		window.dispatchEvent(new MouseEvent('pointerup'));
		await tick();
		expect(inset(container)).toEqual(['3mm', '3mm', '3mm', '3mm']);
		vi.restoreAllMocks();
	});
});

// Kein Element ragt über die Karte, auch nicht beim Ziehen an einer Ecke; die Gegenecke bleibt
// stehen. Ein Bild mit weiterem Rahmen liegt ab dem ersten Griff eng.
describe('CanvasFlaeche: die Karte als Grenze', () => {
	beforeEach(() => resetDesign());

	/** @param {any} el  das einzige Element der Vorderseite @param {string} wahl  was gegriffen wird */
	function greife(el, wahl) {
		idStore.front.elements = [el];
		const { container } = render(CanvasFlaeche, {
			props: {
				side: 'front',
				gewaehlteKennung: el.id,
				onSelect: () => {},
				leser: LESER,
				zoom: 100,
				barcodeType: 'code39'
			}
		});
		// 856 Pixel Breite: 10 Pixel sind 1 mm.
		vi.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, top: 0, width: 856, height: 540 })
		);
		const ziel = /** @type {HTMLElement} */ (container.querySelector(wahl));
		return { container, ziel, gezeichnet: /** @type {any} */ (idStore.front.elements[0]) };
	}
	const text = (/** @type {object} */ lage) => ({
		id: 't',
		type: 'text',
		content: 'A',
		zIndex: 1,
		show: true,
		style: {},
		proportional: false,
		...lage
	});
	/** @param {HTMLElement} ziel @param {number} weg  Pixel nach rechts und unten */
	const zieheAn = (ziel, weg) => {
		ziel.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 0, clientY: 0 }));
		window.dispatchEvent(new MouseEvent('pointermove', { clientX: weg, clientY: weg }));
		window.dispatchEvent(new MouseEvent('pointerup'));
	};

	it('die Ecke unten rechts hält am rechten und unteren Kartenrand an', () => {
		const { ziel, gezeichnet } = greife(
			text({ x: 70, y: 40, width: 10, height: 5 }),
			'.cursor-se-resize'
		);
		zieheAn(ziel, 200);
		expect(gezeichnet.width).toBeCloseTo(KARTE_BREITE_MM - 70);
		expect(gezeichnet.height).toBeCloseTo(KARTE_HOEHE_MM - 40);
		expect([gezeichnet.x, gezeichnet.y]).toEqual([70, 40]);
		vi.restoreAllMocks();
	});

	it('die Ecke oben links hält am linken und oberen Rand an, die Gegenecke bleibt', () => {
		const { ziel, gezeichnet } = greife(
			text({ x: 5, y: 4, width: 10, height: 5 }),
			'.cursor-nw-resize'
		);
		zieheAn(ziel, -200);
		expect(gezeichnet).toMatchObject({ x: 0, y: 0, width: 15, height: 9 });
		vi.restoreAllMocks();
	});

	it('ein Bild mit Rahmen 2:1 und Inhalt 4:1 liegt nach dem ersten Griff eng, an derselben Stelle', () => {
		const bild = { ...text({ x: 10, y: 10, width: 20, height: 10 }), type: 'image' };
		const { container, ziel, gezeichnet } = greife(
			{ ...bild, content: 'data:image/png;base64,AA==' },
			'[data-ausweis-vorschau] [role="presentation"]'
		);
		const img = /** @type {HTMLImageElement} */ (container.querySelector('img'));
		Object.defineProperty(img, 'naturalWidth', { value: 400 });
		Object.defineProperty(img, 'naturalHeight', { value: 100 });
		zieheAn(ziel, 0);
		expect(gezeichnet).toMatchObject({ x: 10, y: 12.5, width: 20, height: 5, proportional: true });
		expect(img.classList.contains('object-contain')).toBe(true);
		vi.restoreAllMocks();
	});

	it('ein Bild ohne Haken behält beim ersten Griff seinen Rahmen und füllt ihn', () => {
		const bild = { ...text({ x: 10, y: 10, width: 20, height: 10 }), type: 'image', stretch: true };
		const { container, ziel, gezeichnet } = greife(
			{ ...bild, content: 'data:image/png;base64,AA==' },
			'[data-ausweis-vorschau] [role="presentation"]'
		);
		const img = /** @type {HTMLImageElement} */ (container.querySelector('img'));
		Object.defineProperty(img, 'naturalWidth', { value: 400 });
		Object.defineProperty(img, 'naturalHeight', { value: 100 });
		zieheAn(ziel, 0);
		expect(gezeichnet).toMatchObject({ x: 10, y: 10, width: 20, height: 10, stretch: true });
		expect(img.classList.contains('object-fill')).toBe(true);
		vi.restoreAllMocks();
	});
});
