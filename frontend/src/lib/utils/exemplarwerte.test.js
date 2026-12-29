import { describe, it, expect } from 'vitest';
import { gemeinsamerWert, wertAufteilung } from './exemplarwerte.js';

// Die Felder „Standort" und „Hinweis beim Scannen" der Titelmaske zeigen den Wert, den alle Exemplare im
// Bestand tragen, dieselbe Bedingung wie das Erbe eines neuen Exemplars. Tragen sie verschiedene, bleibt
// das Feld leer, und der Text darunter nennt die Aufteilung.
describe('gemeinsamerWert und wertAufteilung', () => {
	/** @param {number} anzahl */
	const schrank = (anzahl) => ({ standort: 'Lehrerschrank', anzahl });

	it('alle am selben Ort: das Feld nennt ihn, kein Text darunter', () => {
		expect(gemeinsamerWert([schrank(4)], 4, 'standort')).toBe('Lehrerschrank');
		expect(wertAufteilung([schrank(4)], 4, 'standort')).toBe('');
	});

	it('eines ohne Standort: Feld leer, der Text zählt es mit', () => {
		expect(gemeinsamerWert([schrank(3)], 4, 'standort')).toBe('');
		expect(wertAufteilung([schrank(3)], '4', 'standort')).toBe(
			'Verschieden: Lehrerschrank: 3\u00a0Exemplare · ohne Standort: 1\u00a0Exemplar. Ein Eintrag gilt für alle Exemplare.'
		);
	});

	it('zwei Orte: der häufigste zuerst, ohne Zeile für „ohne Standort“', () => {
		const zwei = [schrank(1), { standort: 'DAZ', anzahl: 2 }];
		expect(gemeinsamerWert(zwei, 3, 'standort')).toBe('');
		expect(wertAufteilung(zwei, 3, 'standort')).toBe(
			'Verschieden: DAZ: 2\u00a0Exemplare · Lehrerschrank: 1\u00a0Exemplar. Ein Eintrag gilt für alle Exemplare.'
		);
	});

	it('der Hinweis folgt derselben Regel, mit seinem eigenen Wort', () => {
		const cd = [{ hinweis: '1 CD', anzahl: 2 }];
		expect(gemeinsamerWert(cd, 2, 'hinweis')).toBe('1 CD');
		expect(gemeinsamerWert(cd, 5, 'hinweis')).toBe('');
		expect(wertAufteilung(cd, 5, 'hinweis')).toBe(
			'Verschieden: 1 CD: 2\u00a0Exemplare · ohne Hinweis: 3\u00a0Exemplare. Ein Eintrag gilt für alle Exemplare.'
		);
	});

	it('kein Wert oder kein Bestand: Feld leer, kein Text', () => {
		/** @type {[import('./exemplarwerte.js').ExemplarwertZahl[] | undefined, number | undefined][]} */
		const faelle = [
			[[], 4],
			[undefined, 4],
			[[], 0],
			[undefined, undefined]
		];
		for (const [werte, bestand] of faelle) {
			expect(gemeinsamerWert(werte, bestand, 'standort')).toBe('');
			expect(wertAufteilung(werte, bestand, 'standort')).toBe('');
		}
	});
});
