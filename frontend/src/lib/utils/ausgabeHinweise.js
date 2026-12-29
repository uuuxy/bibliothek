/**
 * Die Hinweise zu einem eben gescannten Buch an der Theke. Beim ausgegebenen Schulbuch: ein Buch, das
 * das Kind schon hat, ein Buch, das sonst niemand in der Klasse hat, und eine andere Auflage als in der
 * Klasse. Der Server prüft es nach der Buchung (internal/repository/buch_in_klasse.go,
 * auflagen_klasse.go); die Ausleihe ist gebucht. Dazu der Hinweis, der am Exemplar steht („1 CD hinten
 * im Buch“), bei Ausgabe und Rückgabe, und das Exemplar, das im Abholfach für das Kind lag und zurück
 * ins Regal muss, weil es ein anderes genommen hat. Die Zeilen stehen über dem Konto, bis die Theke
 * einen anderen Leser lädt (stores/omniboxHinweise.svelte.js) oder das Exemplar der Zeile wieder gescannt wird;
 * „jetzt zweimal“ geht auch, wenn das Kind das andere Exemplar zurückgibt.
 *
 * Satzzeichen nach M3 (Content design, Grammar and punctuation): ein einzelner Satz ohne Punkt,
 * mehrere Sätze mit Punkt; keine Klammer für einen Nachsatz, kein Gedankenstrich.
 */
import { regalfreigabeSatz } from './abholfach.js';
import { auflagenHinweisText } from './auflagenText.js';
import { anzahlText } from './format.js';

/**
 * `exemplar` ist die Kennung des Exemplars, beim reservierten seine Nummer; `titel` steht beim doppelten.
 * @typedef {{ exemplar: string, art: 'doppelt' | 'klasse' | 'auflagen' | 'hinweis' | 'reserviert', text: string, titel?: string }} AusgabeHinweis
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
 * Der Hinweis, der am gescannten Exemplar steht (buecher_exemplare.hinweis), bei Ausgabe und Rückgabe.
 * @param {any} daten Antwort von POST /api/action
 * @returns {AusgabeHinweis[]} leer, wenn es keinen trägt
 */
export function hinweisAmBuch({ book }) {
	return book?.hinweis
		? [{ exemplar: book.id, art: 'hinweis', text: `„${book.titel}“: ${book.hinweis}` }]
		: [];
}

/**
 * Ob einer der Hinweise fragt, ob das Buch das richtige ist: Dann blitzt es orange, und wartende Scans
 * halten an. Der Hinweis am Buch und das reservierte Exemplar ändern an der Ausleihe nichts.
 * @param {AusgabeHinweis[]} liste
 */
export function stelltAusleiheInFrage(liste) {
	return liste.some((h) => h.art !== 'hinweis' && h.art !== 'reserviert');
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
		liste.push({ exemplar, art: 'doppelt', titel, text: doppeltHinweisText(vorname ?? '', titel) });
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
	liste.push(...hinweisAmBuch(daten));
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

/**
 * Die Hinweise, nachdem das Kind ein Buch zurückgegeben hat. „jetzt zweimal“ trägt das zuletzt
 * ausgeliehene Exemplar; kommt stattdessen ein anderes desselben Titels, geht dafür eine Zeile. Verglichen
 * wird der Titel, wie er im Satz steht: Die andere Auflage ist im Katalog ein eigener Eintrag.
 * @param {AusgabeHinweis[]} liste
 * @param {{ id?: string, barcode_id?: string, titel?: string }} [buch]
 */
export function nachRueckgabe(liste, buch) {
	const rest = ohneExemplar(liste, buch);
	if (liste.some((h) => h.art === 'doppelt' && h.exemplar === buch?.id)) return rest;
	const stelle = rest.findIndex((h) => h.art === 'doppelt' && h.titel === buch?.titel);
	return rest.filter((_, i) => i !== stelle);
}
