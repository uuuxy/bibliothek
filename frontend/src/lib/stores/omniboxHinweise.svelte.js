// Die Zeilen unter dem Scanfeld der Theke: „nicht auf … gebucht“ (utils/nichtAusgeliehen.js) und die
// Hinweise zu gescannten Büchern (utils/ausgabeHinweise.js). Nur der Omnibox-Store lädt diese Datei
// (frontend-hygiene-omnibox-teile.test.js).

import { nachDerBuchung } from '../utils/ausgabeHinweise.js';

/** @typedef {import('../utils/ausgabeHinweise.js').AusgabeHinweis} AusgabeHinweis */

/** @param {{ leseLeser: () => any }} theke */
export function erzeugeOmniboxHinweise({ leseLeser }) {
	let nichtAusgeliehen = $state(
		/** @type {import('../utils/nichtAusgeliehen.js').NichtAusgeliehen | null} */ (null)
	);
	// Sie stehen über dem Konto, bis ein anderer Leser kommt: Beim Bücherstapel nähme sonst der
	// nächste Scan sie nach einer Sekunde.
	let zuBuechern = $state(/** @type {AusgabeHinweis[]} */ ([]));

	return /** @satisfies {object} */ ({
		get nichtAusgeliehen() {
			return nichtAusgeliehen;
		},
		set nichtAusgeliehen(v) {
			nichtAusgeliehen = v;
		},
		get zuBuechern() {
			return zuBuechern;
		},
		/** Vor jedem Scan. Ohne Konto, in der Schnellrückgabe, gehören die Hinweise zum Buch davor. */
		vorDemScan() {
			nichtAusgeliehen = null;
			if (!leseLeser()) zuBuechern = [];
		},
		/**
		 * Nach der Buchung eines Buchs: Seine alten Zeilen weichen den neuen.
		 * @param {any} daten Antwort von POST /api/action
		 * @param {AusgabeHinweis[]} neu
		 */
		nachDerBuchung(daten, neu) {
			zuBuechern = [...nachDerBuchung(zuBuechern, daten), ...neu];
		},
		/** Das Konto wechselt oder schließt, oder die Schnellrückgabe beginnt oder endet. */
		leereZuBuechern() {
			zuBuechern = [];
		}
	});
}
