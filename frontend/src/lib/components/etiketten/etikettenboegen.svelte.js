// Der Stand der angefangenen Etikettenbögen: je Format das Feld, auf dem der nächste Druck
// beginnt, und die zuletzt gedruckte Schriftgröße der Signatur. Der Server hält ihn bei jedem Druck
// fest, für Buch- und Schüler-Etiketten gemeinsam, weil beide auf dieselben Bögen drucken; hier
// steht er einmal für das ganze Programm.

import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';

/** @typedef {{ naechstesFeld?: number, signaturSchrift?: number }} Bogenstand */

let boegen = $state(/** @type {Record<string, Bogenstand>} */ ({}));

export const bogenstand = {
	/**
	 * Das Feld, auf dem der nächste Druck auf diesem Bogen beginnt; ohne Stand das erste.
	 * @param {string} formatId
	 */
	naechstesFeld(formatId) {
		return boegen[formatId]?.naechstesFeld ?? 1;
	},
	/**
	 * Die zuletzt auf diesem Bogen gedruckte Schriftgröße der Signatur, sonst undefined.
	 * @param {string} formatId
	 */
	signaturSchrift(formatId) {
		return boegen[formatId]?.signaturSchrift;
	},
	/**
	 * Liest den Stand aller Bögen. Kommt er nicht, bleibt der alte, und eine Meldung sagt, dass die
	 * Startposition von Hand zu prüfen ist; sonst druckte der nächste Auftrag still auf schon
	 * abgezogene Felder.
	 * @returns {Promise<boolean>} true, wenn der Stand kam
	 */
	async lade() {
		let grund = '';
		try {
			const res = await apiFetch('/api/print/etikettenboegen');
			if (res.ok) {
				boegen = await res.json();
				return true;
			}
			grund = await leseApiFehler(res);
		} catch (err) {
			grund = fehlertext(err);
		}
		snackbars.addToast(
			`Wo der angefangene Bogen weitergeht, ist nicht geladen: ${grund.replace(/\.$/, '')}. Prüf die Startposition.`,
			'warning'
		);
		return false;
	}
};
