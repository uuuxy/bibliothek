// Die Gruppen der Trefferliste an der Theke in der Reihenfolge, in der sie dort stehen: Die Liste
// zeigt sie, und der Store sucht in ihnen die Zeile, die jemand gewählt hat.

import { gemeinterLeser } from './unbekannteNummer.js';

/**
 * Was GET /api/search zu `text` gefunden hat. Die Gesamtzahlen fehlen, wenn die Liste vollständig ist.
 * @typedef {{
 *   text?: string,
 *   students: any[],
 *   books: any[],
 *   exemplare?: any[],
 *   studentsTotal?: number,
 *   booksTotal?: number
 * }} SuchTreffer
 */

/**
 * `ab` ist der Platz der ersten Zeile in der ganzen Liste.
 * @typedef {{
 *   art: 'leser' | 'exemplar' | 'titel',
 *   titel: string,
 *   zeilen: any[],
 *   gesamt: number,
 *   ab: number
 * }} Gruppe
 */

/**
 * Das Buch mit der getippten Nummer steht oben: In Ausweisnummern steht sie meist nur als Teil. Ist
 * sie eine ganze Ausweisnummer, steht der Leser oben, denn ihn öffnet Enter.
 * @param {SuchTreffer} treffer
 * @returns {Gruppe[]} ohne leere Gruppen
 */
export function gruppiereTreffer({
	text = '',
	students,
	books,
	exemplare = [],
	studentsTotal = students.length,
	booksTotal = books.length
}) {
	/** @type {Omit<Gruppe, 'ab'>} */
	const leser = { art: 'leser', titel: 'Leser', zeilen: students, gesamt: studentsTotal };
	/** @type {Omit<Gruppe, 'ab'>} */
	const exemplar = {
		art: 'exemplar',
		titel: 'Exemplare',
		zeilen: exemplare,
		gesamt: exemplare.length
	};
	/** @type {Omit<Gruppe, 'ab'>} */
	const titel = { art: 'titel', titel: 'Bücher', zeilen: books, gesamt: booksTotal };

	const reihe = gemeinterLeser(text, { students, books })
		? [leser, exemplar, titel]
		: [exemplar, leser, titel];
	let ab = 0;
	return reihe
		.filter((gruppe) => gruppe.zeilen.length > 0)
		.map((gruppe) => {
			const platz = ab;
			ab += gruppe.zeilen.length;
			return { ...gruppe, ab: platz };
		});
}
