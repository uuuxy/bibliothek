import { describe, it, expect } from 'vitest';
import { berechneLage, RAND } from './streckenLage.js';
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
		expect(berechneLage(rahmen, bild, stelle({ x: 0, b: 2 }), zettel, 'unten').x).toBe(0);
		expect(berechneLage(rahmen, bild, stelle({ x: 98, b: 2 }), zettel, 'unten').x).toBe(360 - 900);
	});

	it('zeigt eine breite Stelle mittig, wenn sie in den Ausschnitt passt', () => {
		const rahmen = { breite: 608, hoehe: 340 };
		const l = berechneLage(rahmen, bild, stelle({ x: 20, b: 55, blick: 36 }), zettel, 'unten');
		expect([l.breite, l.x]).toEqual([900, 304 - 0.475 * 900]);
	});

	it('verkleinert das Bild, bis eine breitere Stelle samt Ring hineinpasst', () => {
		const rahmen = { breite: 608, hoehe: 340 };
		const l = berechneLage(rahmen, bild, stelle({ x: 14, b: 72, blick: 30 }), zettel, 'unten');
		expect(l.breite).toBe(800);
		expect(l.x + 0.14 * l.breite).toBeGreaterThanOrEqual(16);
		expect(l.x + 0.86 * l.breite).toBeLessThanOrEqual(608 - 16);
	});

	it('zeigt den Anfang einer Stelle, die auch im kleineren Bild nicht passt', () => {
		const rahmen = { breite: 608, hoehe: 340 };
		const l = berechneLage(rahmen, bild, stelle({ x: 2, b: 95, blick: 18 }), zettel, 'unten');
		expect([l.breite, l.x]).toEqual([900, 0]);
	});

	it('zeigt in jeder Strecke jede Stelle ganz, die in den Ausschnitt passen kann', () => {
		let geprueft = 0;
		for (const [name, s] of Object.entries(strecken)) {
			for (const breite of [360, 480, 608]) {
				const rahmen = { breite, hoehe: (breite * s.h) / s.b };
				for (const [, , wo, hier, seite] of /** @type {any[][]} */ (s.staende)) {
					const st = /** @type {Record<string, any>} */ (s.stellen)[wo];
					if (!st || (st.b / 100) * 720 > breite - 32) continue;
					const l = berechneLage(rahmen, s, st, zettel, seite);
					// Am Rand des Bilds selbst steht eine Stelle so nah am Rahmen wie im Bild.
					const rand = (/** @type {number} */ prozent) => Math.min(16, (prozent / 100) * l.breite);
					const links = l.x + (st.x / 100) * l.breite;
					const wer = `${name} · ${hier} · ${breite}`;
					expect(links, wer).toBeGreaterThanOrEqual(rand(st.x) - 0.01);
					expect(links + (st.b / 100) * l.breite, wer).toBeLessThanOrEqual(
						breite - rand(100 - st.x - st.b) + 0.01
					);
					geprueft++;
				}
			}
		}
		expect(geprueft).toBeGreaterThan(300);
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

	it('hält jeden Zettel jeder Strecke in jeder Breite im Bild, mit Abstand zum Rand', () => {
		let geprueft = 0;
		for (const s of Object.values(strecken)) {
			for (const breite of [320, 360, 560, 700, 900, 1180]) {
				const rahmen = { breite, hoehe: (breite * s.h) / s.b };
				for (const [, , wo, , seite] of /** @type {any[][]} */ (s.staende)) {
					const st = /** @type {Record<string, any>} */ (s.stellen)[wo];
					if (!st) continue;
					const { zettel: z } = berechneLage(rahmen, s, st, zettel, seite);
					expect(z?.x).toBeGreaterThanOrEqual(RAND);
					expect((z?.x ?? 0) + zettel.breite).toBeLessThanOrEqual(breite - RAND);
					expect(z?.y).toBeGreaterThanOrEqual(RAND);
					expect((z?.y ?? 0) + zettel.hoehe).toBeLessThanOrEqual(rahmen.hoehe - RAND);
					geprueft++;
				}
			}
		}
		expect(geprueft).toBeGreaterThan(300);
	});
});
