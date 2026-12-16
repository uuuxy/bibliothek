// utils/wartenHilft.js
// Ob dieselbe Anfrage später gelingen kann.

/**
 * Wahr bei 5xx, 429 und 423 (gesperrt nach Inaktivität, bis jemand aufschließt): Dann helfen
 * Warten und ein neuer Versuch. Jede andere Ablehnung bekommt derselbe Auftrag wieder; das gehört
 * gesagt, ein Knopf „Erneut versuchen“ nicht angeboten.
 *
 * @param {number} status
 * @returns {boolean}
 */
export function wartenHilft(status) {
	return status >= 500 || status === 429 || status === 423;
}
