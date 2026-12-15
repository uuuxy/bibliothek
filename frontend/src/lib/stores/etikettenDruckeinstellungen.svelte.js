// Die Druckeinstellungen des Etikettendrucks (Schritt 3 im Druck-Center): Bogen, Startfeld,
// Aufdruck und Schriftgröße der Signatur. Getrennt von der Auswahl der Exemplare, weil sie nichts
// über den Inhalt der Etiketten sagen.

import { felderProBogen } from '../components/etiketten/etikettformate.js';
import { druckBogen, SIGNATUR_SCHRIFT } from '../components/etiketten/etikettenDruck.js';

function erzeugeDruckeinstellungen() {
	// Vorgabe = die des Servers (internal/pdf/etikett_formate.go EtikettFormatVorgabe): das Papier
	// des Lieferantenwegs, eine Vorgabe für beide.
	let formatId = $state('zweckform_l4760');
	let startFeld = $state(1);
	let aufdruck = $state('code39'); // "code39" | "qr" | "signatur" | "code39+signatur" | "qr+signatur"
	let signaturSchrift = $state(SIGNATUR_SCHRIFT.vorgabe);
	// Aus der gemeinsamen Formatliste, nicht aus einer eigenen Zahlenkette, die eine weitere
	// Kopie derselben Raster wäre.
	const felderJeBogen = $derived(felderProBogen(formatId));
	const auftrag = $derived(druckBogen({ formatId, startFeld, aufdruck, signaturSchrift }));

	return /** @satisfies {object} */ ({
		get formatId() {
			return formatId;
		},
		set formatId(v) {
			formatId = v;
		},
		get startFeld() {
			return startFeld;
		},
		set startFeld(v) {
			startFeld = v;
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
			signaturSchrift = v;
		},
		get felderJeBogen() {
			return felderJeBogen;
		},
		/** Der Auftrag an den Server aus diesen Einstellungen, für Vorschau und Druck derselbe. */
		get auftrag() {
			return auftrag;
		}
	});
}

export const druckeinstellungen = erzeugeDruckeinstellungen();
