import {
	designFuerDruck,
	ladeAusweisDesign,
	meldeDesignNichtGeladen
} from '../../designer/ausweisDesignLaden.js';
import { idStore } from '../../designer/idDesignerStore.svelte.js';
import { felderProBogen } from '../etiketten/etikettformate.js';
import { oeffneEtikettenbogen } from '../etiketten/schuelerEtiketten.js';
import { bogenstand } from '../etiketten/etikettenboegen.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

/**
 * Die Markierten, für die es einen Ausweis gibt. Ohne Nummer trüge die Karte ein leeres
 * Strichcodefeld und das Etikett nur Name und Klasse; die Akte sperrt dann ihren Druckknopf
 * (LeserakteAktionen.svelte), der Stapeldruck lässt solche Leser aus und nennt sie.
 * @param {any[]} markierte
 */
export function mitAusweisnummer(markierte) {
	return markierte.filter((leser) => !!leser.barcode_id);
}

/**
 * Wie viele keine ableitbare Gültigkeit haben: Ihre Karte trüge „31.07.–". Die Leserdatei und
 * der Reiter „Ausweise je Klasse" sagen es vor dem Druck, nicht der fertige Stapel hinterher.
 * @param {any[]} leser
 */
export function ohneAblaufjahr(leser) {
	return leser.filter((l) => l.ausweis_gueltig_bis == null).length;
}

/** @param {any[]} ohneNummer */
function meldeOhneNummer(ohneNummer) {
	const namen = ohneNummer.slice(0, 3).map((l) => `${l.vorname} ${l.nachname}`);
	if (ohneNummer.length > 3) namen.push(`${ohneNummer.length - 3} weitere`);
	snackbars.addToast(
		`Ohne Ausweisnummer kein Ausweis für ${namen.join(', ')}. Die Nummer wird in der Akte über „Bearbeiten“ eingetragen.`,
		'warning'
	);
}

/**
 * Der Stapeldruck der Schülerdatei: Ausweiskarten oder Klebeetiketten.
 *
 * Womit gedruckt wird, steht im zentral gespeicherten Ausweis-Design
 * (`idStore.printMode`): Der Designer legt das fest, diese Ansicht nur, wer gedruckt wird.
 * Karten entstehen über die Druck-CSS des Browsers (AusweisStapeldruck zeichnet sie
 * versteckt ins Dokument), der Etikettenbogen kommt als fertiges PDF vom Server, weil die
 * Druck-CSS des Browsers Klebebögen nicht auf den Millimeter trifft.
 */
export function erzeugeAusweisdruck() {
	// Am printMode entscheidet sich, was aus dem Drucker kommt und welche Bedienung die
	// Seite zeigt. Wer ihn liest, sorgt selbst dafür, dass er geladen ist; die Druckfläche
	// (AusweisStapeldruck) hängt nur im Baum, solange Karten markiert sind.
	ladeAusweisDesign().then((geladen) => {
		if (!geladen) meldeDesignNichtGeladen();
		// Den Stand der Bögen braucht nur, wer Etiketten druckt.
		else if (idStore.printMode === 'etikett') bogenstand.lade();
	});

	const etikettModus = $derived(idStore.printMode === 'etikett');

	// Auf welchem Feld eines angebrochenen Klebebogens der Druck anfängt. Nicht im Design: Den
	// Stand des Bogens hält der Server bei jedem Druck fest, gemeinsam mit den Buch-Etiketten
	// (etikettenboegen.svelte.js). Eine Zahl von Hand gilt bis zum nächsten Druck.
	let startVonHand = $state(false);
	let startEingabe = $state(1);
	const startPosition = $derived(
		startVonHand ? startEingabe : bogenstand.naechstesFeld(idStore.etikettFormat)
	);
	const maxPosition = $derived(felderProBogen(idStore.etikettFormat));

	return /** @satisfies {object} */ ({
		get etikettModus() {
			return etikettModus;
		},
		get maxPosition() {
			return maxPosition;
		},
		get startPosition() {
			return startPosition;
		},
		set startPosition(wert) {
			startEingabe = wert;
			startVonHand = true;
		},

		/**
		 * @param {any[]} markierte
		 * @returns {Promise<boolean>} ob gedruckt wurde: Bogen geöffnet oder Druck gestartet
		 */
		async drucke(markierte) {
			const druckbar = mitAusweisnummer(markierte);
			if (druckbar.length < markierte.length) {
				meldeOhneNummer(markierte.filter((leser) => !leser.barcode_id));
			}
			if (druckbar.length === 0) return false;
			if (!(await designFuerDruck())) return false;
			if (etikettModus) {
				const offen = await oeffneEtikettenbogen({
					formatId: idStore.etikettFormat,
					startPosition,
					schuelerIds: druckbar.map((s) => s.id)
				});
				// Danach steht die Startposition auf dem nächsten freien Feld, das der Server festhielt.
				if (offen && (await bogenstand.lade())) startVonHand = false;
				return Boolean(offen);
			}
			// Während das Design kam, kann die Liste neu geladen sein: Ohne Karte bliebe das Blatt leer.
			if (!document.querySelector('.print-card-box')) {
				snackbars.addToast('Nicht gedruckt, die Liste hat sich inzwischen geändert', 'warning');
				return false;
			}
			const style = document.createElement('style');
			style.textContent = '@media print { @page { size: 85.6mm 53.98mm; margin: 0; } }';
			document.head.appendChild(style);
			document.body.dataset.printMode = 'card';
			document.body.dataset.printSide = 'front';
			window.print();
			style.remove();
			delete document.body.dataset.printMode;
			delete document.body.dataset.printSide;
			return true;
		}
	});
}
