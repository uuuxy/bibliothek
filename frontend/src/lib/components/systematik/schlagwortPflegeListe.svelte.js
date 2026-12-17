import { apiGet } from '../../apiFetch.js';
import { naechsteSortierung } from '../ui/TabelleSortierKopf.svelte';

/**
 * Die Liste der Schlagwort-Pflege: GET /api/schlagworte/pflege?suche=… Gesucht wird am
 * Server über alle Wörter und Verweise; die Antwort bringt höchstens 200 Zeilen und die
 * Zahlen dazu (gesamt, verweise, filter, treffer). Genutzt von der Pflegeseite
 * (Schlagworte) und von der Wortsuche im Zusammenführen-Dialog (SchlagwortPflegeDialog) — eine
 * Suche, eine Regel.
 *
 * Am Server, nicht im Browser: die bisherige Bibliothekssoftware bringt tausende Wörter mit, und eine Suche nur in den
 * ersten Tausend fände die übrigen weder, noch ließen sie sich als Filter markieren.
 * Dasselbe Muster wie die Leserdatei (leser/schuelerSuche.svelte.js): Tippen wird
 * entprellt, und nur die jüngste Anfrage schreibt die Liste. Aus demselben Grund ordnet der
 * Server: Ein Klick auf einen Spaltenkopf fragt die Liste neu.
 */
export function erzeugeSchlagwortPflegeListe() {
	/** @type {{ zeilen: import('./schlagwortPflege.js').SchlagwortZeile[], gesamt: number, verweise: number, filter: number, treffer: number } | null} */
	let liste = $state(null);
	let ladeFehler = $state(false);
	let suche = $state('');
	let sortierung = $state.raw({ spalte: 'wort', absteigend: false });
	// Vom Anstoß bis zur Antwort der jüngsten Anfrage: Solange steht die Liste zur Eingabe noch
	// nicht fest, und wer an ihr prüft, muss warten (SchlagwortPflegeDialog).
	let sucht = $state(false);
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Sequenznummer wie in useLeserakte: Zwei schnell umgelegte Schalter laden die Liste
	// zweimal, und kam die ältere Antwort zuletzt, zeigte ein Schalter den alten Stand.
	let laufNr = 0;

	async function lade() {
		clearTimeout(timer);
		const meine = ++laufNr;
		sucht = true;
		const text = suche.trim();
		try {
			const frage = text ? `&suche=${encodeURIComponent(text)}` : '';
			const { spalte, absteigend } = sortierung;
			const ordnung = `?sortierung=${spalte}&richtung=${absteigend ? 'ab' : 'auf'}`;
			const antwort = await apiGet(`/api/schlagworte/pflege${ordnung}${frage}`);
			if (meine !== laufNr) return; // eine jüngere Liste ist schon unterwegs oder da
			liste = antwort;
			ladeFehler = false;
		} catch {
			if (meine === laufNr) ladeFehler = true; // Meldung kam bereits aus apiGet.
		} finally {
			if (meine === laufNr) sucht = false;
		}
	}

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		get ladeFehler() {
			return ladeFehler;
		},
		get suche() {
			return suche;
		},
		get sucht() {
			return sucht;
		},
		get sortierung() {
			return sortierung;
		},
		set suche(wert) {
			suche = wert;
		},
		lade,
		/** Ordnet nach der Spalte, ein zweiter Klick dreht die Richtung um. @param {string} spalte */
		sortiere(spalte) {
			sortierung = naechsteSortierung(sortierung, spalte);
			lade();
		},
		/** Vergisst die Suche: Der nächste Dialog beginnt ohne die Treffer des vorigen. */
		leere() {
			clearTimeout(timer);
			laufNr++;
			liste = null;
			sucht = false;
		},
		// 300 ms wie in der Leserdatei und Mein Portal; die Theke wartet kürzer.
		angestossen() {
			clearTimeout(timer);
			// Eine Anfrage, die noch unterwegs ist, ist damit veraltet: Ihre Antwort beendete sonst
			// das Suchen, bevor die Liste zur jetzigen Eingabe da ist.
			laufNr++;
			sucht = true;
			timer = setTimeout(lade, 300);
		}
	});
}
