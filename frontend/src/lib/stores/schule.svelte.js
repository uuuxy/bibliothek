// stores/schule.svelte.js — Name und Anschrift der Schule für die Seiten, die sie selbst nennen: den
// Katalog, den Monitor und die gedruckte Quittung der Leserakte. Auf den Blättern vom Server steht
// derselbe Kopf (internal/pdf/schuleinfo.go).

import { apiFetch } from '../apiFetch.js';
import { formatDatum } from '../utils/format.js';

/** So heißt die Schule, solange in den Einstellungen kein Name steht, wie auf den Blättern. */
const OHNE_NAMEN = 'Schulbibliothek';

export class Schule {
	/** Leer bis zur ersten Antwort: Ein vorläufiger Name spränge beim Laden um. */
	name = $state('');
	anschrift = $state('');
	/** Der Katalog zeigt den Schülern auch ihre Ausleihen (Einstellungen). */
	schuelerkonto = $state(false);
	/** Der Server ist zum Vorführen da, der Katalog hat einen Demo-Zugang (katalog/beispielkonto.js). */
	schueleransicht = $state(false);
	#ort = $state('');

	async lade() {
		try {
			const res = await apiFetch('/api/public/schule');
			if (!res.ok) {
				this.#ohneAntwort();
				return;
			}
			const { name, strasse, plz, ort, schuelerkonto, schueleransicht } = await res.json();
			this.name = name || OHNE_NAMEN;
			this.anschrift = strasse && ort ? `${strasse} · ${plz} ${ort}` : '';
			this.#ort = ort;
			this.schuelerkonto = schuelerkonto === true;
			this.schueleransicht = schueleransicht === true;
		} catch {
			this.#ohneAntwort();
		}
	}

	/** Es bleibt, was zuletzt da war; beim ersten Laden der Ersatzname. */
	#ohneAntwort() {
		this.name ||= OHNE_NAMEN;
	}

	/** „Musterstadt, den TT.MM.JJJJ“, ohne Ort nur der Tag. @param {Date} tag */
	ortUndTag(tag) {
		return this.#ort ? `${this.#ort}, den ${formatDatum(tag)}` : formatDatum(tag);
	}
}

export const schule = new Schule();
