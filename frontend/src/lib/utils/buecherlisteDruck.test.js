import { describe, it, expect } from 'vitest';
import { baueBuecherliste } from './buecherlisteDruck.js';

const NAMEN = [
	{ signatur: 'Kri', name: 'Krimi', titel: 2, exemplare: 2 },
	{ signatur: 'Eng 3', name: 'Englische Lektüre', titel: 1, exemplare: 1 }
];
const buch = (/** @type {any} */ felder) => ({
	title: 'Titel',
	author: 'Nachname, Vorname',
	signatur: 'Kri / Nac',
	gesamt: 1,
	verfuegbar: 1,
	verliehen: 0,
	imZulauf: 0,
	...felder
});

/**
 * Die Liste, ihre Zeilen als Zellen; eine Zwischenüberschrift ist eine Zeile mit einer Zelle.
 * @param {any[][]} buecher
 * @param {string[]} [suchwoerter]
 */
function blatt(buecher, suchwoerter = []) {
	const liste = baueBuecherliste(buecher, { suchwoerter, signaturen: NAMEN });
	return {
		...liste,
		zeilen: liste.zeilen.map((z) => ('gruppe' in z ? [z.gruppe] : z.zellen))
	};
}

describe('baueBuecherliste', () => {
	it('ordnet nach Signatur, Zahlen nach ihrem Wert, und nennt den Namen darüber', () => {
		const { zeilen } = blatt([
			[buch({ title: 'Zuletzt', signatur: 'Kri / Zac' })],
			[buch({ title: 'Englisch zehn', signatur: 'Eng 10 / Bie' })],
			[buch({ title: 'Englisch drei', signatur: 'Eng 3 / Bie' })],
			[buch({ title: 'Anfang', signatur: 'Kri / Abe' })]
		]);
		expect(zeilen).toEqual([
			['Eng 3 · Englische Lektüre'],
			['Eng 3 / Bie', 'Englisch drei', 'Nachname, Vorname', '', 'da'],
			['Eng 10'],
			['Eng 10 / Bie', 'Englisch zehn', 'Nachname, Vorname', '', 'da'],
			['Kri · Krimi'],
			['Kri / Abe', 'Anfang', 'Nachname, Vorname', '', 'da'],
			['Kri / Zac', 'Zuletzt', 'Nachname, Vorname', '', 'da']
		]);
	});

	it('findet den Namen auch, wenn Groß und Klein abweichen, und lässt die Schreibweise des Buchs', () => {
		expect(blatt([[buch({ signatur: 'KRI / Nac' })]]).zeilen[0]).toEqual(['KRI · Krimi']);
	});

	it('setzt Bücher ohne Signatur ans Ende', () => {
		const { zeilen } = blatt([[buch({ title: 'Ohne', signatur: '' })], [buch({ title: 'Mit' })]]);
		expect(zeilen.map((z) => z[1] ?? z[0])).toEqual([
			'Kri · Krimi',
			'Mit',
			'Ohne Signatur',
			'Ohne'
		]);
	});

	// Kein freies Exemplar heißt nicht verliehen: Auf ein gesperrtes wartet man vergeblich.
	it.each([
		['da', { gesamt: 3, verfuegbar: 1, verliehen: 2 }],
		['verliehen', { gesamt: 2, verfuegbar: 0, verliehen: 1 }],
		['nicht ausleihbar', { gesamt: 1, verfuegbar: 0, verliehen: 0 }],
		['bestellt', { gesamt: 0, verfuegbar: 0, verliehen: 0, imZulauf: 2 }],
		['', { gesamt: 0, verfuegbar: 0, verliehen: 0 }]
	])('nennt die Lage: %s', (lage, felder) => {
		expect(blatt([[buch(felder)]]).zeilen[1].at(-1)).toBe(lage);
	});

	// Der Standort steht nur da, wenn das Exemplar nicht an seinem Platz nach der Signatur steht.
	it.each([
		['', 2, undefined],
		['Lehrerschrank', 2, [{ standort: 'Lehrerschrank', anzahl: 2 }]],
		[
			'Nach Signatur: 2\u00a0Exemplare · Lehrerschrank: 1\u00a0Exemplar',
			3,
			[{ standort: 'Lehrerschrank', anzahl: 1 }]
		],
		[
			'Regal 10: 2\u00a0Exemplare · Lehrerschrank: 1\u00a0Exemplar',
			3,
			[
				{ standort: 'Lehrerschrank', anzahl: 1 },
				{ standort: 'Regal 10', anzahl: 2 }
			]
		]
	])('nennt den Standort: „%s“', (text, gesamt, standorte) => {
		expect(blatt([[buch({ gesamt, standorte })]]).zeilen[1][3]).toBe(text);
	});

	it('setzt ein Buch in mehreren Auflagen in eine Zeile und zählt über alle', () => {
		const { zeilen, nebenzeile } = blatt([
			[
				buch({
					title: 'Neu',
					gesamt: 1,
					verfuegbar: 0,
					verliehen: 1,
					standorte: [{ standort: 'Lehrerschrank', anzahl: 1 }]
				}),
				buch({
					title: 'Alt',
					gesamt: 2,
					verfuegbar: 1,
					standorte: [{ standort: 'Lehrerschrank', anzahl: 2 }]
				})
			]
		]);
		expect(zeilen).toEqual([
			['Kri · Krimi'],
			['Kri / Nac', 'Neu', 'Nachname, Vorname', 'Lehrerschrank', 'da']
		]);
		expect(nebenzeile).toBe('1 Buch · nach Signatur sortiert');
	});

	it('nennt das Buch an jeder Signatur, die seine Auflagen tragen', () => {
		const { zeilen, nebenzeile } = blatt([
			[
				buch({ title: 'Neu', signatur: 'Kri / Nac', verfuegbar: 0, verliehen: 1 }),
				buch({ title: 'Alt', signatur: 'Eng 3 / Nac' })
			],
			[buch({ title: 'Anderes', signatur: 'Kri / Zac' })]
		]);
		expect(zeilen.map((z) => [z[0], z[1], z.at(-1)])).toEqual([
			['Eng 3 · Englische Lektüre', undefined, 'Eng 3 · Englische Lektüre'],
			['Eng 3 / Nac', 'Alt', 'da'],
			['Kri · Krimi', undefined, 'Kri · Krimi'],
			['Kri / Nac', 'Neu', 'verliehen'],
			['Kri / Zac', 'Anderes', 'da']
		]);
		// Gezählt sind die Bücher, nicht die Zeilen: so viele, wie die Leiste nennt.
		expect(nebenzeile).toContain('2 Bücher');
	});

	// Eigene Signaturen von Exemplaren (GET /api/books, `signaturen`): Das Buch steht auch dort, mit
	// den Zahlen und Standorten der Exemplare darunter; an der des Titels bleibt der Rest.
	it('nennt das Buch an jeder Signatur, unter der Exemplare stehen', () => {
		const { zeilen, nebenzeile } = blatt([
			[
				buch({
					title: 'Andorra',
					gesamt: 5,
					verfuegbar: 3,
					verliehen: 1,
					standorte: [{ standort: 'Lehrerschrank', anzahl: 3 }],
					signaturen: [
						{
							signatur: 'Eng 3 / Nac',
							gesamt: 2,
							verfuegbar: 0,
							verliehen: 1,
							standorte: [{ standort: 'Lehrerschrank', anzahl: 2 }]
						}
					]
				})
			]
		]);
		expect(zeilen).toEqual([
			['Eng 3 · Englische Lektüre'],
			['Eng 3 / Nac', 'Andorra', 'Nachname, Vorname', 'Lehrerschrank', 'verliehen'],
			['Kri · Krimi'],
			[
				'Kri / Nac',
				'Andorra',
				'Nachname, Vorname',
				'Nach Signatur: 2\u00a0Exemplare · Lehrerschrank: 1\u00a0Exemplar',
				'da'
			]
		]);
		expect(nebenzeile).toContain('1 Buch');
	});

	it('lässt die Signatur des Titels weg, wenn alle Exemplare unter einer eigenen stehen', () => {
		const signaturen = [{ signatur: 'Eng 3 / Nac', gesamt: 2, verfuegbar: 2, verliehen: 0 }];
		expect(blatt([[buch({ gesamt: 2, verfuegbar: 2, signaturen })]]).zeilen).toEqual([
			['Eng 3 · Englische Lektüre'],
			['Eng 3 / Nac', 'Titel', 'Nachname, Vorname', '', 'da']
		]);
	});

	it.each([
		['1 Buch · nach Signatur sortiert', []],
		['„Klima“ · 1 Buch · nach Signatur sortiert', ['Klima']],
		['„Klima“, „Wetter“ · 1 Buch · nach Signatur sortiert', ['Klima', 'Wetter']]
	])('nennt unter „Bücherliste“ die Suchwörter: %s', (satz, suchwoerter) => {
		expect(blatt([[buch({})]], suchwoerter)).toMatchObject({
			titel: 'Bücherliste',
			nebenzeile: satz
		});
	});
});
