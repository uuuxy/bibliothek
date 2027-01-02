import { describe, it, expect } from 'vitest';
import { baueFachTitelListe, baueFaecherListe } from './statistikDruck.js';

const ALLE = { zeitraum: 'all', medientyp: '' };
const BIO = { titel: 'Bio Band 4', autor: '', systematik: 'Bio 4', exemplare: 2, count: 0 };

describe('statistikDruck', () => {
	it('druckt die Fächer mit Zahlen am rechten Rand und nennt die Auswahl', () => {
		const liste = baueFaecherListe(
			[
				{ fach: 'Kunst', exemplare: 1100, alter: 14, ausleihen: 550 },
				{ fach: '', exemplare: 0, alter: null, ausleihen: 1200 }
			],
			{ zeitraum: 'schuljahr', medientyp: 'lmf' }
		);
		expect(liste.titel).toBe('Fächer');
		expect(liste.nebenzeile).toBe(
			'Exemplare im Bestand, Alter ab Erscheinungsjahr und Ausleihen im laufenden Schuljahr, nur Lernmittel'
		);
		expect(liste.spalten.map((s) => s.art)).toEqual([undefined, 'zahl', 'zahl', 'zahl', 'zahl']);
		expect(liste.zeilen).toEqual([
			{ zellen: ['Kunst', '1.100', '14', '550', '0,5'] },
			{ zellen: ['Ohne Fach', '0', '–', '1.200', '–'] }
		]);
	});

	it('druckt die Titel eines Fachs mit Signatur, Exemplaren und Ausleihen', () => {
		const liste = baueFachTitelListe('Biologie', [BIO], ALLE, '');
		expect(liste.titel).toBe('Biologie');
		expect(liste.nebenzeile).toBe('Titel des Fachs nach Anzahl der Ausleihen, alle Zeiträume');
		expect(liste.spalten.map((s) => s.kopf)).toEqual([
			'Titel',
			'Autor',
			'Signatur',
			'Exemplare',
			'Ausleihen'
		]);
		expect(liste.zeilen).toEqual([{ zellen: ['Bio Band 4', '–', 'Bio 4', '2', '0'] }]);
	});

	// Ein Blatt mit den Treffern einer Suche sähe sonst aus wie das ganze Fach.
	it('nennt die Suche, auf die die Titel eines Fachs eingeschränkt sind', () => {
		expect(baueFachTitelListe('Biologie', [BIO], ALLE, ' band 4 ').nebenzeile).toBe(
			'Titel des Fachs nach Anzahl der Ausleihen, alle Zeiträume · Suche: band 4'
		);
	});

	it('nennt die Signaturen der Exemplare wie die Bücherliste, die häufigste zuerst', () => {
		const [zeile] = /** @type {any[]} */ (
			baueFachTitelListe(
				'Biologie',
				[{ ...BIO, exemplare: 3, signaturen: [{ signatur: 'KS 11', gesamt: 2 }] }],
				ALLE,
				''
			).zeilen
		);
		expect(zeile.zellen[2]).toBe('KS 11 · Bio 4');
	});
});
