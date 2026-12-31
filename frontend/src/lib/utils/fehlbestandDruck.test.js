import { describe, it, expect } from 'vitest';
import { baueFehlbestandListe } from './fehlbestandDruck.js';

const ATLAS = { titel: 'Diercke Weltatlas', barcode_id: '3' };

describe('baueFehlbestandListe', () => {
	it('nennt je Exemplar Signatur, Titel, Autor und die Nummer auf dem Buch, daneben ein Kästchen', () => {
		const liste = baueFehlbestandListe(
			[
				{
					signatur: 'Ma 7.1',
					titel: 'Mathe 7',
					autor: 'Griesel, Heinz',
					barcode_id: '7688700012351'
				}
			],
			{ label: 'Lehrbuchsammlung', gebucht: 1 }
		);
		expect(liste.titel).toBe('Fehlbestand');
		expect(liste.zeilen).toEqual([{ zellen: ['Ma 7.1', 'Mathe 7', 'Griesel, Heinz', '76887'] }]);
		expect(liste.spalten.at(-1)).toEqual({ kopf: 'Gefunden', art: 'kaestchen' });
	});

	it('behält die Reihenfolge des Berichts: So geht man am Regal entlang', () => {
		const { zeilen } = baueFehlbestandListe(
			[
				{ signatur: 'Bel SCH', titel: 'Der Vorleser', barcode_id: '2' },
				{ signatur: 'Ma 7.1', titel: 'Elemente der Mathematik 7', barcode_id: '1' }
			],
			{ gebucht: 2 }
		);
		expect(/** @type {any[]} */ (zeilen).map((z) => z.zellen[1])).toEqual([
			'Der Vorleser',
			'Elemente der Mathematik 7'
		]);
	});

	it('nennt unter der Überschrift, was gebucht, geklärt und noch offen ist', () => {
		const zwei = [ATLAS, { ...ATLAS, barcode_id: '4' }];
		expect(baueFehlbestandListe(zwei, { label: 'Lehrbuchsammlung', gebucht: 5 }).nebenzeile).toBe(
			'Lehrbuchsammlung · als Verlust gebucht: 5 · bereits geklärt: 3 · noch offen: 2 · nach Signatur sortiert'
		);
		// Ist nichts geklärt, entfällt der Teil: „bereits geklärt: 0" wäre eine Angabe ohne Aussage.
		expect(baueFehlbestandListe(zwei, { gebucht: 2 }).nebenzeile).toBe(
			'als Verlust gebucht: 2 · noch offen: 2 · nach Signatur sortiert'
		);
	});

	it('schreibt Anzahlen ab tausend mit Punkt, wie die Blätter des Servers', () => {
		const offene = Array.from({ length: 1200 }, () => ATLAS);
		expect(baueFehlbestandListe(offene, { gebucht: 6000 }).nebenzeile).toBe(
			'als Verlust gebucht: 6.000 · bereits geklärt: 4.800 · noch offen: 1.200 · nach Signatur sortiert'
		);
	});

	it('kommt ohne Signatur und Autor aus', () => {
		expect(baueFehlbestandListe([ATLAS], { gebucht: 1 }).zeilen).toEqual([
			{ zellen: ['–', 'Diercke Weltatlas', '', '3'] }
		]);
	});
});
