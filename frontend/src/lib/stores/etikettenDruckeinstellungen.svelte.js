// Die Druckeinstellungen des Etikettendrucks (Schritt 3 im Druck-Center): Bogen, Startfeld,
// Aufdruck und Schriftgröße der Signatur. Getrennt von der Auswahl der Exemplare, weil sie nichts
// über den Inhalt der Etiketten sagen.

import { felderProBogen } from '../components/etiketten/etikettformate.js';
import {
	druckBogen,
	druckeBogen,
	SIGNATUR_SCHRIFT
} from '../components/etiketten/etikettenDruck.js';
import { bogenstand } from '../components/etiketten/etikettenboegen.svelte.js';

/** @typedef {import('../components/etiketten/etikettenDruck.js').DruckEtikett} DruckEtikett */

function erzeugeDruckeinstellungen() {
	// Vorgabe = die des Servers (internal/pdf/etikett_formate.go EtikettFormatVorgabe): das Papier
	// des Lieferantenwegs, eine Vorgabe für beide.
	let formatId = $state('zweckform_l4760');
	let aufdruck = $state('code39'); // "code39" | "qr" | "signatur" | "code39+signatur" | "qr+signatur"
	// Startfeld und Schriftgröße folgen dem Stand des Bogens am Server, bis jemand sie von Hand
	// setzt; eine Antwort, die nach dem Tippen ankommt, überschreibt dann nichts.
	let startVonHand = $state(false);
	let startEingabe = $state(1);
	let schriftVonHand = $state(false);
	let schriftEingabe = $state(SIGNATUR_SCHRIFT.vorgabe);
	const startFeld = $derived(startVonHand ? startEingabe : bogenstand.naechstesFeld(formatId));
	const signaturSchrift = $derived(
		schriftVonHand
			? schriftEingabe
			: (bogenstand.signaturSchrift(formatId) ?? SIGNATUR_SCHRIFT.vorgabe)
	);
	// Aus der gemeinsamen Formatliste, nicht aus einer eigenen Zahlenkette, die eine weitere
	// Kopie derselben Raster wäre.
	const felderJeBogen = $derived(felderProBogen(formatId));
	const auftrag = $derived(druckBogen({ formatId, startFeld, aufdruck, signaturSchrift }));

	return /** @satisfies {object} */ ({
		get formatId() {
			return formatId;
		},
		/** Ein anderer Bogen bringt sein eigenes nächstes Feld und seine Schriftgröße mit. */
		set formatId(v) {
			formatId = v;
			startVonHand = false;
			schriftVonHand = false;
		},
		get startFeld() {
			return startFeld;
		},
		set startFeld(v) {
			startEingabe = v;
			startVonHand = true;
		},
		get aufdruck() {
			return aufdruck;
		},
		set aufdruck(v) {
			aufdruck = v;
		},
		get signaturSchrift() {
			return signaturSchrift;
		},
		set signaturSchrift(v) {
			schriftEingabe = v;
			schriftVonHand = true;
		},
		get felderJeBogen() {
			return felderJeBogen;
		},
		/** Der Auftrag an den Server aus diesen Einstellungen, für Vorschau und Druck derselbe. */
		get auftrag() {
			return auftrag;
		},
		/**
		 * Druckt den Bogen. Danach steht das Startfeld auf dem nächsten freien Feld, das der Server
		 * beim Druck festhielt; kommt sein Stand nicht, bleibt die Zahl, und die Meldung sagt es.
		 * @param {DruckEtikett[]} etiketten
		 */
		async drucke(etiketten) {
			if ((await druckeBogen(auftrag, etiketten)) && (await bogenstand.lade()))
				startVonHand = false;
		}
	});
}

export const druckeinstellungen = erzeugeDruckeinstellungen();
