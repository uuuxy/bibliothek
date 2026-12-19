// Was die Theke sagt, wenn kein Buch und kein Ausweis die Nummer trägt.

import { dekodiereAltsoftwareEtikett } from './altsoftwareEtikett.js';
import { verbindeSaetze } from './format.js';
import { isbnFormen } from './isbnFormen.js';

/**
 * Meint dieser getippte Text die Nummer eines Buchs oder Ausweises? Eine ISBN sucht einen Titel.
 * @param {string} text
 */
export function istGetippteNummer(text) {
	return /^\d+$/.test(text) && isbnFormen(text).length === 0;
}

/**
 * Der Grund zu einer Nummer, die niemand trägt. Ein Etikett aus der bisherigen Bibliothekssoftware
 * codiert eine andere Nummer, als darauf gedruckt ist; genannt wird die gedruckte. Der Strichcode des
 * Verlags ist keine falsche Nummer, sondern der falsche Strichcode.
 * @param {string} nummer wie gescannt oder getippt
 * @returns {string}
 */
export function satzZurUnbekanntenNummer(nummer) {
	if (/^97[89]\d{10}$/.test(nummer)) {
		return verbindeSaetze(
			`„${nummer}“ ist die ISBN vom Verlag`,
			'Scanne das Etikett der Bibliothek'
		);
	}
	return `Nummer „${dekodiereAltsoftwareEtikett(nummer) ?? nummer}“ wurde nicht gefunden`;
}
