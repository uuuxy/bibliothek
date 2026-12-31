// Enter an der Theke: Aus dem Text im Feld wird ein Auftrag für die Reihe. Ein Scan leert das Feld
// sofort, denn der nächste wartet nicht. Getipptes bleibt bis zur Antwort stehen: Kennt der Server es
// nicht als Nummer, ist es eine Suche. Nur der Omnibox-Store lädt diese Datei
// (frontend-hygiene-omnibox-teile.test.js); das Feld, die Suche und die Reihe reicht er herein.

import { normalisiereScan } from '../utils/scanEinordnen.js';
import {
	gemeinterLeser,
	istGetippteNummer,
	satzZurUnbekanntenNummer
} from '../utils/unbekannteNummer.js';

/** @typedef {import('./omniboxReihe.svelte.js').Auftrag} Auftrag */

/**
 * @param {{
 *   leseEingabe: () => string,
 *   setzeEingabe: (text: string) => void,
 *   suche: ReturnType<typeof import('./omniboxSuche.svelte.js').erzeugeOmniboxSuche>,
 *   reiheEin: (auftrag: Auftrag) => Promise<void>,
 *   wackle: () => void,
 *   melde: (message: string, type?: import('./snackbars.svelte.js').ToastTyp) => void
 * }} theke
 */
export function erzeugeOmniboxEingabe({
	leseEingabe,
	setzeEingabe,
	suche,
	reiheEin,
	wackle,
	melde
}) {
	// Hat ein Handscanner den Text getippt, dessen Enter gerade kommt (scanOhneFokus.js)?
	let vomScanner = false;
	// Getippter Text, der im Feld auf die Antwort wartet. Steht dort ein anderer, tippt jemand weiter
	// oder scannt.
	let wartet = '';
	/** @param {string} q */
	const stehtNoch = (q) => leseEingabe() === wartet && normalisiereScan(wartet) === q;

	/**
	 * Haupt-Scan-Aktion. `absicht` nur, wenn der Aufrufer sie kennt (gibZurueck); ein Scan im Feld
	 * lässt sie offen.
	 * @param {Event | null} [e] das Abschicken des Felds; ohne Ereignis hat niemand getippt
	 * @param {(() => void) | null} [reloadProfileCb]
	 * @param {boolean} [overrideBlock]
	 * @param {boolean} [confirmedChecklist]
	 * @param {'ausleihe' | 'rueckgabe' | null} [absicht]
	 */
	async function fuehreAktionAus(
		e,
		reloadProfileCb,
		overrideBlock = false,
		confirmedChecklist = false,
		absicht = null
	) {
		if (e) e.preventDefault();

		// Einmal vereinheitlichen, gleich am Anfang: Dann gilt derselbe Wert für den Versand, den
		// Schnappschuss und die Einordnung ohne Netz.
		const q = normalisiereScan(leseEingabe());
		if (!q) return;

		const getippt = !!e && !vomScanner;
		if (getippt) {
			wartet = leseEingabe();
			// Markiert, damit ein Scan den Text ersetzt, statt sich anzuhängen.
			/** @type {HTMLInputElement | null} */ (document.getElementById('omnibox-input'))?.select();
		} else {
			suche.leere();
		}
		await reiheEin({ q, reloadProfileCb, overrideBlock, confirmedChecklist, absicht, getippt });
		if (stehtNoch(q)) suche.leere();
	}

	/**
	 * Der Server kennt die Eingabe nicht als Nummer. Ein Scan ist damit gescheitert, eine getippte
	 * Nummer auch. Getippter Text ist eine Suche: Er und seine Treffer bleiben stehen („When search
	 * results are queried, the input text should remain visible“, M3 Search).
	 *
	 * Meint der Text genau einen Leser (gemeinterLeser), öffnet Enter ihn. Bei Namensgleichen rät es
	 * nicht, und ein Buch öffnet nur ein Klick.
	 * @param {Auftrag} auftrag
	 * @param {(auftrag: Auftrag) => Promise<boolean>} buche
	 * @returns {Promise<boolean>} ob ein Leser geladen ist
	 * @throws {Error} wenn es eine Nummer war
	 */
	async function ohneNummer(auftrag, buche) {
		const { q } = auftrag;
		const nummer = !auftrag.getippt || istGetippteNummer(q);
		const gesucht = stehtNoch(q) && (await suche.zeigeTreffer());
		if (stehtNoch(q)) {
			// Nur aus der Liste zu diesem Text: Hat eine neuere Suche die von Enter überholt, gehört
			// die Liste zu einem anderen.
			const leser = gesucht ? gemeinterLeser(q, suche.suchTreffer) : null;
			if (leser) return buche({ ...auftrag, q: `leser:${leser.id}` });
			// Die Nummer eines alten Etiketts: Die Liste nennt das Buch, und gebucht wird erst, wenn es
			// jemand wählt.
			if (gesucht && suche.suchTreffer.exemplare.length > 0) {
				wartet = '';
				return false;
			}
			// Nur ein Text behält seine Liste: Über einer Nummer verdeckte sie die Meldung.
			if (!nummer) {
				wartet = '';
				if (gesucht && suche.trefferAnzahl === 0) {
					wackle();
					melde(`Kein Leser und kein Buch passt zu „${q}“`, 'warning');
				}
			}
		}
		if (nummer) throw new Error(satzZurUnbekanntenNummer(q));
		return false;
	}

	// „Buch zurückgeben" aus der Akte: derselbe Weg wie ein Scan, aber mit bekannter Absicht.
	// Ohne Netz reihte ein geladener Leser den Scan sonst als Ausleihe ein.
	/** @param {string} barcode @param {(() => void) | null} [reloadProfileCb] */
	function gibZurueck(barcode, reloadProfileCb = null) {
		setzeEingabe(barcode);
		return fuehreAktionAus(null, reloadProfileCb, false, false, 'rueckgabe');
	}

	return /** @satisfies {object} */ ({
		set vomScanner(/** @type {boolean} */ v) {
			vomScanner = v;
		},
		fuehreAktionAus,
		ohneNummer,
		gibZurueck
	});
}
