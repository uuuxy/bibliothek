// Der Bücherstapel im Medienkatalog: Bücher verschiedener Titel nacheinander scannen und zusammen
// umstellen oder löschen. Er liegt hier und nicht im Reiter: Steht zwischendurch jemand an der Theke,
// ist er danach noch da, sonst müsste jedes Buch noch einmal in die Hand. Das Abmelden leert ihn
// (thekeLeeren.js).

import { erzeugeAuswahl } from '../../inventur/lib/components/admin/bestandstabelleAuswahl.svelte.js';
import { erkenneExemplar, satzZumExemplar } from '../../inventur/lib/exemplarImKatalog.svelte.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import { gescannteNummer } from '../utils/altsoftwareEtikett.js';
import { spieleErfolgston, spieleFehlerton } from '../utils/audio.js';
import { fehlertext } from '../utils/fehlertext.js';
import { normalisiereScan } from '../utils/scanEinordnen.js';
import { erzeugeScanReihe } from '../utils/scanReihe.svelte.js';
import { satzZurUnbekanntenNummer } from '../utils/unbekannteNummer.js';

/**
 * Ein Buch im Stapel, wie die Erkennung es liefert (service.ExemplarTreffer).
 * @typedef {{ id: string, titel_id: string, barcode: string, titel: string, autor: string,
 *   isbn: string, cover_url: string, signatur: string, titel_signatur: string, standort: string,
 *   im_bestand: boolean
 * }} Stapelbuch
 */

/** @param {string} grund */
function lehneAb(grund) {
	melde(grund, 'error');
	spieleFehlerton();
}

function erzeugeBuecherstapel() {
	let buecher = $state.raw(/** @type {Stapelbuch[]} */ ([]));
	const auswahl = erzeugeAuswahl();
	const reihe = erzeugeScanReihe(nimmAuf);
	// Zählt mit jedem Leeren weiter: Die Antwort auf einen Scan davor gehört nicht in den neuen Stapel.
	let stapelNr = 0;

	/** @param {string} nummer */
	async function nimmAuf(nummer) {
		const meiner = stapelNr;
		let grund;
		try {
			const buch = await erkenneExemplar(nummer);
			if (meiner !== stapelNr) return;
			if (buch && !buch.ausgesondert) {
				legeAuf(buch);
				spieleErfolgston();
				return;
			}
			grund = buch
				? satzZumExemplar(buch, { title: buch.titel })
				: satzZurUnbekanntenNummer(nummer);
		} catch (e) {
			if (meiner !== stapelNr) return;
			grund = `„${gescannteNummer(nummer)}“ ist nicht im Stapel: ${fehlertext(e)}`;
		}
		lehneAb(grund);
	}

	// Das zuletzt gescannte Buch liegt oben, auch wenn es schon im Stapel war. Was keinen Haken mehr
	// hat, ist erledigt oder abgewählt und geht mit dem nächsten Scan: So beginnt ein neuer Stapel,
	// ohne dass jemand den alten leeren muss.
	/** @param {Stapelbuch} buch */
	function legeAuf(buch) {
		buecher = [buch, ...buecher.filter((b) => b.id !== buch.id && auswahl.enthaelt(b.id))];
		if (!auswahl.enthaelt(buch.id)) auswahl.umschalten(buch.id);
	}

	/**
	 * Legt geleerte Bücher mit ihren Haken zurück, unter die seither gescannten.
	 * @param {Stapelbuch[]} geleerte @param {string[]} haken
	 */
	function legeZurueck(geleerte, haken) {
		const seither = buecher.map((b) => b.id);
		const zurueck = geleerte.filter((b) => !seither.includes(b.id));
		buecher = [...buecher, ...zurueck];
		for (const { id } of zurueck) if (haken.includes(id)) auswahl.umschalten(id);
	}

	return /** @satisfies {object} */ ({
		get buecher() {
			return buecher;
		},
		auswahl,
		/** @param {string} eingabe wie gescannt oder getippt */
		async scanne(eingabe) {
			const nummer = normalisiereScan(eingabe);
			if (nummer) await reihe.reiheEin(nummer);
		},
		/** Der Scan traf ein offenes Fenster. Der Scanner piept trotzdem, und das Buch fehlte unbemerkt. */
		scanInsFenster() {
			lehneAb('Das Buch ist nicht im Stapel: Erst das Fenster schließen, dann scannen');
		},
		/**
		 * Nach einer Änderung stehen die gespeicherten Werte in den Zeilen, und die Haken dieser Bücher sind
		 * weg wie in der Buchakte. Ein Buch, das erst während des Speicherns dazukam, behält seinen: Ohne
		 * ihn ginge es mit dem nächsten Scan, obwohl es niemand geändert hat.
		 * @param {string[]} ids die geänderten Bücher
		 * @param {{ id: string, signatur: string, standort: string }[]} [stellen] die Antwort des Servers
		 */
		uebernimm(ids, stellen = []) {
			const jeBuch = Object.fromEntries(stellen.map((s) => [s.id, s]));
			buecher = buecher.map((b) => ({ ...b, ...jeBuch[b.id] }));
			for (const id of ids) if (auswahl.enthaelt(id)) auswahl.umschalten(id);
		},
		/** @param {string[]} ids */
		entferne(ids) {
			buecher = buecher.filter((b) => !ids.includes(b.id));
			auswahl.angleichen(buecher);
		},
		/**
		 * Leert den Stapel. Ein Scan, dessen Antwort noch fehlt, kommt nicht mehr hinein.
		 * @returns {() => void} macht das Leeren rückgängig (legeZurueck)
		 */
		leere() {
			const [vorher, haken] = [buecher, auswahl.ids];
			stapelNr++;
			reihe.verwirf();
			buecher = [];
			auswahl.leeren();
			return () => legeZurueck(vorher, haken);
		}
	});
}

export const buecherstapel = erzeugeBuecherstapel();
