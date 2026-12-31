import { describe, it, expect } from 'vitest';
import { gruppiereTreffer } from './trefferGruppen.js';

// Was in der Trefferliste der Theke wo steht. Den Weg vom Tippen bis zum Buchen prüft
// omniboxUnbekannteNummer.test.js.
const LESER = [
	{ id: 'l-1', barcode_id: 'A-119840' },
	{ id: 'l-2', barcode_id: 'A-219841' }
];
const TITEL = [{ id: 't-1' }];
const EXEMPLAR = [{ id: 'e-1', barcode: '1984000012340' }];

/** @param {Partial<import('./trefferGruppen.js').SuchTreffer>} treffer */
const plaetze = (treffer) =>
	gruppiereTreffer({ students: [], books: [], ...treffer }).map(({ art, ab }) => `${art} ab ${ab}`);

describe('gruppiereTreffer', () => {
	it('stellt das Buch mit der getippten Nummer vor Leser und Titel', () => {
		expect(plaetze({ text: '1984', students: LESER, books: TITEL, exemplare: EXEMPLAR })).toEqual([
			'exemplar ab 0',
			'leser ab 1',
			'titel ab 3'
		]);
	});

	it('stellt den Leser voran, dessen ganze Ausweisnummer getippt ist', () => {
		const mia = { id: 'l-3', barcode_id: 'A-1984' };
		expect(plaetze({ text: '1984', students: [mia], books: TITEL, exemplare: EXEMPLAR })).toEqual([
			'leser ab 0',
			'exemplar ab 1',
			'titel ab 2'
		]);
	});

	it('lässt leere Gruppen weg und kommt ohne Exemplare aus', () => {
		expect(plaetze({ text: 'Muster', students: LESER, books: TITEL })).toEqual([
			'leser ab 0',
			'titel ab 2'
		]);
		expect(plaetze({ text: 'Momo', books: TITEL })).toEqual(['titel ab 0']);
		expect(plaetze({})).toEqual([]);
	});

	it('nennt die Gesamtzahl des Servers, sonst die der Zeilen', () => {
		const gesamt = gruppiereTreffer({
			students: LESER,
			books: TITEL,
			exemplare: EXEMPLAR,
			studentsTotal: 37
		}).map((gruppe) => gruppe.gesamt);
		expect(gesamt).toEqual([1, 37, 1]);
	});
});
