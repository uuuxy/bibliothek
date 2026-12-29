// Was der Dialog „Status ändern“ der Buchakte dem Server schickt und was er danach an der Karte ändert.
// Gerechnet wird hier nichts: Ersatzwert und Bestand stehen in der Antwort.

import { formatEuro } from '../../utils/format.js';

/** @typedef {{ status: string, notiz: string, hinweis: string, abwertung: number | string }} Eingabe */

/**
 * Der Rumpf für PUT /api/buecher/exemplare/{id}/status.
 * @param {any} ex das Exemplar der Karte
 * @param {Eingabe} eingabe
 * @param {{ ist_ausleihbar: boolean, ist_ausgesondert: boolean, hinweis: string }} vorher beim Öffnen
 * @returns {Record<string, any>}
 */
export function statusRumpf(ex, eingabe, { hinweis: hinweisVorher, ...bisher }) {
	const verfuegbar = eingabe.status === 'Verfügbar';
	// „Verfügbar" leert die Notiz, den Grund der Sperre. War das Exemplar schon verfügbar, zeigt der
	// Dialog die Notiz nicht, und sie bleibt wie am Server.
	const notizVerfuegbar = bisher.ist_ausleihbar ? ex.zustand_notiz || '' : '';
	/** @type {Record<string, any>} */
	const rumpf = {
		ist_ausleihbar: verfuegbar,
		ist_ausgesondert: eingabe.status === 'Verloren',
		zustand_notiz: verfuegbar ? notizVerfuegbar : eingabe.notiz.trim(),
		bisher
	};
	// Der Hinweis reist nur geändert mit: Hat ihn die Titelmaske inzwischen für alle Exemplare gesetzt,
	// schriebe der Dialog sonst den alten darüber.
	const hinweis = eingabe.hinweis.trim();
	if (hinweis !== hinweisVorher) rumpf.hinweis = hinweis;
	// Der Grad reist nur mit, wenn wir wissen, was drinstand, oder wenn hier etwas eingetragen ist.
	// Hätte eine alte Antwort das Feld nicht geliefert, wäre die 0 aus dem Startwert sonst eine stille
	// Löschung eines erfassten Schadens; ein fehlendes Feld lässt der Server unangetastet.
	const grad = Number(eingabe.abwertung);
	const bekannt = typeof ex.zustand_abwertung_prozent === 'number';
	if (Number.isFinite(grad) && (bekannt || grad !== 0)) rumpf.zustand_abwertung_prozent = grad;
	return rumpf;
}

/**
 * Überträgt das Gespeicherte auf das Exemplar der Karte.
 * @param {any} ex
 * @param {Record<string, any>} rumpf was der Dialog geschickt hat
 * @param {Record<string, any>} antwort
 */
export function uebernimmStatus(ex, rumpf, antwort) {
	for (const [feld, wert] of Object.entries(rumpf)) if (feld !== 'bisher') ex[feld] = wert;
	// Ob das Exemplar jetzt zum Bestand zählt, sagt der Server: Freigeben und Aussondern holen ein
	// bestelltes Exemplar aus dem Zulauf.
	if (typeof antwort.im_bestand === 'boolean') ex.im_bestand = antwort.im_bestand;
	if (typeof antwort.ersatzwert === 'number') {
		ex.ersatzwert = antwort.ersatzwert;
		ex.ersatzwert_herleitung = antwort.ersatzwert_herleitung ?? '';
		// Die Auskunft „liegt ein Preis zugrunde?" geht mit. Bliebe die alte stehen, zeigte die Karte
		// eine Zeile, die zur neuen Zahl nicht passt, oder ließe sie weg, obwohl es jetzt eine gibt.
		ex.ersatzwert_bekannt = antwort.ersatzwert_bekannt === true;
	}
}

/**
 * Der Satz nach dem Speichern. Kommt ein verlorenes Buch zurück, endet seine Forderung wie an der
 * Theke, und der Satz nennt sie.
 * @param {{ stornierte_forderungen?: number, stornierter_betrag?: number }} antwort
 */
export function gespeichertSatz(antwort) {
	const n = Number(antwort.stornierte_forderungen) || 0;
	const betrag = formatEuro(antwort.stornierter_betrag);
	if (n === 0) return 'Status erfolgreich gespeichert';
	if (n === 1) return `Status gespeichert, die Forderung über ${betrag} ist storniert`;
	return `Status gespeichert, ${n} Forderungen über zusammen ${betrag} sind storniert`;
}
