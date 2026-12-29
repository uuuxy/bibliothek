import { describe, it, expect } from 'vitest';
import {
	klassenHinweisText,
	doppeltHinweisText,
	ausgabeHinweiseAus,
	hinweisAmBuch,
	ohneExemplar,
	nachRueckgabe,
	stelltAusleiheInFrage
} from './ausgabeHinweise.js';

// Die Sätze und die Liste der Hinweise zu einem ausgegebenen Schulbuch (OmniboxThekeHinweise).
describe('Hinweise zu einem ausgegebenen Schulbuch', () => {
	it('nennt beim fremden Buch Titel, Klasse und woran es gemessen ist', () => {
		expect(klassenHinweisText({ klasse: '08G1', mit_buechern: 19, kinder: 28 }, 'Mathe 7')).toBe(
			'„Mathe 7“ hat sonst niemand in der 08G1. 19 von 28 Kindern haben ihre Schulbücher schon.'
		);
	});

	it('nennt beim doppelten Buch das Kind, ohne Vornamen „Das Kind“', () => {
		expect(doppeltHinweisText('Ida', 'Mathe 8')).toBe('Ida hat „Mathe 8“ jetzt zweimal');
		expect(doppeltHinweisText('', 'Mathe 8')).toBe('Das Kind hat „Mathe 8“ jetzt zweimal');
	});

	it('liest die Hinweise einer Antwort in der Reihenfolge der Theke', () => {
		const daten = {
			book: { id: 'ex-7', titel: 'Mathe 7', hinweis: '1 CD hinten im Buch' },
			auflagen_hinweis: {
				klasse: '08G1',
				auflage: '4. Aufl.',
				andere: [{ auflage: '3. Aufl.', kinder: 2 }]
			},
			klassen_hinweis: { klasse: '08G1', mit_buechern: 6, kinder: 8 },
			doppelt_hinweis: true,
			regalfreigabe_barcode: 'B-9'
		};
		expect(ausgabeHinweiseAus(daten, 'Ida').map((h) => [h.exemplar, h.art])).toEqual([
			['ex-7', 'doppelt'],
			['ex-7', 'klasse'],
			['ex-7', 'auflagen'],
			['ex-7', 'hinweis'],
			['B-9', 'reserviert']
		]);
		expect(ausgabeHinweiseAus({ book: { id: 'ex-7', titel: 'Mathe 7' } }, 'Ida')).toEqual([]);
	});

	// Es liegt schon richtig: Zu tun ist nichts, und die Zeile nennte vor dem Kind den Namen eines anderen.
	it('nennt das reservierte Exemplar nicht, wenn es für den Nächsten im Abholfach bleibt', () => {
		const daten = {
			book: { id: 'ex-7', titel: 'Mathe 7' },
			regalfreigabe_barcode: 'B-9',
			abholfach_jetzt_fuer: 'Mia Muster, 07A'
		};
		expect(ausgabeHinweiseAus(daten, 'Ida')).toEqual([]);
	});

	it('nimmt nur die Zeilen des Exemplars weg, ohne Exemplar keine', () => {
		const liste = [
			{ exemplar: 'ex-7', art: /** @type {const} */ ('klasse'), text: 'a' },
			{ exemplar: 'ex-8', art: /** @type {const} */ ('doppelt'), text: 'b' }
		];
		expect(ohneExemplar(liste, { id: 'ex-7' })).toEqual([liste[1]]);
		expect(ohneExemplar(liste, undefined)).toEqual(liste);
		expect(ohneExemplar(liste, { id: '' })).toEqual(liste);
	});

	it('nimmt nach der Rückgabe eine Zeile „jetzt zweimal“ des Titels weg, die eigene zuerst', () => {
		const zeile = (/** @type {string} */ id, titel = 'Mathe 8') =>
			ausgabeHinweiseAus({ book: { id, titel }, doppelt_hinweis: true }, 'Ida')[0];
		// Drei Exemplare: Das erste trug keine Zeile, zwei bleiben, der Satz stimmt noch.
		const drei = [zeile('ex-2'), zeile('ex-3')];
		expect(nachRueckgabe(drei, { id: 'ex-1', titel: 'Mathe 8' })).toEqual([drei[1]]);
		expect(nachRueckgabe(drei, { id: 'ex-3', titel: 'Mathe 8' })).toEqual([drei[0]]);
		expect(nachRueckgabe([drei[1]], { id: 'ex-1', titel: 'Mathe 8' })).toEqual([]);
		// Ein anderer Titel und ein anderer Hinweis zum selben bleiben stehen.
		const bleibt = [
			zeile('ex-e', 'Englisch 8'),
			{ exemplar: 'ex-2', art: /** @type {const} */ ('klasse'), text: 'a' }
		];
		expect(nachRueckgabe(bleibt, { id: 'ex-1', titel: 'Mathe 8' })).toEqual(bleibt);
		expect(nachRueckgabe(bleibt, undefined)).toEqual(bleibt);
	});
});

// Der Hinweis steht am Exemplar („1 CD hinten im Buch“). Die Theke zeigt ihn bei der Ausleihe und bei der
// Rückgabe; an der Buchung ändert er nichts.
describe('Hinweis am Buch', () => {
	const ENGLISCH = { id: 'ex-e', titel: 'Englisch 8', hinweis: '1 CD hinten im Buch' };
	const ZEILE = { exemplar: 'ex-e', art: 'hinweis', text: '„Englisch 8“: 1 CD hinten im Buch' };
	const KLASSE = { exemplar: 'ex-7', art: /** @type {const} */ ('klasse'), text: 'a' };

	it('nennt Titel und Hinweis', () => {
		expect(ausgabeHinweiseAus({ book: ENGLISCH }, 'Ida')).toEqual([ZEILE]);
		expect(hinweisAmBuch({ book: ENGLISCH })).toEqual([ZEILE]);
	});

	it('fehlt an einem Buch ohne Hinweis und an einem Gerät', () => {
		expect(hinweisAmBuch({ book: { id: 'ex-8', titel: 'Mathe 8' } })).toEqual([]);
		expect(hinweisAmBuch({ geraet: { id: 'g-1' } })).toEqual([]);
	});

	it('stellt die Ausleihe nicht in Frage, ein fremdes Buch schon', () => {
		const hinweise = ausgabeHinweiseAus({ book: ENGLISCH, regalfreigabe_barcode: 'B-9' }, 'Ida');
		expect(hinweise).toHaveLength(2);
		expect(stelltAusleiheInFrage(hinweise)).toBe(false);
		expect(stelltAusleiheInFrage([...hinweise, KLASSE])).toBe(true);
	});
});
