/**
 * Die Hinweise zu einem eben gescannten Buch an der Theke. Beim ausgegebenen Schulbuch: ein Buch, das
 * das Kind schon hat, ein Buch, das sonst niemand in der Klasse hat, und eine andere Auflage als in der
 * Klasse. Der Server prüft es nach der Buchung (internal/repository/buch_in_klasse.go,
 * auflagen_klasse.go); die Ausleihe ist gebucht. Dazu der Hinweis, der am Exemplar steht („1 CD hinten
 * im Buch“), bei Ausgabe und Rückgabe, und das Exemplar, das im Abholfach für das Kind lag und zurück
 * ins Regal muss, weil es ein anderes genommen hat. Die Zeilen stehen über dem Konto, bis die Theke
 * einen anderen Leser lädt (stores/omniboxHinweise.svelte.js) oder das Exemplar der Zeile wieder gescannt wird;
 * „jetzt zweimal“ gilt dem Buch über alle Auflagen und zählt mit, wenn das Kind eines davon zurückgibt.
 *
 * Satzzeichen nach M3 (Content design, Grammar and punctuation): ein einzelner Satz ohne Punkt,
 * mehrere Sätze mit Punkt; keine Klammer für einen Nachsatz, kein Gedankenstrich.
 */
import { regalfreigabeSatz } from './abholfach.js';
import { auflagenHinweisText } from './auflagenText.js';
import { anzahlText } from './format.js';

/**
 * `exemplar` ist die Kennung des Exemplars, beim reservierten seine Nummer. Beim doppelten ist es das Buch über
 * alle Auflagen (`werk_id`), dazu die Zahl und was der Satz sonst nennt.
 * @typedef {{ exemplar: string, art: 'doppelt' | 'klasse' | 'auflagen' | 'hinweis' | 'reserviert', text: string, anzahl?: number, vorname?: string, titel?: string }} AusgabeHinweis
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
 * Die Zeile zu einem Buch, das das Kind schon hat, mit der Zahl seiner Exemplare.
 * @param {string} exemplar das Buch über alle Auflagen
 * @param {string} vorname
 * @param {string} titel
 * @param {number} anzahl
 * @returns {AusgabeHinweis}
 */
export function doppeltHinweis(exemplar, vorname, titel, anzahl) {
	const oft = ['zweimal', 'dreimal', 'viermal'][anzahl - 2] ?? `${anzahl}-mal`;
	const text = `${vorname || 'Das Kind'} hat „${titel}“ jetzt ${oft}`;
	return { exemplar, art: 'doppelt', text, anzahl, vorname, titel };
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
		// Eine Antwort, die der Server vor seinem Update abgelegt hat, nennt weder Buch noch Zahl.
		const buch = daten.book?.werk_id || exemplar;
		liste.push(doppeltHinweis(buch, vorname ?? '', titel, daten.doppelt_anzahl ?? 2));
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
 * Die Hinweise, die nach einer Buchung stehen bleiben. Die des gebuchten Exemplars gehen: Es kam zurück
 * oder ging eben neu hinaus. „jetzt zweimal“ gilt dem Buch: Nach einer Ausleihe nennt die Antwort die
 * neue Zahl; gibt das Kind eines zurück, hat es eines weniger. Bei einer Fremdrückgabe hatte es das Buch nicht.
 * @param {AusgabeHinweis[]} liste
 * @param {any} daten Antwort von POST /api/action
 * @returns {AusgabeHinweis[]}
 */
export function nachDerBuchung(liste, { type, book, fremdrueckgabe }) {
	const rest = liste.filter((h) => h.exemplar !== book?.id && h.exemplar !== book?.barcode_id);
	if (type === 'ausleihe') return rest.filter((h) => h.exemplar !== book?.werk_id);
	if (type !== 'rueckgabe' || fremdrueckgabe) return rest;
	return rest.flatMap((h) => {
		if (h.exemplar !== book?.werk_id) return [h];
		const bleiben = (h.anzahl ?? 2) - 1;
		return bleiben > 1 ? [doppeltHinweis(h.exemplar, h.vorname ?? '', h.titel ?? '', bleiben)] : [];
	});
}
