// utils/listenDruck.js
// Druckt eine Liste oder Zettel, wie die Seite sie zeigt: Ausleiher eines Titels, Mahnliste,
// Fehlbestand einer Inventur, Bücherliste, Fächer der Statistik, Reservierungen, Klassensätze und
// Meldungen.
//
// Die Seite liefert Überschrift, Spalten und Zeilen; das Blatt setzt der Server
// (internal/pdf/liste.go), damit es Kopf, Schrift und Fußzeile mit allen anderen teilt.

import { apiFetch, leseApiFehler } from '../apiFetch.js';
import { snackbars } from '../stores/snackbars.svelte.js';
import { fehlertext } from './fehlertext.js';
import { PDF_BLOCKIERT, zeigePdf } from './pdfImFenster.js';

/** So ordnet eine gedruckte Liste: deutsch, Zahlen nach ihrem Wert (9A vor 10R). */
export const ORDNUNG = new Intl.Collator('de', { numeric: true });

/**
 * @typedef {{ kopf: string, art?: 'einzeilig' | 'zahl' | 'frist' | 'kaestchen' }} Spalte
 *   Ohne `art` läuft der Text um. einzeilig: die Spalte nimmt die Breite ihres Inhalts; zahl: am
 *   rechten Rand; frist: in einer überfälligen Zeile rot; kaestchen: leer, zum Abhaken mit dem
 *   Stift.
 */

/**
 * @typedef {{ gruppe: string } | { zellen: string[], ueberfaellig?: boolean }} Zeile
 *   `gruppe` ist eine Zwischenüberschrift über die ganze Breite.
 */

/** @typedef {{ titel: string, nebenzeile: string, spalten: Spalte[], zeilen: Zeile[] }} Liste */

/**
 * @typedef {{ fuer: string, titel: string, zeilen: string[] }} Zettel
 *   Ein Blatt für einen zurückgelegten Stapel: `fuer` steht groß oben (die Klasse), `titel`
 *   darunter; leere Zeilen fallen weg.
 */

/** @param {string} adresse @param {object} rumpf @returns {Promise<boolean>} */
async function drucke(adresse, rumpf) {
	try {
		const antwort = await zeigePdf(() =>
			apiFetch(adresse, { method: 'POST', body: JSON.stringify(rumpf) })
		);
		if (antwort?.ok) return true;
		if (antwort) {
			const grund = await leseApiFehler(antwort, 'Das Blatt ließ sich nicht drucken');
			snackbars.addToast(grund, 'error');
		} else {
			snackbars.addToast(PDF_BLOCKIERT, 'warning');
		}
	} catch (e) {
		snackbars.addToast(fehlertext(e), 'error');
	}
	return false;
}

/**
 * Öffnet die Liste als PDF in einem Tab. Woran es scheitert, sagt eine Snackbar.
 * @param {Liste} liste
 * @returns {Promise<boolean>} true, wenn das Blatt offen ist
 */
export const druckeListe = (liste) => drucke('/api/print/liste', liste);

/**
 * Öffnet je Zettel ein Blatt, alle in einem PDF.
 * @param {Zettel[]} zettel
 * @returns {Promise<boolean>} true, wenn die Blätter offen sind
 */
export const druckeZettel = (zettel) => drucke('/api/print/zettel', { zettel });
