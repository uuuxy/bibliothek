import { describe, it, expect } from 'vitest';
import { baueMeldungenListe, baueMeldungenZettel } from './meldungenDruck.js';

const ATLAS = {
	art: 'wunsch',
	titel_text: 'Atlas',
	klasse: '05A',
	erstellt_am: '2026-09-01T08:00:00Z'
};
const NATURA = {
	art: 'meldung',
	titel_text: 'Natura 7',
	isbn: '9783120000001',
	klasse: '07A',
	kommentar: 'Seite 12 fehlt',
	von: 'K. Lehrerin',
	erstellt_am: '2026-12-01T08:00:00Z'
};
const GESUCHT = {
	art: 'gesucht',
	titel_text: 'Andorra',
	klasse: '08B',
	erstellt_am: '2026-12-15T09:00:00Z',
	leser_name: 'Ida Birke',
	leser_art: 'schueler',
	barcode_id: '4000000000108'
};
const WUNSCH_ZEILE = { zellen: ['Atlas', '05A', '', '01.09.2026'] };

describe('baueMeldungenListe', () => {
	it('druckt die Meldungen zuerst, ältere Wünsche unter eigener Überschrift', () => {
		const liste = baueMeldungenListe([ATLAS, NATURA]);
		expect(liste.titel).toBe('Meldungen der Lehrkräfte');
		expect(liste.nebenzeile).toBe('2 offen · die älteste zuerst');
		expect(liste.spalten.at(-1)).toEqual({ kopf: 'Erledigt', art: 'kaestchen' });
		expect(liste.zeilen).toEqual([
			{
				zellen: ['Natura 7 · 9783120000001', '07A', 'Seite 12 fehlt', 'K. Lehrerin · 01.12.2026']
			},
			{ gruppe: 'Wünsche' },
			WUNSCH_ZEILE
		]);
	});

	// Ein gesuchtes Buch steht bei den Meldungen, mit Exemplar und Leser statt der Lehrkraft.
	it('druckt ein gesuchtes Buch bei den Meldungen, mit Exemplar und Leser', () => {
		const liste = baueMeldungenListe([ATLAS, { ...GESUCHT, kommentar: 'Sagt, abgegeben' }]);
		expect(liste.titel).toBe('Meldungen der Lehrkräfte und gesuchte Bücher');
		expect(liste.zeilen).toEqual([
			{
				zellen: [
					'Andorra',
					'08B',
					'Exemplar 4000000000108 · laut Schüler zurückgegeben, gesucht seit 15.12.2026 · Sagt, abgegeben',
					'Ida Birke'
				]
			},
			{ gruppe: 'Wünsche' },
			WUNSCH_ZEILE
		]);
	});

	it('ohne Wünsche steht keine leere Überschrift da', () => {
		expect(baueMeldungenListe([NATURA]).zeilen).toHaveLength(1);
	});
});

describe('baueMeldungenZettel', () => {
	it('druckt je Meldung ein Blatt, oben die Klasse, ohne Klasse, wer gemeldet hat', () => {
		expect(
			baueMeldungenZettel([
				NATURA,
				{ art: 'wunsch', titel_text: 'Atlas', klasse: '', von: 'Herr Beispiel', erstellt_am: '' }
			])
		).toEqual([
			{
				fuer: 'Klasse 07A',
				titel: 'Natura 7',
				zeilen: ['Gemeldet von K. Lehrerin am 01.12.2026', '„Seite 12 fehlt“']
			},
			{ fuer: 'Herr Beispiel', titel: 'Atlas', zeilen: ['Gemeldet von Herr Beispiel', ''] }
		]);
	});

	it('nennt auf dem Blatt eines gesuchten Buchs Leser und Exemplar', () => {
		const [zettel] = baueMeldungenZettel([{ ...GESUCHT, leser_art: 'lehrkraft' }]);
		expect(zettel.zeilen[0]).toBe(
			'Ida Birke · Exemplar 4000000000108 · laut Ausleiher zurückgegeben, gesucht seit 15.12.2026'
		);
	});

	it('setzt ohne Klasse den Ausleiher eines gesuchten Buchs oben hin, nicht noch einmal darunter', () => {
		const [zettel] = baueMeldungenZettel([{ ...GESUCHT, klasse: '', leser_art: 'lehrkraft' }]);
		expect(zettel.fuer).toBe('Ida Birke');
		expect(zettel.zeilen[0]).toBe(
			'Exemplar 4000000000108 · laut Ausleiher zurückgegeben, gesucht seit 15.12.2026'
		);
	});
});
