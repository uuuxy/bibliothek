// Welches Exemplar eines Titels eine Eingabe im Nummernfeld des Etikettendrucks meint.
import { aufgedruckteNummer, dekodiereAltsoftwareEtikett } from '../../utils/altsoftwareEtikett.js';
import { ohnePruefzeichen } from '../../utils/code39Pruefzeichen.js';

/** @typedef {{ barcode_id?: string | null, lmf_barcode?: string | null }} Nummern */

/**
 * Die Nummern, unter denen das Nummernfeld ein Exemplar findet: seine eigene und ein altes
 * LMF-Etikett, klein geschrieben. Groß und klein zählen nicht: Das Feld sucht nur Nummern eines
 * Titels.
 * @param {Nummern} exemplar
 * @returns {string[]}
 */
function nummernDes(exemplar) {
	return [exemplar.barcode_id, exemplar.lmf_barcode]
		.filter((nummer) => !!nummer)
		.map((nummer) => String(nummer).toLowerCase());
}

/**
 * Steht der Text in einer Nummer des Exemplars? Ziffern gelten der Nummer, die auf einem alten
 * Etikett gedruckt ist: Dahinter steht im Strichcode die Bibliotheksnummer, und die träfe jedes
 * übernommene Buch (am Server druck.etikettenSuche).
 * @param {Nummern} exemplar
 * @param {string} text klein geschrieben
 */
export function traegtText(exemplar, text) {
	const barcode = /^[1-9]\d{0,5}$/.test(text)
		? aufgedruckteNummer(exemplar.barcode_id)
		: exemplar.barcode_id;
	return nummernDes({ ...exemplar, barcode_id: barcode }).some((nummer) => nummer.includes(text));
}

/**
 * Das Exemplar zu einem Scan nach der Regel der Theke (am Server service.ExemplarKandidaten und
 * FindeExemplar): der Scan, das zurückgerechnete Etikett aus der bisherigen Bibliothekssoftware, dann der Scan ohne
 * Prüfzeichen, jeder Kandidat gegen die Nummer und ein altes LMF-Etikett. Zuletzt gilt die getippte Nummer
 * eines alten Etiketts, wenn nur ein Exemplar sie trägt. Ein Teil trifft nichts.
 * @template {Nummern} T
 * @param {T[]} exemplare
 * @param {string} scan schon durch normalisiereScan
 * @returns {T | undefined}
 */
export function exemplarZumScan(exemplare, scan) {
	for (const kandidat of [scan, dekodiereAltsoftwareEtikett(scan), ohnePruefzeichen(scan)]) {
		const gesucht = kandidat?.toLowerCase();
		const exemplar = gesucht ? exemplare.find((e) => nummernDes(e).includes(gesucht)) : undefined;
		if (exemplar) return exemplar;
	}
	const gedruckt = exemplare.filter((e) => aufgedruckteNummer(e.barcode_id) === scan);
	return gedruckt.length === 1 ? gedruckt[0] : undefined;
}
