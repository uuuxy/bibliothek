import { describe, it, expect } from 'vitest';
import { baueAusleiherListe } from './ausleiherDruck.js';

const JETZT = new Date('2026-03-01T12:00:00Z');
const ALLE = { klasse: 'Alle', name: '' };
const LENA = {
	schueler_name: 'Lena',
	schueler_nachname: 'Groß',
	klasse: '7b',
	exemplar_barcode: 'EX-4711',
	ausgeliehen_am: '2026-01-02',
	rueckgabe_frist: '2026-02-01'
};

/** @param {any[]} ausleiher */
const zeilen = (ausleiher) =>
	/** @type {any[]} */ (baueAusleiherListe(ausleiher, { title: 'Die Räuber' }, ALLE, JETZT).zeilen);

describe('baueAusleiherListe', () => {
	it('nennt je Ausleihe Schüler, Klasse, Exemplar, Tag und Frist', () => {
		const liste = baueAusleiherListe([LENA], { title: 'Die Räuber' }, ALLE, JETZT);
		expect(liste.titel).toBe('Ausleiher-Liste');
		expect(liste.spalten.map((s) => s.kopf)).toEqual([
			'Schüler',
			'Klasse',
			'Exemplar',
			'Ausgeliehen am',
			'Rückgabe bis'
		]);
		expect(liste.zeilen).toEqual([
			{ zellen: ['Lena Groß', '7b', 'EX-4711', '02.01.2026', '01.02.2026'], ueberfaellig: true }
		]);
	});

	// Ein Blatt aus einer Klasse oder einer Suche sähe ohne diese Zeile aus wie die ganze Liste.
	it('nennt unter der Überschrift das Buch und den Ausschnitt', () => {
		const satz = (/** @type {{ klasse: string, name: string }} */ filter) =>
			baueAusleiherListe([LENA], { title: 'Die Räuber' }, filter, JETZT).nebenzeile;
		expect(satz(ALLE)).toBe('Die Räuber · alle Klassen · 1 Ausleihe');
		expect(satz({ klasse: '7b', name: ' gr ' })).toBe(
			'Die Räuber · Klasse 7b · Suche: gr · 1 Ausleihe'
		);
	});

	it('schreibt bei einem unlesbaren Datum nicht „Invalid Date“', () => {
		const [zeile] = zeilen([
			{ schueler_name: 'A', ausgeliehen_am: 'kaputt', rueckgabe_frist: 'x' }
		]);
		expect(zeile.zellen.join()).not.toContain('Invalid Date');
	});

	it('nennt von einem alten Etikett die Nummer, die darauf gedruckt ist', () => {
		const [zeile] = zeilen([{ ...LENA, exemplar_barcode: '7688700012351' }]);
		expect(zeile.zellen[2]).toBe('76887');
	});

	it('hebt nur überfällige Rückgaben hervor', () => {
		expect(
			zeilen([LENA, { ...LENA, rueckgabe_frist: '2026-04-01' }]).map((z) => z.ueberfaellig)
		).toEqual([true, false]);
	});

	// Dauerleihe (Kollegium): keine Frist, nie überfällig — dieselbe Regel wie in der Akte.
	it('schreibt zu einer Dauerleihe „ohne Frist“ und hebt sie nicht hervor', () => {
		const [zeile] = zeilen([{ ...LENA, rueckgabe_frist: '2025-02-01', ist_dauerleihe: true }]);
		expect(zeile.zellen.at(-1)).toBe('ohne Frist');
		expect(zeile.ueberfaellig).toBe(false);
	});

	// Auf Papier heißt ein gesuchtes Buch nicht überfällig, wie auf dem Kontoauszug.
	it('nennt bei einem gesuchten Buch den Tag der Suche und hebt es nicht hervor', () => {
		const gesucht = { ...LENA, gesucht_seit: '2026-02-10T10:00:00Z' };
		const [frist, dauer] = zeilen([gesucht, { ...gesucht, ist_dauerleihe: true }]);
		expect(frist.zellen.at(-1)).toBe('01.02.2026, gesucht seit 10.02.2026');
		expect(dauer.zellen.at(-1)).toBe('ohne Frist, gesucht seit 10.02.2026');
		expect([frist.ueberfaellig, dauer.ueberfaellig]).toEqual([false, false]);
	});
});
