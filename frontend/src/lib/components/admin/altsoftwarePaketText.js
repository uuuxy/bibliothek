// altsoftwarePaketText.js — was die Übernahme aus Altsoftware über ihr Ergebnis sagt. Reiner Text aus den
// Zahlen des Servers, getrennt von der Ansicht (AltsoftwarePaket.svelte).

import { anzahlText, formatZahl, formatZeitpunkt, verbindeSaetze } from '../../utils/format.js';

/**
 * @typedef {{ probelauf: boolean, beendet: string, erstellt: string, meldung: string,
 *   vollstaendig: boolean, titel: number, exemplare: number, exemplare_bestellt: number,
 *   exemplare_gesperrt: number, exemplare_bedarf: number, exemplare_ohne_titel: number,
 *   schueler: number, kollegium: number, leser_gesperrt: number, leser_leer: number,
 *   fotos: number, fotos_fehlen: number, ausleihen: number, ausleihen_fehlen: number,
 *   warnungen: number, fehler: number }} PaketErgebnis
 * @typedef {{ laeuft: boolean, probelauf: boolean, schritt: string, ergebnis: PaketErgebnis | null,
 *   leer: boolean }} PaketStand
 */

/**
 * Die Überschrift über dem Ergebnis: ob geprobt oder übernommen wurde und wann.
 * @param {PaketErgebnis} e
 */
export function ergebnisTitel(e) {
	const wann = formatZeitpunkt(e.beendet);
	return e.probelauf ? `Probelauf am ${wann}: Das käme an` : `Übernommen am ${wann}`;
}

/** @param {number} n @param {string} text */
const wenn = (n, text) => (n > 0 ? text : '');

/**
 * Die Zeilen des Ergebnisses: je Sache die Zahl und darunter, was dazu zu wissen ist.
 * @param {PaketErgebnis} e
 * @returns {{ titel: string, zusatz: string }[]}
 */
export function ergebnisZeilen(e) {
	return [
		{
			titel: `${anzahlText(e.titel, 'Titel', 'Titel')} und ${anzahlText(e.exemplare, 'Exemplar', 'Exemplare')}`,
			zusatz: verbindeSaetze(
				wenn(
					e.exemplare_bestellt,
					`${formatZahl(e.exemplare_bestellt)} bestellt, sie stehen im Wareneingang`
				),
				wenn(
					e.exemplare_gesperrt,
					`${formatZahl(e.exemplare_gesperrt)} gesperrt, der Grund steht an der Buchakte`
				),
				wenn(
					e.exemplare_bedarf,
					`Nicht dabei: ${formatZahl(e.exemplare_bedarf)} nur als Bedarf erfasst`
				),
				wenn(
					e.exemplare_ohne_titel,
					`Nicht dabei: ${formatZahl(e.exemplare_ohne_titel)} ohne Titel in Altsoftware`
				)
			)
		},
		{
			titel: `${anzahlText(e.schueler, 'Schüler', 'Schüler')} und ${formatZahl(e.kollegium)} im Kollegium`,
			zusatz: verbindeSaetze(
				wenn(e.leser_gesperrt, `${formatZahl(e.leser_gesperrt)} gesperrt wie in Altsoftware`),
				wenn(e.leser_leer, `Nicht dabei: ${formatZahl(e.leser_leer)} ohne Namen`)
			)
		},
		{
			titel: anzahlText(e.fotos, 'Foto', 'Fotos'),
			zusatz: wenn(e.fotos_fehlen, `${formatZahl(e.fotos_fehlen)} nicht übernommen`)
		},
		{
			titel: anzahlText(e.ausleihen, 'Ausleihe', 'Ausleihen'),
			zusatz: wenn(e.ausleihen_fehlen, `${formatZahl(e.ausleihen_fehlen)} nicht übernommen`)
		},
		{
			titel: `${anzahlText(e.fehler, 'Fehler', 'Fehler')} und ${anzahlText(e.warnungen, 'Warnung', 'Warnungen')}`,
			zusatz:
				'Ein Fehler heißt: Der Datensatz fehlt. Eine Warnung heißt: Er ist da, aber angepasst, etwa ohne eine ungültige ISBN.'
		}
	];
}

/**
 * Woran der Lauf gerade arbeitet.
 * @param {PaketStand} s
 */
export function laufText(s) {
	const lauf = s.probelauf ? 'Der Probelauf läuft' : 'Die Übernahme läuft';
	return s.schritt ? `${lauf}: ${s.schritt}` : lauf;
}
