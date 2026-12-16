// altsoftwarePaket.svelte.js — Zustand der Übernahme aus der bisherigen Bibliothekssoftware. Der Server arbeitet im Hintergrund;
// diese Seite fragt nach seinem Stand, bis der Lauf fertig ist. Wer sie verlässt und zurückkommt,
// sieht denselben Lauf.

import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { fehlertext } from '../../utils/fehlertext.js';

const ADRESSE = '/api/import/altsoftware-paket';
export const PROTOKOLL_ADRESSE = '/api/import/altsoftware-paket/protokoll';

/** So oft fragt die Seite nach dem Stand. */
const TAKT_MS = 2000;

export class AltsoftwarePaket {
	/** @type {import('./altsoftwarePaketText.js').PaketStand | null} */
	stand = $state(null);
	fehler = $state('');
	/** Die Datei geht hinaus; danach läuft der Server. */
	sendet = $state(false);
	/** Die Datei, deren Probelauf durchging: Nur sie lässt sich übernehmen. */
	geprueft = $state(/** @type {File | null} */ (null));

	/** @type {ReturnType<typeof setTimeout> | null} */
	#wecker = null;
	/** @type {File | null} */
	#gesendet = null;
	#beendet = false;

	laeuft = $derived(this.sendet || !!this.stand?.laeuft);
	/** Die Übernahme geht nur in ein leeres Programm; danach gibt es nur noch ihr Ergebnis zu zeigen. */
	sichtbar = $derived(this.laeuft || !!this.stand?.ergebnis || !!this.stand?.leer);
	/** Der erste Abruf scheiterte; ob das Programm leer ist, weiß die Seite dann nicht. */
	nichtGeladen = $state(false);

	/** Holt den Stand und fragt weiter, solange ein Lauf arbeitet. */
	async lade() {
		this.#halteAn();
		try {
			const res = await apiFetch(ADRESSE);
			if (!res.ok) throw new Error(await leseApiFehler(res));
			this.#setze(await res.json());
			this.nichtGeladen = false;
		} catch {
			// Der Server antwortet gerade nicht. Während eines Laufs fragt der nächste Takt wieder.
			this.nichtGeladen = !this.stand;
		}
		// Die Seite kann gegangen sein, während die Antwort unterwegs war.
		if (this.stand?.laeuft && !this.#beendet) this.#wecker = setTimeout(() => this.lade(), TAKT_MS);
	}

	/** @param {import('./altsoftwarePaketText.js').PaketStand} stand */
	#setze(stand) {
		this.stand = stand;
		if (stand.laeuft || !stand.ergebnis) return;
		this.geprueft = stand.ergebnis.probelauf && !stand.ergebnis.meldung ? this.#gesendet : null;
	}

	/**
	 * Schickt das Paket und beginnt den Probelauf oder die Übernahme.
	 * @param {File} datei
	 * @param {string} passwort
	 * @param {boolean} probelauf
	 */
	async starte(datei, passwort, probelauf) {
		if (this.laeuft) return;
		this.sendet = true;
		this.fehler = '';
		const formulardaten = new FormData();
		formulardaten.append('passwort', passwort);
		formulardaten.append('probelauf', String(probelauf));
		formulardaten.append('file', datei);
		try {
			const res = await apiFetch(ADRESSE, { method: 'POST', body: formulardaten });
			if (!res.ok)
				throw new Error(await leseApiFehler(res, 'Das Paket ließ sich nicht einspielen'));
			this.#gesendet = datei;
			this.geprueft = null;
			this.stand = await res.json();
		} catch (err) {
			this.fehler = fehlertext(err);
		} finally {
			this.sendet = false;
		}
		// Die Antwort sagt nur, dass der Lauf begann; er kann schon zu Ende sein.
		await this.lade();
	}

	#halteAn() {
		if (this.#wecker) clearTimeout(this.#wecker);
		this.#wecker = null;
	}

	/** Beendet das Nachfragen, wenn die Seite geht. */
	beende() {
		this.#beendet = true;
		this.#halteAn();
	}
}
