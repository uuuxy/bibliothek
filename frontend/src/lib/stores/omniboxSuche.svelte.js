// Die Suche der Theke: Entprellung, die Nummer des Suchlaufs, die Trefferliste und die Auswahl
// daraus, über GET /api/search. Nur der Omnibox-Store lädt diese Datei
// (frontend-hygiene-omnibox-teile.test.js); das Eingabefeld und den Scan behält er und reicht
// sie als Funktionen herein.

import { apiFetch, leseApiFehler } from '../apiFetch.js';
import { gruppiereTreffer } from '../utils/trefferGruppen.js';

// Kürzer als die 300 ms der übrigen Suchfelder: Der Server antwortet an der Theke in wenigen
// Millisekunden, die Wartezeit war der größte Teil bis zur Trefferliste.
const WARTEZEIT_MS = 150;

// `text` ist der Suchtext, zu dem die Treffer gehören; im Feld kann schon ein anderer stehen.
const KEINE_TREFFER = {
	text: '',
	students: [],
	books: [],
	exemplare: [],
	studentsTotal: 0,
	booksTotal: 0
};

/**
 * @param {{
 *   leseEingabe: () => string,
 *   setzeEingabe: (text: string) => void,
 *   fuehreAktionAus: (e: Event | null, reloadProfileCb: (() => void) | null) => unknown,
 *   melde: (message: string, type?: import('./snackbars.svelte.js').ToastTyp) => void
 * }} store
 */
export function erzeugeOmniboxSuche({ leseEingabe, setzeEingabe, fuehreAktionAus, melde }) {
	let suchVerzoegerung = $state(/** @type {any} */ (null));
	let trefferlisteOffen = $state(false);
	/** @type {Required<import('../utils/trefferGruppen.js').SuchTreffer>} */
	let suchTreffer = $state(KEINE_TREFFER);
	let markierterTreffer = $state(-1);
	let trefferAnzahl = $derived(
		suchTreffer.students.length + suchTreffer.books.length + suchTreffer.exemplare.length
	);

	// Stoppt den Zeitgeber der Entprellung; der Store ruft es aus seinem stoppeZeitgeber.
	function stoppeZeitgeber() {
		if (suchVerzoegerung) clearTimeout(suchVerzoegerung);
		suchVerzoegerung = null;
	}

	// Such-Logik. suchLauf zählt jeden gestarteten Abruf — nur die Antwort des zuletzt
	// gestarteten darf die Trefferliste schreiben.
	let suchLauf = 0;

	/** Mit der Liste geht die Markierung. */
	function schliesseListe() {
		trefferlisteOffen = false;
		markierterTreffer = -1;
	}

	/** Trefferliste und Dropdown leeren — eine Liste darf ihren Suchtext nie überleben. */
	function verwirfTreffer() {
		suchTreffer = KEINE_TREFFER;
		schliesseListe();
	}

	function verarbeiteEingabe() {
		clearTimeout(suchVerzoegerung);
		// Ein Scan über der offenen Liste endet mit Enter und nähme sonst den markierten Treffer.
		markierterTreffer = -1;
		if (!leseEingabe().trim()) {
			// Auch hier hochzählen: Ein noch laufender Abruf darf die eben geleerte
			// Liste nicht wieder füllen.
			suchLauf++;
			verwirfTreffer();
			return;
		}
		suchVerzoegerung = setTimeout(ladeTreffer, WARTEZEIT_MS);
	}

	// Holt die Treffer zum Text im Feld.
	async function ladeTreffer() {
		const text = leseEingabe().trim();
		if (!text) return;
		// Zwei laufende Abrufe beantwortet der Server in beliebiger Reihenfolge. Ohne die
		// Nummer tauschte eine verspätete Antwort die Trefferliste unter dem Suchtext aus,
		// und der nächste Klick buchte auf den falschen Schüler.
		const seq = ++suchLauf;
		try {
			const res = await apiFetch(`/api/search?q=${encodeURIComponent(text)}`);
			if (seq !== suchLauf) return;
			if (!res.ok) {
				// Dieselbe Gefahr beim Fehlschlag: Bliebe die Liste des vorigen Suchtextes stehen,
				// buchte der nächste Klick auf einen Treffer, der zum Feld nicht mehr passt.
				verwirfTreffer();
				const grund = await leseApiFehler(res, 'Suche fehlgeschlagen, bitte erneut versuchen');
				if (seq === suchLauf) melde(grund, 'error');
				return;
			}
			const ergebnisse = await res.json();
			// Auch das Lesen dauert: Inzwischen kann ein neuer Lauf begonnen oder die Theke
			// geleert sein.
			if (seq !== suchLauf) return;
			suchTreffer = {
				text,
				students: ergebnisse.students || [],
				books: ergebnisse.books || [],
				exemplare: ergebnisse.exemplare || [],
				studentsTotal: ergebnisse.students_total ?? (ergebnisse.students || []).length,
				booksTotal: ergebnisse.books_total ?? (ergebnisse.books || []).length
			};
			trefferlisteOffen = trefferAnzahl > 0;
			markierterTreffer = -1;
		} catch (err) {
			if (seq !== suchLauf) return;
			// Netzfehler: ebenfalls verwerfen, aber ohne Toast. Im WLAN-Loch käme bei jedem
			// Tastendruck einer, und die Offline-Anzeige sagt es bereits.
			verwirfTreffer();
			console.error('Suche fehlgeschlagen:', err);
		}
	}

	/**
	 * Enter auf getipptem Text: die Treffer dazu, ohne die Wartezeit nach dem letzten Buchstaben.
	 * @returns {Promise<boolean>} ob die Liste zum Text im Feld gehört; sonst ist die Suche gescheitert
	 */
	async function zeigeTreffer() {
		if (suchTreffer.text !== leseEingabe().trim()) {
			clearTimeout(suchVerzoegerung);
			await ladeTreffer();
		}
		return suchTreffer.text === leseEingabe().trim();
	}

	/**
	 * Leert das Feld samt der Liste: nach einem Scan, einer Wahl, Escape und „Theke leeren“. Ein Abruf,
	 * der noch läuft, gilt danach nicht mehr. Ginge die Liste mit seiner Antwort wieder auf, nähme das
	 * Enter des nächsten Scans den Schüler, der allein darin steht, und das Buch wäre nicht gebucht.
	 */
	function leere() {
		setzeEingabe('');
		verarbeiteEingabe();
	}

	/**
	 * Ein Leser aus der Trefferliste wird über seine ID geladen, weil ein Kollege aus der
	 * Selbstanmeldung keine Ausweisnummer hat; auf demselben Weg wie ein Scan (POST /api/action),
	 * damit Abholfach-Hinweis und Sperrprüfung an beiden Wegen gleich sind. Ein Exemplar geht mit
	 * seinem Strichcode hinaus: Die Wahl bucht, was der Scan seines Etiketts bucht.
	 * @param {number} index
	 * @param {((buch: any) => void) | null} [onSelectBook]
	 * @param {(() => void) | null} [reloadProfileCb]
	 */
	function waehleTreffer(index, onSelectBook, reloadProfileCb = null) {
		const gruppe = gruppiereTreffer(suchTreffer).findLast(({ ab }) => ab <= index);
		const treffer = gruppe?.zeilen[index - gruppe.ab];
		if (gruppe?.art === 'titel') {
			leere();
			if (onSelectBook) onSelectBook(treffer);
			return;
		}
		const istLeser = gruppe?.art === 'leser';
		setzeEingabe(istLeser ? `leser:${treffer.id}` : treffer.barcode);
		fuehreAktionAus(null, istLeser ? null : reloadProfileCb); // Ohne Event
	}

	return /** @satisfies {object} */ ({
		get trefferlisteOffen() {
			return trefferlisteOffen;
		},
		get suchTreffer() {
			return suchTreffer;
		},
		set suchTreffer(v) {
			suchTreffer = v;
		},
		get markierterTreffer() {
			return markierterTreffer;
		},
		set markierterTreffer(v) {
			markierterTreffer = v;
		},
		get trefferAnzahl() {
			return trefferAnzahl;
		},
		stoppeZeitgeber,
		schliesseListe,
		verarbeiteEingabe,
		zeigeTreffer,
		leere,
		waehleTreffer
	});
}
