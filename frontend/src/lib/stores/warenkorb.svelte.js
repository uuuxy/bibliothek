// stores/warenkorb.svelte.js
// Der Warenkorb der Bücherei, einer für alle, die bestellen dürfen. Er liegt auf dem Server
// (internal/api/bestellung/warenkorb.go); das Fenster zeigt ihn und schickt jede Änderung sofort.
// Die übrigen Fenster laden auf „warenkorb“ und „bestellstand“ neu: Eine Bestellung nimmt ihre
// Titel heraus, ein gelöschter oder zusammengeführter Titel seine Zeile.

import { apiClient, apiDelete, apiGet, apiPost, leseApiFehler } from '../apiFetch.js';
import { abonniereNeuladen } from '../liveEvents.js';
import { fehlertext } from '../utils/fehlertext.js';
import { snackbars } from './snackbars.svelte.js';

/** @typedef {import('./bestellStore.svelte.js').CartItem} CartItem */
/** @typedef {{ titel_id: string, menge: number, preis_vorschlag: number, mittel: string }} Zugang */

class Warenkorb {
	/** @type {CartItem[]} */
	positionen = $state([]);

	// Alles, was zum Server geht, geht nacheinander: Zwei Klicks auf „+“ kämen sonst in beliebiger
	// Reihenfolge an, und die Menge des ersten bliebe stehen.
	/** @type {Promise<unknown>} */
	#reihe = Promise.resolve();
	#offen = 0;
	// Die Änderungen darunter; das Laden verliert nichts, wenn die Seite geht.
	#schreibend = 0;
	#gescheitert = 0;
	/** Ein Laden, das noch wartet; ein weiteres Signal hängt sich daran. @type {Promise<boolean> | null} */
	#ladenWartet = null;
	// Wechselt beim Verwerfen: Eine Antwort auf eine Anfrage davor gilt nicht mehr.
	#stand = 0;

	constructor() {
		// Was noch unterwegs ist, verwürfe ein Neuladen oder Schließen ohne Meldung; der Browser
		// fragt deshalb vorher, wie bei der Warteschlange ohne Netz (offlineSync.svelte.js).
		if (typeof window !== 'undefined') {
			window.addEventListener('beforeunload', (e) => {
				if (this.#schreibend > 0) e.preventDefault();
			});
		}
	}

	/** Lädt den Warenkorb. Scheitert es, bleibt der Stand stehen; false sagt es abonniereNeuladen. */
	lade() {
		this.#ladenWartet ??= this.#stelleAn(() => {
			// Ab hier holt ein neues Signal erneut: Dieses Laden sieht womöglich nicht mehr, was es meldet.
			this.#ladenWartet = null;
			return apiGet('/api/warenkorb');
		}, false);
		return this.#ladenWartet;
	}

	/**
	 * Legt einen Titel hinein; liegt er schon darin, zählt der Server die Menge dazu, und Topf und
	 * ein getippter Preis bleiben.
	 * @param {Zugang} zugang
	 */
	lege(zugang) {
		// Ob Etiketten mitgehen, sagt der Haken der Bestellung. Je Zeile liest es nur noch ein Fenster,
		// das vor dem Update geöffnet wurde; ohne das Feld bestellte es still ohne Etiketten.
		const rumpf = { ...zugang, generate_barcodes: true };
		return this.#stelleAn(() => apiPost('/api/warenkorb', rumpf), true);
	}

	/**
	 * Ändert die genannten Felder einer Zeile. Das Fenster zeigt die Änderung sofort, der Stand des
	 * Servers gilt, sobald nichts mehr unterwegs ist.
	 * @param {CartItem} position @param {Partial<CartItem>} aenderung
	 */
	aendere(position, aenderung) {
		Object.assign(position, aenderung);
		return this.#stelleAn(async () => {
			const antwort = await apiClient.patch(`/api/warenkorb/${position.id}`, aenderung);
			if (!antwort.ok) throw new Error(await leseApiFehler(antwort));
			return antwort.json();
		}, true);
	}

	/** @param {CartItem} position */
	entferne(position) {
		this.positionen = this.positionen.filter((p) => p.id !== position.id);
		return this.#stelleAn(() => apiDelete(`/api/warenkorb/${position.id}`), true);
	}

	/**
	 * Nimmt Bestelltes aus der Anzeige: Der Server hat es mit der Bestellung schon herausgenommen.
	 * @param {Set<string>} titelIds
	 */
	nimmHeraus(titelIds) {
		this.positionen = this.positionen.filter((p) => !titelIds.has(p.id));
	}

	/**
	 * Wartet, bis alles angekommen ist, was hinausging, auch das Neuladen nach einer gescheiterten
	 * Änderung: Eine Bestellung trägt den Stand. false heißt, inzwischen ist eine Änderung
	 * gescheitert, und das Fenster zeigt wieder den Stand des Servers; bestellt wird dann nicht.
	 * @returns {Promise<boolean>}
	 */
	async abgeschlossen() {
		const vorher = this.#gescheitert;
		let reihe;
		do {
			reihe = this.#reihe;
			await reihe;
		} while (reihe !== this.#reihe);
		return this.#gescheitert === vorher;
	}

	/** Hört auf die Signale; liefert die Abmeldung. */
	abonniere() {
		const abmeldungen = ['warenkorb', 'bestellstand'].map((signal) =>
			abonniereNeuladen(signal, () => this.lade())
		);
		return () => abmeldungen.forEach((abmelden) => abmelden());
	}

	/**
	 * Vergisst den Warenkorb, etwa beim Abmelden: Das nächste Konto lädt ihn selbst. Was noch
	 * angereiht ist, geht nicht mehr hinaus, es liefe unter der nächsten Anmeldung.
	 */
	verwirf() {
		this.#stand++;
		this.#reihe = Promise.resolve();
		this.#ladenWartet = null;
		this.#offen = 0;
		this.#schreibend = 0;
		this.positionen = [];
	}

	/**
	 * Reiht eine Anfrage ein. Ihre Antwort, der ganze Warenkorb, gilt erst, wenn nichts mehr
	 * ansteht; bis dahin zeigt das Fenster, was es vorweggenommen hat. Scheitert ein Schreiben,
	 * nennt eine Meldung den Grund, und der Stand des Servers kommt zurück.
	 * @param {() => Promise<CartItem[] | null>} anfrage @param {boolean} schreibt
	 * @returns {Promise<boolean>}
	 */
	#stelleAn(anfrage, schreibt) {
		const stand = this.#stand;
		this.#offen++;
		if (schreibt) this.#schreibend++;
		// Nach dem Verwerfen zählt eine Anfrage nicht mehr; die Zähler gehören dem neuen Stand.
		const zuletzt = () => {
			if (stand !== this.#stand) return false;
			if (schreibt) this.#schreibend--;
			return --this.#offen === 0;
		};
		const lauf = this.#reihe
			.then(() => (stand === this.#stand ? anfrage() : null))
			.then(
				(liste) => {
					if (zuletzt() && Array.isArray(liste)) this.#uebernimm(liste);
					return true;
				},
				(/** @type {any} */ e) => {
					if (schreibt && stand === this.#stand) {
						this.#gescheitert++;
						// apiPost und apiDelete zeigen ihre Meldung selbst (handled), die Änderung nicht.
						if (!e?.handled) snackbars.addToast(fehlertext(e), 'error');
						void this.lade();
					}
					zuletzt();
					return false;
				}
			);
		this.#reihe = lauf;
		return lauf;
	}

	/**
	 * Eine Zeile behält ihr Objekt, wenn es sie schon gab: Die Liste hängt an der Kennung.
	 * @param {CartItem[]} liste
	 */
	#uebernimm(liste) {
		const bisher = new Map(this.positionen.map((p) => [p.id, p]));
		this.positionen = liste.map((neu) => Object.assign(bisher.get(neu.id) ?? neu, neu));
	}
}

export const warenkorb = new Warenkorb();
