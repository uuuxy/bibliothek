import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import BuchakteKopf from './BuchakteKopf.svelte';

/** Ein Exemplar im Bestand, ohne eigene Signatur. @param {Record<string, any>} [felder] */
const exemplar = (felder = {}) => ({ im_bestand: true, ...felder });

/** @param {any[] | undefined} exemplare */
const kopf = (exemplare) =>
	render(BuchakteKopf, {
		titel: { id: 't-1', title: 'Andorra', isbn: '9780000000002', signatur: 'Pa / Fri' },
		exemplare
	}).container.textContent?.replace(/\s+/g, ' ') ?? '';

// Die Signatur ist der Platz im Regal. Ein Exemplar mit eigener steht woanders als der Titel sagt;
// gezählt wird wie beim Standort gegen den Bestand.
describe('Buchakte, Kopf: die Signatur', () => {
	it('nennt die des Titels, solange kein Exemplar eine eigene trägt', () => {
		const text = kopf([exemplar(), exemplar()]);
		expect(text).toContain('Pa / Fri');
		expect(text).not.toContain('Pa / Fri:');
	});

	it('nennt je Signatur die Exemplare, die häufigste zuerst', () => {
		expect(
			kopf([
				exemplar({ signatur: 'KS 11 / Fri' }),
				exemplar(),
				exemplar(),
				exemplar({ im_bestand: false, signatur: 'Keller' })
			])
		).toContain('Pa / Fri: 2 Exemplare · KS 11 / Fri: 1 Exemplar');
	});

	it('nennt nur die eigene, wenn alle Exemplare im Bestand sie tragen', () => {
		const text = kopf([
			exemplar({ signatur: 'KS 11 / Fri' }),
			exemplar({ signatur: 'KS 11 / Fri' }),
			exemplar({ im_bestand: false })
		]);
		expect(text).toContain('KS 11 / Fri');
		expect(text).not.toContain('Pa / Fri');
		expect(text).not.toContain('KS 11 / Fri:');
	});

	it('nennt ohne Exemplare die des Titels', () => {
		expect(kopf([])).toContain('Pa / Fri');
		expect(kopf(undefined)).toContain('Pa / Fri');
	});
});
