import { describe, it, expect } from 'vitest';
import { signaturenDerExemplare, signaturenDesBuchs } from './exemplarSignaturen.js';

// Wo die Exemplare eines Buchs stehen: aus den Karten der Buchakte und aus den Zahlen der Listen
// kommt dieselbe Reihenfolge.
describe('signaturenDerExemplare', () => {
	it('zählt die Exemplare im Bestand, ohne eigene Signatur unter der des Titels', () => {
		const exemplare = [
			{ im_bestand: true },
			{ im_bestand: true, signatur: 'KS 11 / Fri' },
			{ im_bestand: true, signatur: 'KS 11 / Fri' },
			{ im_bestand: false, signatur: 'Alt / Fri' }
		];
		expect(signaturenDerExemplare(exemplare, 'Pa / Fri')).toEqual([
			{ signatur: 'KS 11 / Fri', anzahl: 2 },
			{ signatur: 'Pa / Fri', anzahl: 1 }
		]);
	});
});

describe('signaturenDesBuchs', () => {
	const ks = (/** @type {number} */ gesamt) => [{ signatur: 'KS 11 / Fri', gesamt }];

	it('nennt die häufigste zuerst, bei gleicher Zahl nach dem Alphabet', () => {
		const pa = { signatur: 'Pa / Fri', gesamt: 30 };
		expect(signaturenDesBuchs([pa])).toEqual(['Pa / Fri']);
		expect(signaturenDesBuchs([{ ...pa, signaturen: ks(5) }])).toEqual(['Pa / Fri', 'KS 11 / Fri']);
		expect(signaturenDesBuchs([{ ...pa, signaturen: ks(25) }])).toEqual([
			'KS 11 / Fri',
			'Pa / Fri'
		]);
		expect(signaturenDesBuchs([{ ...pa, signaturen: ks(15) }])).toEqual([
			'KS 11 / Fri',
			'Pa / Fri'
		]);
	});

	it('lässt die Signatur des Titels weg, wenn kein Exemplar mehr darunter steht', () => {
		expect(signaturenDesBuchs([{ signatur: 'Pa / Fri', gesamt: 5, signaturen: ks(5) }])).toEqual([
			'KS 11 / Fri'
		]);
	});

	it('zählt über alle Auflagen des Buchs', () => {
		expect(
			signaturenDesBuchs([
				{ signatur: 'LMF Deu 7 / Bie', gesamt: 4 },
				{ signatur: 'LMF Deu 7 / Bie', gesamt: 42, signaturen: ks(30) }
			])
		).toEqual(['KS 11 / Fri', 'LMF Deu 7 / Bie']);
	});

	it('nimmt ohne Exemplar im Bestand die Signatur des Titels, ohne Signatur nichts', () => {
		expect(signaturenDesBuchs([{ gesamt: 0 }, { signatur: 'Pa / Fri', gesamt: 0 }])).toEqual([
			'Pa / Fri'
		]);
		expect(signaturenDesBuchs([{ signatur: '', gesamt: 3 }])).toEqual([]);
	});
});
