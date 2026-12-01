import { describe, it, expect } from 'vitest';
import { berechneLage } from './streckenLage.js';
import strecken from './strecken.json';

const bild = { b: 1180, h: 660 };
const zettel = { breite: 120, hoehe: 32 };
/** @param {Partial<import('./streckenLage.js').Stelle>} s */
const stelle = (s) => ({ x: 40, y: 40, b: 20, h: 10, rund: 4, blick: 50, ...s });
const breit = { breite: 1180, hoehe: 660 };

describe('Klickstrecke: Bild und Zettel', () => {
	it('zeigt im breiten Fenster das ganze Bild, den Zettel mittig unter der Stelle', () => {
		const l = berechneLage(breit, bild, stelle({}), zettel, 'unten');
		expect([l.breite, l.x, l.y]).toEqual([1180, 0, 0]);
		expect(l.zettel).toEqual({ x: 590 - 60, y: 330 + 24, seite: 'unten', spitze: 60 });
	});

	it('zeigt im schmalen Fenster einen Ausschnitt mit der Stelle in der Mitte', () => {
		const rahmen = { breite: 360, hoehe: (360 * 660) / 1180 };
		const l = berechneLage(rahmen, bild, stelle({}), zettel, 'unten');
		expect([l.breite, l.x]).toEqual([900, 180 - 450]);
	});

	it('schiebt den Ausschnitt nie über den Rand des Bilds hinaus', () => {
		const rahmen = { breite: 360, hoehe: 200 };
		expect(berechneLage(rahmen, bild, stelle({ blick: 1 }), zettel, 'unten').x).toBe(0);
		expect(berechneLage(rahmen, bild, stelle({ blick: 99 }), zettel, 'unten').x).toBe(360 - 900);
	});

	it('setzt den Zettel auf die andere Seite, wenn auf der gewünschten kein Platz ist', () => {
		expect(berechneLage(breit, bild, stelle({ y: 92, h: 8 }), zettel, 'unten').zettel?.seite).toBe(
			'oben'
		);
		expect(berechneLage(breit, bild, stelle({ y: 0, h: 5 }), zettel, 'oben').zettel?.seite).toBe(
			'unten'
		);
	});

	it('zeigt ohne Stelle das ganze Bild ohne Zettel', () => {
		expect(berechneLage({ breite: 360, hoehe: 200 }, bild, undefined, zettel, 'unten')).toEqual({
			breite: 360,
			x: 0,
			y: 0,
			zettel: null
		});
	});

	it('hält jeden Zettel jeder Strecke in jeder Breite im Bild', () => {
		let geprueft = 0;
		for (const s of Object.values(strecken)) {
			for (const breite of [320, 360, 560, 700, 900, 1180]) {
				const rahmen = { breite, hoehe: (breite * s.h) / s.b };
				for (const [, , wo, , seite] of /** @type {any[][]} */ (s.staende)) {
					const st = /** @type {Record<string, any>} */ (s.stellen)[wo];
					if (!st) continue;
					const { zettel: z } = berechneLage(rahmen, s, st, zettel, seite);
					expect(z?.x).toBeGreaterThanOrEqual(0);
					expect((z?.x ?? 0) + zettel.breite).toBeLessThanOrEqual(breite);
					expect(z?.y).toBeGreaterThanOrEqual(0);
					expect((z?.y ?? 0) + zettel.hoehe).toBeLessThanOrEqual(rahmen.hoehe);
					geprueft++;
				}
			}
		}
		expect(geprueft).toBeGreaterThan(300);
	});
});
