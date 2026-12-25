import { describe, it, expect } from 'vitest';
import { baueKlassensatzListe, baueKlassensatzZettel } from './klassensatzDruck.js';

/** @param {any[]} offene */
const zellen = (offene) =>
	/** @type {any[]} */ (baueKlassensatzListe(offene).zeilen).map((z) => z.zellen);

describe('baueKlassensatzListe', () => {
	it('druckt die Liste in ihrer Reihenfolge, die ISBN beim Titel, mit einem Kästchen je Zeile', () => {
		const offene = [
			{
				id: 'r1',
				titel_id: 't1',
				titel_name: 'Tschick',
				isbn: '9783499256356',
				klasse: '08B',
				anzahl: 28,
				verfuegbar: 24,
				angefordert_von: 'K. Lehrerin',
				erstellt_am: '01.12.2026',
				notiz: 'bis Freitag'
			},
			{
				id: 'r2',
				titel_id: 't2',
				titel_name: 'Natura 7',
				klasse: '07A',
				anzahl: 25,
				erstellt_am: '03.12.2026'
			}
		];
		const liste = baueKlassensatzListe(offene);
		expect(liste.titel).toBe('Klassensatz-Reservierungen');
		expect(liste.nebenzeile).toBe('2 offen · die älteste zuerst');
		expect(liste.spalten.at(-1)).toEqual({ kopf: 'Erledigt', art: 'kaestchen' });
		expect(zellen(offene)).toEqual([
			['Tschick · 9783499256356', '08B', '28', '24', 'K. Lehrerin · 01.12.2026', 'bis Freitag'],
			['Natura 7', '07A', '25', '–', '03.12.2026', '']
		]);
	});

	// Wie der Chip in der Liste: Die zweite Reservierung desselben Titels bekommt, was nach der
	// ersten im Regal bleibt, und nennt, wer davor steht.
	it('zieht die Reservierungen desselben Titels davor ab', () => {
		const tschick = { titel_id: 't1', titel_name: 'Tschick', verfuegbar: 104 };
		expect(
			zellen([
				{ ...tschick, id: 'a', klasse: '11t4', anzahl: 95 },
				{ ...tschick, id: 'b', klasse: '10a', anzahl: 30 }
			]).map((zeile) => zeile[3])
		).toEqual(['104', '9 nach 11t4']);
	});
});

describe('baueKlassensatzZettel', () => {
	it('druckt je Reservierung ein Blatt: Klasse, Buch, Anzahl, wer wann, Notiz', () => {
		expect(
			baueKlassensatzZettel([
				{
					titel_name: 'Natura 7',
					klasse: '07A',
					anzahl: 25,
					angefordert_von: 'Frau Muster',
					erstellt_am: '01.12.2026',
					notiz: 'für Dienstag'
				},
				{ titel_name: 'Fokus Physik 8', klasse: '08B', anzahl: 1, erstellt_am: '02.12.2026' }
			])
		).toEqual([
			{
				fuer: 'Klasse 07A',
				titel: 'Natura 7',
				zeilen: ['25 Exemplare', 'Angefragt von Frau Muster am 01.12.2026', '„für Dienstag“']
			},
			{
				fuer: 'Klasse 08B',
				titel: 'Fokus Physik 8',
				zeilen: ['1 Exemplar', 'Angefragt am 02.12.2026', '']
			}
		]);
	});
});
