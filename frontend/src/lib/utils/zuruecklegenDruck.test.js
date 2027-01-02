import { describe, it, expect } from 'vitest';
import { baueZuruecklegenListe } from './zuruecklegenDruck.js';

/** @param {Record<string, any>} [angaben] */
const reservierung = (angaben) => ({
	titel: 'Momo',
	klasse: '06B',
	schueler_name: 'Mia Muster',
	...angaben
});
/** @param {any[]} liste */
const zellen = (liste) =>
	/** @type {any[]} */ (baueZuruecklegenListe(liste).zeilen).map((z) => z.zellen);

describe('baueZuruecklegenListe', () => {
	it('nennt Platz, Buch und Klasse, mit einem Kästchen je Zeile', () => {
		const liste = baueZuruecklegenListe([
			reservierung({ signatur: 'Jug END', isbn: '9783522202558', standort: 'Raum 12' })
		]);
		expect(liste.titel).toBe('Für Schüler zurücklegen');
		expect(liste.nebenzeile).toBe('1 offen · nach Signatur sortiert');
		expect(liste.spalten.map((s) => s.kopf)).toEqual([
			'Signatur',
			'Titel',
			'Standort',
			'Klasse',
			'Erledigt'
		]);
		expect(liste.spalten.at(-1)?.art).toBe('kaestchen');
		expect(liste.zeilen).toEqual([
			{ zellen: ['Jug END', 'Momo · 9783522202558', 'Raum 12', '06B'] }
		]);
	});

	// Wer das Regal einmal abgeht, will nicht zurücklaufen; Zahlen ordnen nach ihrem Wert.
	it('ordnet nach Signatur, darin nach Titel, und stellt Bücher ohne Signatur ans Ende', () => {
		expect(
			zellen([
				reservierung({ titel: 'Ohne Platz' }),
				reservierung({ titel: 'Zwerge', signatur: 'Ma 10' }),
				reservierung({ titel: 'Äpfel', signatur: 'Ma 10' }),
				reservierung({ titel: 'Bruch', signatur: 'Ma 9' })
			]).map((zeile) => zeile.slice(0, 2))
		).toEqual([
			['Ma 9', 'Bruch'],
			['Ma 10', 'Äpfel'],
			['Ma 10', 'Zwerge'],
			['–', 'Ohne Platz']
		]);
	});

	// Das Blatt bleibt am Regal leicht liegen; für wen das Buch ist, sagt das Fenster beim Scannen.
	it('nennt kein Kind und lässt die Liste der Seite, wie sie ist', () => {
		const liste = [reservierung({ signatur: 'B' }), reservierung({ signatur: 'A' })];
		expect(JSON.stringify(baueZuruecklegenListe(liste))).not.toContain('Mia');
		expect(liste).toEqual([reservierung({ signatur: 'B' }), reservierung({ signatur: 'A' })]);
	});
});
