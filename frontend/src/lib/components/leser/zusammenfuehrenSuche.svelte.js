import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { normalisiereScan } from '../../utils/scanEinordnen.js';

/**
 * Die Kandidatensuche des Zusammenführen-Dialogs — eigene Datei wie schuelerSuche.svelte.js:
 * Der Dialog steht an der 200-Zeilen-Ratsche, und die Suche ist das Stück mit eigener
 * Zeitachse (Entprellung, Antwort-Reihenfolge, Fehler).
 *
 * Drei Regeln:
 *
 *  1. Nur die jüngste Anfrage schreibt die Liste: Sonst überschriebe die langsame Antwort
 *     auf „Al“ die schnelle auf „Alt123“, und aus dieser Liste wählt der Admin den
 *     Datensatz, der danach unumkehrbar gelöscht wird. Vorbild bestellStore.svelte.js.
 *  2. Ein Fehler heißt Fehler: 403/500 hießen sonst „Kein anderer Datensatz gefunden“, und
 *     ein Netzwerkfehler flöge als unbehandelte Rejection aus dem Timer-Rückruf.
 *  3. Zurücksetzen stoppt auch den laufenden Timer und entwertet die laufende Antwort;
 *     sonst stünde beim nächsten Öffnen (anderer Schüler an der Theke) die vorige Liste.
 *
 * @param {() => string} profilId — ID des Datensatzes, aus dessen Akte gesucht wird; er
 *   selbst ist kein Kandidat (der Server schließt ihn aus).
 */
export function erzeugeKandidatenSuche(profilId) {
	let suche = $state('');
	/** @type {any[]} */
	let treffer = $state([]);
	let fehler = $state('');
	// Wozu die Liste gehört. Steht im Feld schon etwas anderes, ist danach noch nicht gesucht.
	let gesucht = $state('');
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Laufende Nummer der jüngsten Anfrage; eine Antwort mit älterer Nummer wird verworfen.
	let nr = 0;

	async function suchen() {
		const meine = ++nr;
		const q = normalisiereScan(suche);
		if (q.length < 2) {
			treffer = [];
			fehler = '';
			gesucht = '';
			return;
		}
		try {
			const res = await apiFetch(
				`/api/schueler/${profilId()}/zusammenfuehren-kandidaten?q=${encodeURIComponent(q)}`
			);
			const liste = res.ok ? ((await res.json()) ?? []) : [];
			const meldung = res.ok ? '' : await leseApiFehler(res);
			if (meine !== nr) return;
			treffer = liste;
			fehler = meldung;
			gesucht = meldung ? '' : q;
		} catch {
			if (meine !== nr) return;
			treffer = [];
			gesucht = '';
			fehler = 'Netzwerkfehler: Die Suche hat den Server nicht erreicht';
		}
	}

	return /** @satisfies {object} */ ({
		get suche() {
			return suche;
		},
		set suche(wert) {
			suche = wert;
		},
		get treffer() {
			return treffer;
		},
		get fehler() {
			return fehler;
		},
		/** Der Server hat zu dem geantwortet, was im Feld steht, und nichts gefunden. */
		get ohneTreffer() {
			return gesucht !== '' && gesucht === normalisiereScan(suche) && treffer.length === 0;
		},

		// 250 ms Entprellung: Der Dialog ist eine Tastatur-Eingabe, kein Scan. Ein geleertes Feld
		// wartet nicht: Die Treffer gehen gleich, auch die noch unterwegs sind.
		tippen() {
			clearTimeout(timer);
			if (normalisiereScan(suche).length < 2) suchen();
			else timer = setTimeout(suchen, 250);
		},

		zuruecksetzen() {
			clearTimeout(timer);
			nr++;
			suche = '';
			treffer = [];
			fehler = '';
			gesucht = '';
		}
	});
}
