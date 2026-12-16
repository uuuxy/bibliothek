// Das Eigentum eines Exemplars, wie die Exemplarkarte es nennt (docs/OFFEN.md 4.24, Stufe 3).
//
// Wert und Herkunft kommen fertig vom Server (repository.ExemplarTopfSQL und
// exemplarTopfHerkunftSQL) — hier wird nichts abgeleitet, nur benannt. Dieselben Wörter wie im
// Warenkorb und im Topf-Dialog der Bestellung (bestellungen/mittel.js).

import { MITTEL } from '../bestellungen/mittel.js';

/**
 * @typedef {{ eigentum?: string, eigentum_herkunft?: string, altsoftware_eigentumsvermerk?: string }} MitEigentum
 */

/**
 * Die Zeile „Eigentum: …" der Karte, zerlegt in Wert und Herkunft. Leer, wenn der Server kein
 * Eigentum geliefert hat (ältere Antwort) — dann zeigt die Karte keine Zeile statt einer
 * erfundenen.
 * @param {MitEigentum} ex
 * @returns {{ wer: string, herkunft: string } | null}
 */
export function eigentumZeile(ex) {
	const eintrag = MITTEL[/** @type {'land' | 'schultraeger' | 'spende'} */ (ex.eigentum)];
	if (!eintrag) return null;
	const vermerk = ex.altsoftware_eigentumsvermerk ?? '';
	let herkunft;
	switch (ex.eigentum_herkunft) {
		case 'altsoftware':
			herkunft = vermerk
				? `laut der bisherigen Bibliothekssoftware: „${vermerk}“`
				: 'laut der bisherigen Bibliothekssoftware';
			break;
		case 'hand':
			herkunft = 'von Hand gesetzt';
			break;
		case 'bestellung':
			herkunft = 'aus der Bestellung';
			break;
		default:
			herkunft =
				ex.eigentum === 'land' ? 'Vorgabe, weil Lernmittel' : 'Vorgabe, weil kein Lernmittel';
	}
	// Ein Wortlaut aus der bisherigen Bibliothekssoftware, der das Eigentum nicht gesetzt hat (oder später von Hand geändert
	// wurde), steht dahinter: Die Bücherei sieht, was in der bisherigen Bibliothekssoftware stand.
	if (vermerk && ex.eigentum_herkunft !== 'altsoftware') {
		herkunft += ` · laut der bisherigen Bibliothekssoftware: „${vermerk}“`;
	}
	return { wer: eintrag.traeger, herkunft };
}
