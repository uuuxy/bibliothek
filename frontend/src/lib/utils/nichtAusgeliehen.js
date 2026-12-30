/**
 * Ein Scan bei offener Akte, nach dem das Buch nicht ausgeliehen ist: Es war auf jemand anderen
 * verbucht und ist dort zurückgegeben, oder es war abgeschrieben und ist wieder im Bestand. Beides
 * leiht bewusst nichts aus, das tut erst der nächste Scan. Oder jemand anderes hat es vorher
 * vorgemerkt und bekommt es. Die Zeile über dem Konto sagt es, bis der nächste Scan kommt: Die
 * Meldung unten verschwindet von selbst.
 */
import { abholfachSatz } from './abholfach.js';

/** @typedef {{ anlass: string, danach: string }} NichtAusgeliehen die zwei Teile der Zeile */
/** @typedef {{ vorname: string, nachname: string, klasse?: string }} Leser */

/** Bei wem ein fremdes Buch war, ob Schüler oder Kollege. @param {any} daten */
export const vorbesitzerName = (daten) =>
	daten.vorbesitzer ? `${daten.vorbesitzer.vorname} ${daten.vorbesitzer.nachname}` : 'unbekannt';

/**
 * Liegt das Buch jetzt für jemand anderen als den geladenen Leser bereit? Dann lehnt der Server den
 * nächsten Scan ab. Die Antwort nennt den Wartenden mit Name und Klasse.
 * @param {any} daten die Antwort auf den Scan
 * @param {Leser | null} leser
 */
export function wartetJemandAnderes(daten, leser) {
	if (!daten.has_vormerkung) return false;
	const name = `${leser?.vorname} ${leser?.nachname}`;
	return daten.vormerkung_user !== (leser?.klasse ? `${name}, ${leser.klasse}` : name);
}

/** @param {any} daten die Antwort auf den Scan */
function anlass(daten) {
	if (daten.fremdrueckgabe) {
		return `Fremdrückgabe: Buch war auf ${vorbesitzerName(daten)} verbucht und wurde dort zurückgegeben`;
	}
	return daten.type === 'abholfach'
		? 'Buch vorgemerkt: Es ist für jemand anderen reserviert'
		: 'Buch reaktiviert: Es ist wieder im Bestand';
}

/**
 * Die Zeile über dem Konto; dazwischen steht, auf wen nicht gebucht wurde.
 * @param {any} daten die Antwort auf den Scan
 * @param {Leser | null} leser
 * @returns {NichtAusgeliehen}
 */
export function nichtAusgeliehenZeile(daten, leser) {
	return {
		anlass: anlass(daten),
		danach: wartetJemandAnderes(daten, leser)
			? abholfachSatz(daten.vormerkung_user)
			: 'Erneut scannen, um es auszuleihen'
	};
}
