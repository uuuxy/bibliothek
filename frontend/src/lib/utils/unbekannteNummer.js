// Was die Theke tut und sagt, wenn kein Buch und kein Ausweis die Nummer trägt.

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
 * Ist der Text die ganze Ausweisnummer, mit oder ohne die Buchstaben davor? „10011“ und „a 10011“
 * meinen A-10011, nicht aber A-110011 oder A-10011-2.
 * @param {string} text
 * @param {string | null | undefined} ausweis
 */
function istGanzeAusweisnummer(text, ausweis) {
	const [getippt, hinterlegt] = [text, ausweis ?? ''].map((nummer) =>
		nummer.toUpperCase().replace(/^(\p{L}+)[\s-]*/u, '$1')
	);
	return getippt === hinterlegt || getippt === hinterlegt.replace(/^\p{L}+/u, '');
}

/**
 * Der eine Leser, den Enter auf getipptem Text meint, sonst null. Ein Name meint ihn, wenn die Liste
 * nur ihn zeigt. Ziffern ohne ein Wort daneben stehen nur in Ausweisnummern, und die Suche findet auch
 * einen Teil davon: Das Konto eines anderen öffnete sich, und das nächste Buch ginge auf ihn.
 * @param {string} text
 * @param {{ students: any[], books: any[] }} treffer
 */
export function gemeinterLeser(text, { students, books }) {
	const istNummer = /\d/.test(text) && !/\p{L}{2}/u.test(text);
	const infrage = istNummer
		? students.filter((leser) => istGanzeAusweisnummer(text, leser.barcode_id))
		: students;
	return infrage.length === 1 && (istNummer || books.length === 0) ? infrage[0] : null;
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
