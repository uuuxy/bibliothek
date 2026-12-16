// Der Nachlass vor dem Bestellen, gerechnet wie im Server: der Preis je Exemplar auf den Cent
// gerundet (betrag.Cent.NachNachlass), die Summe je Zeile, einmal für die ganze Zeile gerundet
// (betrag.Cent.ZeileNachNachlass); ein halber Cent rundet auf. Beide Seiten prüfen dieselben Fälle
// (internal/pkg/betrag/testdata/nachlass.json), damit Warenkorb und Bestellung dieselbe Summe nennen.

/**
 * Der Satz, mit dem eine Bestellung aus diesem Topf beim Lieferanten rechnet. Welcher Topf welchen
 * Satz nimmt, sagt der Server (repository.Lieferant.NachlassJeTopf). Ohne Lieferant oder Satz null.
 * @param {{ nachlass_je_topf?: Record<string, number> } | null | undefined} lieferant
 * @param {string} mittel
 * @returns {number | null}
 */
export function nachlassFuer(lieferant, mittel) {
	const satz = lieferant?.nachlass_je_topf?.[mittel];
	return typeof satz === 'number' ? satz : null;
}

/**
 * Ein Ladenpreis in Euro nach dem Nachlass, in ganzen Cent.
 * @param {number} preis @param {number} satz
 */
export function nettoCent(preis, satz) {
	const cent = Math.round(preis * 100);
	return Math.floor((cent * (100 - satz) + 50) / 100);
}

/**
 * Der Betrag einer Zeile nach dem Nachlass, in ganzen Cent: Menge mal Ladenpreis in Euro, einmal
 * gerundet.
 * @param {number} preis @param {number} menge @param {number} satz
 */
export function zeileCent(preis, menge, satz) {
	const cent = Math.round(preis * 100);
	return Math.floor((cent * menge * (100 - satz) + 50) / 100);
}

/**
 * Die Summe der Positionen nach dem Nachlass, in Euro: die Beträge der Zeilen zusammen.
 * @param {{ menge: number, preis: number | string }[]} positionen
 * @param {number} satz
 */
export function summeNachNachlass(positionen, satz) {
	return positionen.reduce((s, p) => s + zeileCent(Number(p.preis) || 0, p.menge, satz), 0) / 100;
}
