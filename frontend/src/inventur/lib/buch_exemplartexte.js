// Standort und Hinweis beim Scannen stehen an den Exemplaren. Die Titelmaske zeigt den Wert, wenn alle
// denselben tragen, und ein geänderter gilt beim Speichern für alle.

import { uebernimmGespeichert } from './buch_felder.js';
import { gemeinsamerWert } from '../../lib/utils/exemplarwerte.js';

/** Das Feld der Maske und die Liste im Einzelabruf, aus der es sich füllt.
 *  @type {{ feld: import('../../lib/utils/exemplarwerte.js').Exemplarwert, liste: string }[]} */
const TEXTE = [
	{ feld: 'standort', liste: 'standorte' },
	{ feld: 'hinweis', liste: 'hinweise' }
];

/**
 * Belegt die Felder beim Öffnen des Titels.
 * @param {any} formular
 */
export function belegeExemplartexte(formular) {
	for (const { feld, liste } of TEXTE) {
		formular[feld] = gemeinsamerWert(formular[liste], formular.stock, feld);
	}
}

/**
 * Übernimmt den neuen Stand, nachdem die Maske den Bestand nachgeladen hat: Der Text unter den Feldern
 * zählt die Exemplare je Wert, und mit dem alten Stand zählte er ein gelöschtes mit und meldete
 * „Verschieden“, wo alle denselben tragen. Ein geändertes Feld behält seine Eingabe. Eine Liste, die der
 * Server nicht nennt, ist leer.
 * @param {any} formular
 * @param {any} titel die Antwort des Einzelabrufs
 */
export function uebernimmExemplartexte(formular, titel) {
	for (const { feld, liste } of TEXTE) {
		const unberuehrt = formular[feld] === formular.geladen?.[feld];
		const werte = titel[liste] ?? [];
		uebernimmGespeichert(formular, liste, werte);
		if (unberuehrt) uebernimmGespeichert(formular, feld, gemeinsamerWert(werte, titel.stock, feld));
	}
}
