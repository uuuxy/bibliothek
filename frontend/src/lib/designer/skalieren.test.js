import { describe, it, expect } from 'vitest';
import { skaliere } from './skalieren.js';

// Jeder Griff zieht seine Ecke; die gegenüberliegende bleibt stehen.
const START = { x: 10, y: 10, width: 20, height: 10 };

/** @param {{ x: number, y: number, width: number, height: number }} m */
const ecken = (m) => ({
	nw: [m.x, m.y],
	ne: [m.x + m.width, m.y],
	sw: [m.x, m.y + m.height],
	se: [m.x + m.width, m.y + m.height]
});
const GEGENUEBER = /** @type {const} */ ({ nw: 'se', ne: 'sw', sw: 'ne', se: 'nw' });

describe('skaliere: die gegenüberliegende Ecke bleibt stehen', () => {
	it.each(/** @type {const} */ (['nw', 'ne', 'sw', 'se']))('frei, Griff %s', (ecke) => {
		const neu = skaliere(ecke, START, ecke.endsWith('e') ? 4 : -4, ecke.startsWith('s') ? 2 : -2);
		expect([neu.width, neu.height]).toEqual([24, 12]);
		expect(ecken(neu)[GEGENUEBER[ecke]]).toEqual(ecken(START)[GEGENUEBER[ecke]]);
	});

	it.each(/** @type {const} */ (['nw', 'ne', 'sw', 'se']))(
		'proportional, Griff %s: die Höhe folgt der Breite',
		(ecke) => {
			const neu = skaliere(ecke, { ...START, proportional: true }, ecke.endsWith('e') ? 4 : -4, 7);
			expect([neu.width, neu.height]).toEqual([24, 12]);
			expect(ecken(neu)[GEGENUEBER[ecke]]).toEqual(ecken(START)[GEGENUEBER[ecke]]);
		}
	);

	it('höchstens bis 5 mm Breite und 3 mm Höhe', () => {
		expect(skaliere('se', START, -30, -30)).toEqual({ x: 10, y: 10, width: 5, height: 3 });
	});

	// Ein hohes, schmales Bild ist schon schmaler als das Mindestmaß. Auf 5 mm gezogen wüchse es bei
	// 12-facher Höhe sofort bis zum Kartenrand.
	it('ein Element unter dem Mindestmaß springt nicht darauf', () => {
		const schmal = { x: 20, y: 10, width: 1, height: 12, proportional: true };
		const karte = { breite: 85.6, hoehe: 53.98, mindestBreite: 5 };
		expect(skaliere('se', schmal, 0.5, 0, karte)).toMatchObject({ width: 1.5, height: 18 });
		expect(skaliere('se', schmal, -0.5, 0, karte)).toMatchObject({ width: 1, height: 12 });
		expect(skaliere('se', { ...START, width: 2, height: 1 }, 1, 0.5)).toMatchObject({
			width: 3,
			height: 1.5
		});
	});

	it('links und oben nicht über den Kartenrand hinaus', () => {
		expect(skaliere('nw', START, -40, -40)).toMatchObject({ x: 0, y: 0 });
	});
});

// Der Rahmen des Passbilds: Die Fläche ist das Kamerabild, die Ecke hält an seinem Rand an, und die
// Form bleibt. Hier 100 × 50, der Rahmen hat die Form 4:5.
describe('skaliere mit Rand', () => {
	const RAND = { breite: 100, hoehe: 50, mindestBreite: 8 };
	const RAHMEN = { x: 60, y: 10, width: 20, height: 25, proportional: true };

	it.each(
		/** @type {const} */ ([
			['nw', { x: 52, y: 0, width: 28, height: 35 }],
			['ne', { x: 60, y: 0, width: 28, height: 35 }],
			['sw', { x: 48, y: 10, width: 32, height: 40 }],
			['se', { x: 60, y: 10, width: 32, height: 40 }]
		])
	)('Griff %s wächst bis zum Rand, die gegenüberliegende Ecke steht', (ecke, erwartet) => {
		const neu = skaliere(ecke, RAHMEN, ecke.endsWith('e') ? 500 : -500, 0, RAND);
		expect(neu).toEqual(erwartet);
		expect(ecken(neu)[GEGENUEBER[ecke]]).toEqual(ecken(RAHMEN)[GEGENUEBER[ecke]]);
	});

	it('schrumpft bis zur Mindestbreite, nicht bis 5', () => {
		expect(skaliere('se', RAHMEN, -500, 0, RAND)).toEqual({ x: 60, y: 10, width: 8, height: 10 });
	});
});
