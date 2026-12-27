import { describe, it, expect } from 'vitest';
import {
	klassenHinweisText,
	doppeltHinweisText,
	ausgabeHinweiseAus,
	ohneExemplar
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
			book: { id: 'ex-7', titel: 'Mathe 7' },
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
});
