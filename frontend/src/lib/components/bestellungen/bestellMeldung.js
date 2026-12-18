// Die Meldung nach „Bestellung auslösen“: Je Topf geht eine Bestellung hinaus, gemeldet wird in
// einer Snackbar für alle, weil eine zweite die erste ersetzte.
import { anzahlText, verbindeSaetze } from '../../utils/format.js';

/**
 * Der Satz zur Bestellung eines Topfs: was der Server meldet und, wenn er sie nennt, die Zahl der
 * reservierten Barcodes.
 * @param {string} topf @param {string | undefined} meldung @param {number | undefined} menge
 */
export function topfSatz(topf, meldung, menge) {
	const info = menge == null ? '' : `${anzahlText(menge, 'Barcode', 'Barcodes')} reserviert`;
	return `${topf}: ${verbindeSaetze(meldung ?? 'Bestellung ausgelöst', info)}`;
}

/**
 * Die Sätze aller Töpfe in einer Meldung. Gingen mehrere Bestellungen hinaus, steht ihre
 * Gesamtzahl vorn: Sonst hält man die Zahl des ersten Topfs für die der ganzen Bestellung.
 * @param {{ satz: string, menge?: number }[]} meldungen
 */
export function bestellMeldung(meldungen) {
	const mengen = meldungen.flatMap((m) => m.menge ?? []);
	const summe = mengen.reduce((a, b) => a + b, 0);
	const gesamt = mengen.length > 1 ? `${anzahlText(summe, 'Exemplar', 'Exemplare')} bestellt` : '';
	return verbindeSaetze(gesamt, ...meldungen.map((m) => m.satz));
}
