// utils/statistikDruck.js
// Die Listen der Statistik für den Druck: die Fächer der Bestands-Analysen und die Titel eines
// Fachs.

import { formatZahl, verbindeAngaben } from './format.js';
import { signaturenDerZeile } from './exemplarSignaturen.js';
import { statistikSatz } from '../components/statistik/statistikAbruf.svelte.js';

/** @typedef {{ zeitraum: string, medientyp: string }} StatistikFilter */
/** @typedef {{ fach: string, exemplare: number, alter?: number | null, ausleihen: number }} FachZeile */
/** @typedef {{ titel: string, autor: string, systematik?: string, exemplare?: number, count?: number, signaturen?: { signatur: string, gesamt: number }[] }} FachTitel */

/** Titel ohne Fach stehen unter „Ohne Fach“. @param {string} fach */
export const fachName = (fach) => fach || 'Ohne Fach';

/** Die Ausleihen je Exemplar mit einer Stelle; ohne Exemplar im Bestand gibt es keine. @param {FachZeile} f */
export const quoteText = (f) =>
	f.exemplare > 0
		? (f.ausleihen / f.exemplare).toLocaleString('de-DE', {
				minimumFractionDigits: 1,
				maximumFractionDigits: 1
			})
		: '–';

/** Das Alter in Jahren; ohne Erscheinungsjahr gibt es keins. @param {FachZeile} f */
export const alterText = (f) => (f.alter == null ? '–' : formatZahl(f.alter));

/** Der Satz unter dem Namen des Fachs, auf der Seite und auf dem Blatt. @param {string} fach @param {StatistikFilter} filter */
export const fachSatz = (fach, filter) =>
	statistikSatz(filter, `Titel ${fach ? 'des Fachs' : 'ohne Fach'} nach Anzahl der Ausleihen`);

/**
 * @param {FachZeile[]} faecher in der Ordnung der Tabelle
 * @param {StatistikFilter} filter
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueFaecherListe(faecher, filter) {
	return {
		titel: 'Fächer',
		nebenzeile: statistikSatz(
			filter,
			'Exemplare im Bestand, Alter ab Erscheinungsjahr und Ausleihen'
		),
		spalten: [
			{ kopf: 'Fach' },
			{ kopf: 'Exemplare', art: 'zahl' },
			{ kopf: 'Alter in Jahren', art: 'zahl' },
			{ kopf: 'Ausleihen', art: 'zahl' },
			{ kopf: 'Ausleihen je Exemplar', art: 'zahl' }
		],
		zeilen: faecher.map((f) => ({
			zellen: [
				fachName(f.fach),
				formatZahl(f.exemplare),
				alterText(f),
				formatZahl(f.ausleihen),
				quoteText(f)
			]
		}))
	};
}

/**
 * @param {string} fach
 * @param {FachTitel[]} titel bereits gefiltert, in der Ordnung der Seite
 * @param {StatistikFilter} filter
 * @param {string} suche Suchwort der Seite
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueFachTitelListe(fach, titel, filter, suche) {
	return {
		titel: fachName(fach),
		nebenzeile: verbindeAngaben(
			fachSatz(fach, filter),
			suche.trim() ? `Suche: ${suche.trim()}` : ''
		),
		spalten: [
			{ kopf: 'Titel' },
			{ kopf: 'Autor' },
			{ kopf: 'Signatur', art: 'einzeilig' },
			{ kopf: 'Exemplare', art: 'zahl' },
			{ kopf: 'Ausleihen', art: 'zahl' }
		],
		zeilen: titel.map((t) => ({
			zellen: [
				t.titel,
				t.autor || '–',
				signaturenDerZeile(t),
				formatZahl(t.exemplare ?? 0),
				formatZahl(t.count ?? 0)
			]
		}))
	};
}
