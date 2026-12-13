import { ORDNUNG } from '../../lib/utils/listenDruck.js';

export const faecherReihenfolge = [
	'mathe',
	'deutsch',
	'englisch',
	'französisch',
	'spanisch',
	'latein',
	'erdkunde',
	'geographie',
	'geschichte',
	'politik',
	'arbeitslehre',
	'biologie',
	'chemie',
	'physik'
];

/**
 * Sorts two book objects first by subject (using a predefined order), then by title.
 * @param {Object} a - First book object
 * @param {Object} b - Second book object
 * @returns {number} Sorting result
 */
/**
 * @param {{subject?: string, title: string, track?: string}} a
 * @param {{subject?: string, title: string, track?: string}} b
 */
export function sortiereNachFachUndTitel(a, b) {
	let subjA = (a.subject || '').toLowerCase().trim();
	let subjB = (b.subject || '').toLowerCase().trim();

	// Handle variations
	if (subjA === 'mathematik') subjA = 'mathe';
	if (subjB === 'mathematik') subjB = 'mathe';

	let indexA = faecherReihenfolge.indexOf(subjA);
	let indexB = faecherReihenfolge.indexOf(subjB);
	if (indexA === -1) indexA = 999;
	if (indexB === -1) indexB = 999;

	if (indexA !== indexB) {
		return indexA - indexB;
	}
	return a.title.localeCompare(b.title, 'de', { numeric: true });
}

/** Tage als „JJJJ-MM-TT" stehen als Text in ihrer Reihenfolge. @param {string} a @param {string} b */
const vergleicheTage = (a, b) => Number(a > b) - Number(a < b);

/**
 * In Gebrauch oder ganz gesperrt (Präsenzbestand, nicht auffindbar): Auszusondern ist davon nichts.
 * @param {{ verliehen?: number, verfuegbar?: number }} titel
 */
const gehoertAnsEnde = (titel) => Number((titel.verliehen ?? 0) > 0 || titel.verfuegbar === 0);

/**
 * Die Titelliste, wie ein Spaltenkopf der Titel-Verwaltung sie ordnet. Ohne Wahl bleibt sie, wie sie
 * ist: nach dem Titel, ein eben angelegter vorn. Gleichstände behalten diese Reihenfolge.
 *
 * „geliehen" aufsteigend holt die Ladenhüter nach oben: zuerst, was nie ausgeliehen war, der älteste
 * Zugang vorn, dann die älteste Ausleihe. Absteigend steht die jüngste Ausleihe oben und „Nie" am Ende.
 *
 * @param {any[]} titelliste
 * @param {{ spalte: string, absteigend: boolean }} sortierung
 * @returns {any[]}
 */
export function sortiereTitelliste(titelliste, { spalte, absteigend }) {
	if (spalte === 'titel') {
		const richtung = absteigend ? -1 : 1;
		return [...titelliste].sort((a, b) => richtung * ORDNUNG.compare(a.title, b.title));
	}
	if (spalte !== 'geliehen') return titelliste;
	if (absteigend) {
		return [...titelliste].sort((a, b) =>
			vergleicheTage(b.letzteAusleihe ?? '', a.letzteAusleihe ?? '')
		);
	}
	return [...titelliste].sort(
		(a, b) =>
			gehoertAnsEnde(a) - gehoertAnsEnde(b) ||
			vergleicheTage(a.letzteAusleihe ?? '', b.letzteAusleihe ?? '') ||
			vergleicheTage(a.aeltesterZugang ?? '9', b.aeltesterZugang ?? '9')
	);
}
