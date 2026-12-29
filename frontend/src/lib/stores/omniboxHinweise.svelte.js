// Die Zeilen unter dem Scanfeld der Theke: „nicht auf … gebucht“ (utils/nichtAusgeliehen.js) und die
// Hinweise zu gescannten Büchern (utils/ausgabeHinweise.js). Nur der Omnibox-Store lädt diese Datei
// (frontend-hygiene-omnibox-teile.test.js).

import { nachRueckgabe, ohneExemplar } from '../utils/ausgabeHinweise.js';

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
		 * @param {{ id?: string, barcode_id?: string, titel?: string } | undefined} buch
		 * @param {AusgabeHinweis[]} neu
		 * @param {boolean} [zurueckgegeben] Der Leser an der Theke hatte es und gab es zurück
		 */
		nachDerBuchung(buch, neu, zurueckgegeben = false) {
			const bleibt = zurueckgegeben ? nachRueckgabe : ohneExemplar;
			zuBuechern = [...bleibt(zuBuechern, buch), ...neu];
		},
		/** Das Konto wechselt oder schließt, oder die Schnellrückgabe beginnt oder endet. */
		leereZuBuechern() {
			zuBuechern = [];
		}
	});
}
