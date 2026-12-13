import { describe, it, expect } from 'vitest';
import { sortiereNachFachUndTitel, sortiereTitelliste } from './titelSortierung.js';

describe('sortiereNachFachUndTitel', () => {
	it('sorts by predefined subject order', () => {
		const books = [
			{ subject: 'Deutsch', title: 'Buch B' },
			{ subject: 'Mathe', title: 'Buch A' }
		];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].subject).toBe('Mathe');
		expect(sorted[1].subject).toBe('Deutsch');
	});

	it('sorts by title if subjects are identical', () => {
		const books = [
			{ subject: 'Mathe', title: 'Buch Z' },
			{ subject: 'Mathe', title: 'Buch A' }
		];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].title).toBe('Buch A');
		expect(sorted[1].title).toBe('Buch Z');
	});

	it('handles different casing and trailing spaces in subjects', () => {
		const books = [
			{ subject: ' DEUTSCH ', title: 'Buch B' },
			{ subject: 'mAtHe', title: 'Buch A' }
		];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].subject).toBe('mAtHe');
		expect(sorted[1].subject).toBe(' DEUTSCH ');
	});

	it('normalizes "mathematik" to "mathe"', () => {
		const books = [
			{ subject: 'Englisch', title: 'Buch B' },
			{ subject: 'Mathematik', title: 'Buch A' }
		];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].subject).toBe('Mathematik');
		expect(sorted[1].subject).toBe('Englisch');
	});

	it('puts unknown subjects at the end, sorted by title', () => {
		const books = [
			{ subject: 'Sport', title: 'Z' },
			{ subject: 'Informatik', title: 'A' },
			{ subject: 'Mathe', title: 'M' }
		];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].title).toBe('M');
		expect(sorted[1].title).toBe('A'); // Informatik
		expect(sorted[2].title).toBe('Z'); // Sport
	});

	it('handles missing or undefined subjects gracefully', () => {
		const books = [{ title: 'Z Ohne Fach' }, { subject: 'Mathe', title: 'A Mathe' }];

		const sorted = [...books].sort(sortiereNachFachUndTitel);

		expect(sorted[0].title).toBe('A Mathe');
		expect(sorted[1].title).toBe('Z Ohne Fach');
	});

	it('sorts correctly when both subjects are unknown or missing', () => {
		const a = { subject: undefined, title: 'B' };
		const b = { subject: '', title: 'A' };

		expect(sortiereNachFachUndTitel(a, b)).toBe(1); // 'B' > 'A'
		expect(sortiereNachFachUndTitel(b, a)).toBe(-1); // 'A' < 'B'
	});
});

// Die Köpfe der Titel-Verwaltung. „Zuletzt geliehen“ ist der Weg zu den Ladenhütern: Oben muss stehen,
// was sich aussondern lässt, also weder, was gerade verliehen ist, noch, was niemand ausleihen kann.
describe('sortiereTitelliste', () => {
	const LISTE = [
		{ title: 'Band 10', letzteAusleihe: '2024-09-01', verfuegbar: 1, verliehen: 0 },
		{ title: 'Band 9', letzteAusleihe: '2014-09-22', verfuegbar: 1, verliehen: 0 },
		{ title: 'Dauerleihe', letzteAusleihe: '2012-01-10', verfuegbar: 1, verliehen: 1 },
		{ title: 'Nie, kam 2020', aeltesterZugang: '2020-02-02', verfuegbar: 2, verliehen: 0 },
		{ title: 'Nie, kam 2005', aeltesterZugang: '2005-08-01', verfuegbar: 1, verliehen: 0 },
		{ title: 'Nie, ohne Zugang', verfuegbar: 1, verliehen: 0 },
		{ title: 'Präsenzbestand', aeltesterZugang: '1999-01-01', verfuegbar: 0, verliehen: 0 },
		{ title: 'Äpfel', letzteAusleihe: '2024-09-01', verfuegbar: 1, verliehen: 0 }
	];
	/** @param {string} spalte @param {boolean} [absteigend] */
	const titelNach = (spalte, absteigend = false) =>
		sortiereTitelliste(LISTE, { spalte, absteigend }).map((t) => t.title);

	it('lässt die Liste ohne gewählte Spalte, wie sie ist', () => {
		expect(sortiereTitelliste(LISTE, { spalte: '', absteigend: false })).toBe(LISTE);
	});

	it('holt die Ladenhüter nach oben und stellt ans Ende, was nicht auszusondern ist', () => {
		expect(titelNach('geliehen')).toEqual([
			'Nie, kam 2005',
			'Nie, kam 2020',
			'Nie, ohne Zugang',
			'Band 9',
			'Band 10',
			'Äpfel',
			'Präsenzbestand',
			'Dauerleihe'
		]);
	});

	it('stellt absteigend die jüngste Ausleihe nach oben und „Nie“ ans Ende', () => {
		expect(titelNach('geliehen', true)).toEqual([
			'Band 10',
			'Äpfel',
			'Band 9',
			'Dauerleihe',
			'Nie, kam 2020',
			'Nie, kam 2005',
			'Nie, ohne Zugang',
			'Präsenzbestand'
		]);
	});

	it('ordnet nach dem Titel deutsch und Zahlen nach ihrem Wert, in beide Richtungen', () => {
		const auf = [
			'Äpfel',
			'Band 9',
			'Band 10',
			'Dauerleihe',
			'Nie, kam 2005',
			'Nie, kam 2020',
			'Nie, ohne Zugang',
			'Präsenzbestand'
		];
		expect(titelNach('titel')).toEqual(auf);
		expect(titelNach('titel', true)).toEqual([...auf].reverse());
	});

	it('ändert die übergebene Liste nicht', () => {
		const vorher = [...LISTE];
		titelNach('titel', true);
		titelNach('geliehen');
		expect(LISTE).toEqual(vorher);
	});
});
