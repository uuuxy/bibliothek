/**
 * Die Hinweise zu einem eben ausgegebenen Buch an der Theke. Beim Schulbuch: ein Buch, das das Kind
 * schon hat, ein Buch, das sonst niemand in der Klasse hat, und eine andere Auflage als in der Klasse.
 * Der Server prüft es nach der Buchung (internal/repository/buch_in_klasse.go, auflagen_klasse.go); die
 * Ausleihe ist gebucht. Dazu das Exemplar, das im Abholfach für das Kind lag und zurück ins Regal
 * muss, weil es ein anderes genommen hat. Die Zeilen stehen über dem Konto, bis die Theke einen
 * anderen Leser lädt (stores/omnibox.svelte.js) oder das Exemplar der Zeile wieder gescannt wird.
 *
 * Satzzeichen nach M3 (Content design, Grammar and punctuation): ein einzelner Satz ohne Punkt,
 * mehrere Sätze mit Punkt; keine Klammer für einen Nachsatz, kein Gedankenstrich.
 */
import { regalfreigabeSatz } from './abholfach.js';
import { auflagenHinweisText } from './auflagenText.js';
import { anzahlText } from './format.js';

/**
 * `exemplar` ist die Kennung des Exemplars, beim reservierten seine Nummer.
 * @typedef {{ exemplar: string, art: 'doppelt' | 'klasse' | 'auflagen' | 'reserviert', text: string }} AusgabeHinweis
 */

/**
 * Der Satz zu einem Buch, das sonst niemand in der Klasse hat. Die Zahlen nennen, woran es das
 * Programm misst: an den Kindern, die ihre Schulbücher für das Schuljahr schon haben.
 * @param {{ klasse: string, mit_buechern: number, kinder: number }} h
 * @param {string} titel
 */
export function klassenHinweisText(h, titel) {
	return `„${titel}“ hat sonst niemand in der ${h.klasse}. ${h.mit_buechern} von ${anzahlText(h.kinder, 'Kind', 'Kindern')} ${h.mit_buechern === 1 ? 'hat seine' : 'haben ihre'} Schulbücher schon.`;
}

/**
 * Der Satz zu einem Buch, das das Kind schon hat.
 * @param {string} vorname
 * @param {string} titel
 */
export function doppeltHinweisText(vorname, titel) {
	return `${vorname || 'Das Kind'} hat „${titel}“ jetzt zweimal`;
}

/**
 * Die Hinweise einer Ausleihe in der Antwort von POST /api/action, in der Reihenfolge, in der die
 * Theke sie zeigt: das sichere Versehen zuerst.
 * @param {any} daten
 * @param {string} [vorname] der Leser an der Theke
 * @returns {AusgabeHinweis[]}
 */
export function ausgabeHinweiseAus(daten, vorname) {
	const exemplar = daten.book?.id ?? '';
	const titel = daten.book?.titel ?? '';
	/** @type {AusgabeHinweis[]} */
	const liste = [];
	if (daten.doppelt_hinweis) {
		liste.push({ exemplar, art: 'doppelt', text: doppeltHinweisText(vorname ?? '', titel) });
	}
	if (daten.klassen_hinweis) {
		liste.push({ exemplar, art: 'klasse', text: klassenHinweisText(daten.klassen_hinweis, titel) });
	}
	if (daten.auflagen_hinweis) {
		liste.push({
			exemplar,
			art: 'auflagen',
			text: auflagenHinweisText(daten.auflagen_hinweis, titel)
		});
	}
	// Bleibt es für den Nächsten im Abholfach, ist nichts zu tun; das sagt die Meldung.
	if (daten.regalfreigabe_barcode && !daten.abholfach_jetzt_fuer) {
		liste.push({
			exemplar: daten.regalfreigabe_barcode,
			art: 'reserviert',
			text: regalfreigabeSatz(daten)
		});
	}
	return liste;
}

/**
 * Die Hinweise ohne die eines Exemplars: Es kam zurück oder ging eben neu hinaus.
 * @param {AusgabeHinweis[]} liste
 * @param {{ id?: string, barcode_id?: string }} [buch]
 */
export function ohneExemplar(liste, buch) {
	return liste.filter((h) => h.exemplar !== buch?.id && h.exemplar !== buch?.barcode_id);
}
