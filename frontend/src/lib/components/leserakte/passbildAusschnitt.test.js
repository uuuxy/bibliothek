import { describe, it, expect, vi, afterEach } from 'vitest';
import {
	passbildAusschnitt,
	PASSBILD_BILDFORM,
	verschiebeRahmen,
	zieheEcke,
	inBildpunkten,
	schneideAus
} from './passbildAusschnitt.js';

describe('passbildAusschnitt', () => {
	it('nimmt aus einem breiten Kamerabild die volle Höhe und die Mitte', () => {
		expect(passbildAusschnitt(1280, 720)).toEqual({ x: 352, y: 0, breite: 576, hoehe: 720 });
		expect(passbildAusschnitt(1920, 1080)).toEqual({ x: 528, y: 0, breite: 864, hoehe: 1080 });
		expect(passbildAusschnitt(640, 480)).toEqual({ x: 128, y: 0, breite: 384, hoehe: 480 });
	});

	// Eine hochkant gehaltene Kamera liefert ein Bild, das schmaler ist als das Passbild. Der
	// Ausschnitt darf dann nicht breiter sein als das Bild, sonst stünde ein schwarzer Rand im Foto.
	it('nimmt aus einem schmalen Kamerabild die volle Breite und die Mitte', () => {
		expect(passbildAusschnitt(720, 1280)).toEqual({ x: 0, y: 190, breite: 720, hoehe: 900 });
	});

	it('nimmt ein Bild, das schon die Form hat, ganz', () => {
		expect(passbildAusschnitt(640, 800)).toEqual({ x: 0, y: 0, breite: 640, hoehe: 800 });
	});

	it('liefert für jede Kamera die Form 4:5 innerhalb des Bilds', () => {
		for (const [b, h] of [
			[1280, 720],
			[640, 480],
			[720, 1280],
			[1000, 1000],
			[333, 777]
		]) {
			const a = passbildAusschnitt(b, h);
			expect(Math.abs(a.breite / a.hoehe - PASSBILD_BILDFORM)).toBeLessThan(0.002);
			expect(a.x >= 0 && a.y >= 0 && a.x + a.breite <= b && a.y + a.hoehe <= h).toBe(true);
		}
	});
});

// Der Rahmen im Zuschnitt (PassbildZuschnitt), in Bildpunkten einer Kamera mit 1920 × 1080.
const BILD = { breite: 1920, hoehe: 1080 };
const MITTE = passbildAusschnitt(1920, 1080);

describe('verschiebeRahmen', () => {
	it('verschiebt und hält an jedem Rand an', () => {
		expect(verschiebeRahmen(MITTE, -100, 0, BILD)).toEqual({ ...MITTE, x: 428 });
		expect(verschiebeRahmen(MITTE, -9999, 0, BILD)).toEqual({ ...MITTE, x: 0 });
		expect(verschiebeRahmen(MITTE, 9999, 0, BILD)).toEqual({ ...MITTE, x: 1056 });
		const klein = { x: 100, y: 100, breite: 400, hoehe: 500 };
		expect(verschiebeRahmen(klein, 0, -9999, BILD)).toEqual({ ...klein, y: 0 });
		expect(verschiebeRahmen(klein, 0, 9999, BILD)).toEqual({ ...klein, y: 580 });
	});
});

describe('zieheEcke', () => {
	// Ein Zug genau entlang der Diagonale: Die Ecke liegt danach unter dem Zeiger.
	it('folgt dem Zeiger entlang der Diagonale, die gegenüberliegende Ecke steht', () => {
		expect(zieheEcke('nw', MITTE, 80, 100, BILD)).toEqual({
			x: 608,
			y: 100,
			breite: 784,
			hoehe: 980
		});
		expect(zieheEcke('se', MITTE, -80, -100, BILD)).toEqual({
			x: 528,
			y: 0,
			breite: 784,
			hoehe: 980
		});
	});

	it('folgt auch einem Zug nur nach oben, in der Form 4:5', () => {
		const neu = zieheEcke('se', MITTE, 0, -164, BILD);
		expect(neu).toEqual({ x: 528, y: 0, breite: 784, hoehe: 980 });
	});

	it('wächst nicht über den Bildrand, schrumpft nicht unter ein Viertel', () => {
		expect(zieheEcke('se', MITTE, 500, 500, BILD)).toEqual(MITTE);
		const klein = zieheEcke('ne', MITTE, -5000, 5000, BILD);
		expect(klein).toEqual({ x: 528, y: 810, breite: 216, hoehe: 270 });
	});
});

describe('inBildpunkten', () => {
	it('rundet auf ganze Bildpunkte und bleibt im Bild', () => {
		const r = { x: 1056.5, y: 0.4, breite: 864.4, hoehe: 1080.4 };
		expect(inBildpunkten(r, BILD)).toEqual({ x: 1056, y: 0, breite: 864, hoehe: 1080 });
		expect(inBildpunkten(MITTE, BILD)).toEqual(MITTE);
	});
});

describe('schneideAus', () => {
	afterEach(() => vi.restoreAllMocks());

	it('zeichnet genau den Rahmen auf eine Fläche seiner Größe', () => {
		const ctx = { drawImage: vi.fn() };
		vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(/** @type {any} */ (ctx));
		const toDataURL = vi
			.spyOn(HTMLCanvasElement.prototype, 'toDataURL')
			.mockReturnValue('data:image/jpeg;base64,QQ==');
		const leinwand = document.createElement('canvas');
		const r = { x: 600, y: 100, breite: 400, hoehe: 500 };
		expect(schneideAus(leinwand, r)).toBe('data:image/jpeg;base64,QQ==');
		expect(ctx.drawImage).toHaveBeenCalledWith(leinwand, 600, 100, 400, 500, 0, 0, 400, 500);
		const aus = /** @type {HTMLCanvasElement} */ (toDataURL.mock.contexts[0]);
		expect([aus.width, aus.height]).toEqual([400, 500]);
		expect(toDataURL).toHaveBeenCalledWith('image/jpeg', 0.95);
	});
});
