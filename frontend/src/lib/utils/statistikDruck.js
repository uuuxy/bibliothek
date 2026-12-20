// utils/statistikDruck.js
// Baut die Druckdokumente der Statistik: die Fächer der Bestands-Analysen und die Titel eines
// Fachs. Wie die übrigen Listen eine Funktion neben den Komponenten, damit sich das fertige
// Dokument prüfen lässt (statistikDruck.test.js); Gerüst und Maskierung aus listenDruck.js.

import { baueListenDruckHtml } from './listenDruck.js';
import { formatDatum, formatZahl } from './format.js';
import { signaturenDerZeile } from './exemplarSignaturen.js';
import { statistikSatz } from '../components/statistik/statistikAbruf.svelte.js';

/** @typedef {{ zeitraum: string, medientyp: string }} StatistikFilter */
/** @typedef {{ fach: string, exemplare: number, ausleihen: number }} FachZeile */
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

/** Der Satz unter dem Namen des Fachs, auf der Seite und auf dem Blatt. @param {string} fach @param {StatistikFilter} filter */
export const fachSatz = (fach, filter) =>
	statistikSatz(filter, `Titel ${fach ? 'des Fachs' : 'ohne Fach'} nach Anzahl der Ausleihen`);

/**
 * @param {FachZeile[]} faecher in der Ordnung der Tabelle
 * @param {StatistikFilter} filter
 * @param {Date} [jetzt]
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueFaecherDruckHtml(faecher, filter, jetzt = new Date()) {
	return baueListenDruckHtml({
		ueberschrift: 'Fächer',
		meta: `Erstellt am: ${formatDatum(jetzt)} | ${statistikSatz(filter, 'Exemplare im Bestand und Ausleihen')}`,
		spalten: [
			'Fach',
			{ text: 'Exemplare', klasse: 'schmal zahl' },
			{ text: 'Ausleihen', klasse: 'schmal zahl' },
			{ text: 'Ausleihen je Exemplar', klasse: 'schmal zahl' }
		],
		zeilen: faecher.map((f) => [
			fachName(f.fach),
			formatZahl(f.exemplare),
			formatZahl(f.ausleihen),
			quoteText(f)
		])
	});
}

/**
 * @param {string} fach
 * @param {FachTitel[]} titel bereits gefiltert, in der Ordnung der Seite
 * @param {StatistikFilter} filter
 * @param {Date} [jetzt]
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueFachTitelDruckHtml(fach, titel, filter, jetzt = new Date()) {
	return baueListenDruckHtml({
		ueberschrift: fachName(fach),
		meta: `Erstellt am: ${formatDatum(jetzt)} | ${fachSatz(fach, filter)}`,
		spalten: [
			'Titel',
			'Autor',
			{ text: 'Signatur', klasse: 'schmal' },
			{ text: 'Exemplare', klasse: 'schmal zahl' },
			{ text: 'Ausleihen', klasse: 'schmal zahl' }
		],
		zeilen: titel.map((t) => [
			t.titel,
			t.autor || '–',
			{ text: signaturenDerZeile(t), klasse: 'mono' },
			formatZahl(t.exemplare ?? 0),
			formatZahl(t.count ?? 0)
		])
	});
}
