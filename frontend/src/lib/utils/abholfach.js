import { aufgedruckteNummer } from './altsoftwareEtikett.js';

/**
 * Wohin ein zurückgegebenes Buch gehört, auf das jemand wartet. Wie der Hinweis der Inventur
 * (internal/api/inventurlauf/inventur_rueckgabe.go).
 * @param {string | undefined} fuer Name und Klasse, leer ohne
 */
export function abholfachSatz(fuer) {
	const fuerWen = fuer ? ` für ${fuer}` : '';
	return `Reserviert${fuerWen}: nicht ins Regal stellen, ins Abholfach legen`;
}

/**
 * Was mit dem reservierten Exemplar geschieht, wenn jemand ein anderes aus dem Regal genommen hat: Es muss
 * zurück ins Regal; wartet ein anderer, hat der Server es ihm zugeteilt. Leer ohne reserviertes.
 * @param {{ regalfreigabe_barcode?: string, abholfach_jetzt_fuer?: string }} daten
 */
export function regalfreigabeSatz(daten) {
	if (!daten.regalfreigabe_barcode) return '';
	const wohin = daten.abholfach_jetzt_fuer
		? `bleibt im Abholfach, jetzt für ${daten.abholfach_jetzt_fuer}`
		: 'zurück ins Regal räumen';
	return `Reserviertes Exemplar ${aufgedruckteNummer(daten.regalfreigabe_barcode)} ${wohin}`;
}
