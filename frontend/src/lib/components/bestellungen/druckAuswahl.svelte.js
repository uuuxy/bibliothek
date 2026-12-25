import { SvelteSet } from 'svelte/reactivity';
import { druckeListe, druckeZettel } from '../../utils/listenDruck.js';

/** @typedef {import('../../utils/listenDruck.js').Liste} Liste */
/** @typedef {import('../../utils/listenDruck.js').Zettel} Zettel */

/**
 * Der Druck einer Arbeitsliste (Klassensätze, Meldungen): die ganze Liste zum Abhaken am Regal,
 * oder je markierten Eintrag ein Zettel für den zurückgelegten Stapel. Eigene Datei, weil beide
 * Listen an der Größen-Ratsche stehen und dasselbe tun.
 *
 * M3 Selection: „To exit a selection mode, tap each selected item until they're unselected,
 * or tap an action on the toolbar." Nach dem Druck ist deshalb nichts mehr markiert; kommt kein
 * Blatt, bleibt die Markierung für den zweiten Versuch.
 *
 * @param {() => any[]} eintraege die Liste in ihrer Reihenfolge
 * @param {{ liste: (e: any[]) => Liste, zettel: (e: any[]) => Zettel[] }} baue was gedruckt wird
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
			druckeListe(baue.liste(eintraege()));
		},
		async druckeZettel() {
			const gedruckt = markierte;
			if (!(await druckeZettel(baue.zettel(gedruckt)))) return;
			gedruckt.forEach((/** @type {any} */ e) => auswahl.delete(e.id));
		}
	});
}
