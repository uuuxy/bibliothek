import { describe, it, expect } from 'vitest';
import {
	klassenHinweisText,
	doppeltHinweis,
	ausgabeHinweiseAus,
	hinweisAmBuch,
	nachDerBuchung,
	stelltAusleiheInFrage
} from './ausgabeHinweise.js';

// Die Sätze und die Liste der Hinweise zu einem ausgegebenen Schulbuch (OmniboxThekeHinweise).
describe('Hinweise zu einem ausgegebenen Schulbuch', () => {
	it('nennt beim fremden Buch Titel, Klasse und woran es gemessen ist', () => {
		expect(klassenHinweisText({ klasse: '08G1', mit_buechern: 19, kinder: 28 }, 'Mathe 7')).toBe(
			'„Mathe 7“ hat sonst niemand in der 08G1. 19 von 28 Kindern haben ihre Schulbücher schon.'
		);
		expect(klassenHinweisText({ klasse: '08G1', mit_buechern: 1, kinder: 2 }, 'Mathe 7')).toBe(
			'„Mathe 7“ hat sonst niemand in der 08G1. 1 von 2 Kindern hat seine Schulbücher schon.'
		);
	});

	it('nennt beim doppelten Buch das Kind und wie oft es das Buch hat, ohne Vornamen „Das Kind“', () => {
		const satz = (/** @type {number} */ anzahl, vorname = 'Ida') =>
			doppeltHinweis('werk-8', vorname, 'Mathe 8', anzahl).text;
		expect(satz(2)).toBe('Ida hat „Mathe 8“ jetzt zweimal');
		expect(satz(3)).toBe('Ida hat „Mathe 8“ jetzt dreimal');
		expect(satz(4)).toBe('Ida hat „Mathe 8“ jetzt viermal');
		expect(satz(5)).toBe('Ida hat „Mathe 8“ jetzt 5-mal');
		expect(satz(2, '')).toBe('Das Kind hat „Mathe 8“ jetzt zweimal');
	});

	it('liest die Hinweise einer Antwort in der Reihenfolge der Theke', () => {
		const daten = {
			book: { id: 'ex-7', werk_id: 'werk-7', titel: 'Mathe 7', hinweis: '1 CD hinten im Buch' },
			auflagen_hinweis: {
				klasse: '08G1',
				auflage: '4. Aufl.',
				andere: [{ auflage: '3. Aufl.', kinder: 2 }]
			},
			klassen_hinweis: { klasse: '08G1', mit_buechern: 6, kinder: 8 },
			doppelt_hinweis: true,
			doppelt_anzahl: 2,
			regalfreigabe_barcode: 'B-9'
		};
		expect(ausgabeHinweiseAus(daten, 'Ida').map((h) => [h.exemplar, h.art])).toEqual([
			['werk-7', 'doppelt'],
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

	// Der Server legt die Antwort auf einen Scan ab; nach seinem Update kommt sie noch in der alten Form.
	it('liest „doppelt“ auch aus einer Antwort ohne Buch und Zahl', () => {
		const daten = { book: { id: 'ex-7', werk_id: '', titel: 'Mathe 7' }, doppelt_hinweis: true };
		const [zeile] = ausgabeHinweiseAus(daten, 'Ida');
		expect(zeile).toMatchObject({ exemplar: 'ex-7', text: 'Ida hat „Mathe 7“ jetzt zweimal' });
	});

	describe('nach einer Buchung', () => {
		const zeile = (anzahl = 2, werk = 'werk-8', titel = 'Mathe 8') =>
			doppeltHinweis(werk, 'Ida', titel, anzahl);
		const buch = (/** @type {string} */ id, werk = 'werk-8') => ({ id, werk_id: werk });

		it('gehen nur die Zeilen des gebuchten Exemplars, ohne Buch keine', () => {
			const liste = [
				{ exemplar: 'ex-7', art: /** @type {const} */ ('klasse'), text: 'a' },
				{ exemplar: 'B-8', art: /** @type {const} */ ('reserviert'), text: 'b' }
			];
			for (const type of ['ausleihe', 'rueckgabe', 'info']) {
				expect(nachDerBuchung(liste, { type, book: buch('ex-7') }), type).toEqual([liste[1]]);
				const reserviert = { id: 'ex-8', barcode_id: 'B-8', werk_id: 'werk-8' };
				expect(nachDerBuchung(liste, { type, book: reserviert }), type).toEqual([liste[0]]);
				expect(nachDerBuchung(liste, { type, geraet: { id: 'g-1' } }), type).toEqual(liste);
			}
		});

		it('zählt „jetzt dreimal“ herunter, gleich welches Exemplar das Kind zurückgibt', () => {
			const rueckgabe = { type: 'rueckgabe', book: buch('ex-1') };
			const zwei = nachDerBuchung([zeile(3)], rueckgabe);
			expect(zwei).toEqual([zeile(2)]);
			expect(nachDerBuchung(zwei, rueckgabe)).toEqual([]);
		});

		it('lässt die Zahl stehen: anderes Buch gleichen Titels, Fremdrückgabe, Rückkehr', () => {
			const liste = [zeile()];
			for (const daten of [
				{ type: 'rueckgabe', book: { ...buch('ex-1', 'werk-9'), titel: 'Mathe 8' } },
				{ type: 'rueckgabe', book: buch('ex-1'), fremdrueckgabe: true },
				{ type: 'info', book: buch('ex-1') }
			]) {
				expect(nachDerBuchung(liste, daten), JSON.stringify(daten)).toEqual(liste);
			}
		});

		it('weicht nach einer Ausleihe der neuen Zahl, die Zeile eines anderen Buchs nicht', () => {
			const englisch = zeile(2, 'werk-e', 'Englisch 8');
			const daten = { type: 'ausleihe', book: buch('ex-3') };
			expect(nachDerBuchung([englisch, zeile()], daten)).toEqual([englisch]);
		});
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
