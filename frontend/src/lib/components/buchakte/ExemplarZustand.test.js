import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import ExemplarZustand from './ExemplarZustand.svelte';

/** @param {Record<string, any>} ex */
const text = (ex) =>
	render(ExemplarZustand, { ex }).container.textContent?.replace(/\s+/g, ' ').trim() ?? '';

// Die Karte nennt eine Signatur nur, wenn das Exemplar eine eigene trägt: Die des Titels steht im
// Kopf der Akte, an dreißig Karten wäre sie dreißigmal dasselbe.
describe('Exemplarkarte: eigene Signatur', () => {
	it('nennt die eigene Signatur vor dem Standort', () => {
		expect(text({ signatur: 'KS 11 / Fri', standort: 'Lehrerschrank' })).toBe(
			'Signatur: KS 11 / Fri Standort: Lehrerschrank'
		);
	});

	it('nennt ohne eigene keine Signatur', () => {
		expect(text({ standort: 'Lehrerschrank' })).not.toContain('Signatur');
	});
});
