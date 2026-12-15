import { describe, it, expect } from 'vitest';
import { schadenGebuchtSatz } from './schadenGebuchtSatz.js';

// 0 € heißt keine Forderung (repository.SchadensAbfragen.Melde): Der Satz nach dem Melden sagt es,
// statt auf eine Forderung unter „Gebühren & Schäden“ zu verweisen, die es nicht gibt.
describe('schadenGebuchtSatz', () => {
	const buch = { ist_geraet: false };
	const geraet = { ist_geraet: true };

	it('nennt beim Buch die Forderung nur mit Betrag', () => {
		expect(schadenGebuchtSatz(buch, 'nicht_zurueckgegeben', 12.5)).toContain(
			'Die Forderung steht unter „Gebühren & Schäden“'
		);
		expect(schadenGebuchtSatz(buch, 'nicht_zurueckgegeben', 0)).toBe(
			'Verlust oder Schaden gebucht, das Exemplar ist ausgesondert. Mit 0 € entsteht keine Forderung.'
		);
	});

	it('nennt beim Gerät den Zustand und bei 0 € keine Forderung', () => {
		expect(schadenGebuchtSatz(geraet, 'nicht_zurueckgegeben', 0)).toBe(
			'Verlust oder Schaden gebucht, das Gerät steht in der Geräteverwaltung als verloren. Mit 0 € entsteht keine Forderung.'
		);
		expect(schadenGebuchtSatz(geraet, 'beschaedigt', 0)).toContain('als defekt. Mit 0 €');
		expect(schadenGebuchtSatz(geraet, 'beschaedigt', 40)).toContain('Die Forderung steht unter');
	});

	it('bleibt beim Kollegium bei seinem Satz, auch mit 0 €', () => {
		expect(
			schadenGebuchtSatz({ ...buch, ohneForderung: true }, 'nicht_zurueckgegeben', 0)
		).toContain('Eine Forderung entsteht bei einem Kollegen nicht');
	});
});
