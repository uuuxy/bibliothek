// utils/fehlbestandDruck.js
// Der Fehlbestand einer Inventur für den Druck: die Exemplare, die noch fehlen, in der
// Reihenfolge des Regals und mit einem Kästchen zum Abhaken.

import { aufgedruckteNummer } from './altsoftwareEtikett.js';
import { formatZahl, verbindeAngaben } from './format.js';

/**
 * @param {any[]} offene Die Exemplare, die noch fehlen, in der Reihenfolge des Berichts
 * @param {{ label?: string, gebucht: number }} bericht Name der Inventur und die Zahl der
 *   Exemplare, die sie als Verlust gebucht hat
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueFehlbestandListe(offene, { label = '', gebucht }) {
	const geklaert = gebucht - offene.length;
	return {
		titel: 'Fehlbestand',
		// Die Nebenzeile nennt, was nicht auf dem Blatt steht: Ein Blatt mit weniger Zeilen, als der
		// Bericht zählt, sähe sonst aus wie ein unvollständiger Ausdruck.
		nebenzeile: verbindeAngaben(
			label,
			`als Verlust gebucht: ${formatZahl(gebucht)}`,
			geklaert > 0 ? `bereits geklärt: ${formatZahl(geklaert)}` : '',
			`noch offen: ${formatZahl(offene.length)}`,
			'nach Signatur sortiert'
		),
		spalten: [
			{ kopf: 'Signatur', art: 'einzeilig' },
			{ kopf: 'Titel' },
			{ kopf: 'Autor' },
			{ kopf: 'Barcode', art: 'einzeilig' },
			{ kopf: 'Gefunden', art: 'kaestchen' }
		],
		zeilen: offene.map((e) => ({
			zellen: [e.signatur || '–', e.titel ?? '', e.autor ?? '', aufgedruckteNummer(e.barcode_id)]
		}))
	};
}
