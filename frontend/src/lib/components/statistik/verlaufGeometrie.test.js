import { describe, it, expect } from 'vitest';
import { einblendungLinks, verlaufGeometrie } from './verlaufGeometrie.js';

// Die Einblendung steht mittig über dem Monat; am Rand rückt sie nach innen, damit sie ganz in
// der Fläche bleibt. Mittig über dem letzten Monat ragte sie rechts hinaus.
describe('einblendungLinks', () => {
	it('steht mittig über einem Monat in der Mitte', () => {
		expect(einblendungLinks(300, 100, 600)).toBe(250);
	});

	it('rückt am rechten Rand nach innen', () => {
		expect(einblendungLinks(590, 160, 600)).toBe(440);
	});

	it('rückt am linken Rand nach innen', () => {
		expect(einblendungLinks(20, 160, 600)).toBe(0);
	});
});

// Am Handy ist ein Monat 15 px breit und sein Name 20: Stünden alle zwölf da, lägen sie übereinander.
describe('Monatsnamen', () => {
	const monate = Array.from({ length: 12 }, (_, i) => ({
		monat: `2026-${String(i + 1).padStart(2, '0')}`,
		ausleihen: 3,
		rueckgaben: 2,
		ausleihen_vorjahr: 1
	}));
	/** @param {number} breite */
	const benannt = (breite) => verlaufGeometrie(monate, breite, 160).groups.filter((g) => g.mitName);

	it('stehen an jedem Monat, wenn Platz ist', () => {
		expect(benannt(600)).toHaveLength(12);
	});

	it.each([230, 180])('halten in %i px Breite Abstand, und der jüngste steht da', (breite) => {
		const namen = benannt(breite);
		expect(namen.at(-1)?.monat).toBe('2026-12');
		expect(namen.length).toBeGreaterThan(2);
		for (let i = 1; i < namen.length; i++)
			expect(namen[i].cx - namen[i - 1].cx).toBeGreaterThanOrEqual(26);
	});
});
