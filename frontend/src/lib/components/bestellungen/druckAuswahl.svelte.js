import { SvelteSet } from 'svelte/reactivity';
import { druckeDokument, FENSTER_BLOCKIERT } from '../../utils/listenDruck.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

/**
 * Öffnet das Druckfenster; blockiert der Browser es, sagt eine Snackbar das.
 * @param {string} html
 */
function drucke(html) {
	if (druckeDokument(html)) return true;
	snackbars.addToast(FENSTER_BLOCKIERT, 'warning');
	return false;
}

/**
 * Der Druck einer Arbeitsliste (Klassensätze, Meldungen): die ganze Liste zum Abhaken am Regal,
 * oder je markierten Eintrag ein Zettel für den zurückgelegten Stapel. Eigene Datei, weil beide
 * Listen an der Größen-Ratsche stehen und dasselbe tun.
 *
 * M3 Selection: „To exit a selection mode, tap each selected item until they're unselected,
 * or tap an action on the toolbar." Nach dem Druck ist deshalb nichts mehr markiert; öffnet der
 * Browser kein Fenster, bleibt die Markierung für den zweiten Versuch.
 *
 * @param {() => any[]} eintraege die Liste in ihrer Reihenfolge
 * @param {{ liste: (e: any[]) => string, zettel: (e: any[]) => string }} baue die Druckdokumente
 */
export function erzeugeDruckAuswahl(eintraege, baue) {
	const auswahl = new SvelteSet();
	// Was nicht mehr in der Liste steht, hier abgeschlossen oder anderswo, ist nicht markiert.
	const markierte = $derived(eintraege().filter((/** @type {any} */ e) => auswahl.has(e.id)));

	return /** @satisfies {object} */ ({
		get markierte() {
			return markierte;
		},
		get leer() {
			return eintraege().length === 0;
		},
		/**
		 * Was die Zeile für ihr Kästchen braucht (ui/BuchZeile `auswahl`).
		 * @param {string} id @param {string} was „Titel für Klasse 7b"
		 */
		zeile(id, was) {
			return {
				gewaehlt: auswahl.has(id),
				etikett: `${was} auswählen`,
				onumschalten: () => {
					if (!auswahl.delete(id)) auswahl.add(id);
				}
			};
		},
		leeren() {
			auswahl.clear();
		},
		druckeListe() {
			drucke(baue.liste(eintraege()));
		},
		druckeZettel() {
			if (drucke(baue.zettel(markierte))) auswahl.clear();
		}
	});
}
