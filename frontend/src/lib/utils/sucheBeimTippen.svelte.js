/**
 * Eine Suche, die beim Tippen läuft, mit ihrer Trefferliste. Aus der Liste wählt jemand, was danach
 * gebucht oder unumkehrbar zusammengeführt wird; deshalb drei Regeln:
 *
 *  1. Nur die jüngste Anfrage schreibt die Liste: Sonst überschriebe die langsame Antwort auf „Al“ die
 *     schnelle auf „Alt123“.
 *  2. Ein Fehler heißt Fehler: 403 und 500 hießen sonst „nichts gefunden“, und ein Netzwerkfehler flöge
 *     als unbehandelte Rejection aus dem Timer-Rückruf.
 *  3. Zurücksetzen stoppt auch den laufenden Timer und entwertet die laufende Antwort; sonst stünde beim
 *     nächsten Öffnen die vorige Liste.
 *
 * @template T
 * @param {(q: string) => Promise<{ treffer: T[], fehler: string }>} hole die Treffer zum Text; lehnt der
 *   Server ab, sein Satz als `fehler`
 * @param {(text: string) => string} [lies] was vom Text im Feld gesucht wird
 */
export function erzeugeSucheBeimTippen(hole, lies = (text) => text.trim()) {
	let suche = $state('');
	let treffer = $state(/** @type {T[]} */ ([]));
	let fehler = $state('');
	// Wozu die Liste gehört. Steht im Feld schon etwas anderes, ist danach noch nicht gesucht.
	let gesucht = $state('');
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	// Laufende Nummer der jüngsten Anfrage; eine Antwort mit älterer Nummer wird verworfen.
	let nr = 0;

	/** Verwirft die Liste, auch eine, die noch unterwegs ist. */
	function leere() {
		clearTimeout(timer);
		nr++;
		treffer = [];
		fehler = '';
		gesucht = '';
	}

	async function suchen() {
		const meine = ++nr;
		const q = lies(suche);
		let antwort;
		try {
			antwort = await hole(q);
		} catch {
			antwort = {
				treffer: [],
				fehler: 'Netzwerkfehler: Die Suche hat den Server nicht erreicht'
			};
		}
		if (meine !== nr) return;
		treffer = antwort.treffer;
		fehler = antwort.fehler;
		gesucht = fehler ? '' : q;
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
			return gesucht !== '' && gesucht === lies(suche) && treffer.length === 0;
		},
		/** Gesucht wird ab zwei Zeichen; darunter gehen die Treffer gleich, ein leeres Feld wartet nicht. */
		tippen() {
			clearTimeout(timer);
			if (lies(suche).length < 2) leere();
			else timer = setTimeout(suchen, 250);
		},
		zuruecksetzen() {
			suche = '';
			leere();
		}
	});
}
