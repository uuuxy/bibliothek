// stores/bescheide.svelte.js
// Der Reiter „Schadensersatz": Forderungen ohne Brief, geschriebene Briefe, Übergabe.
//
// Eigener Store und keine Erweiterung des Mahnwesen-Stores: Dort geht es um überfällige
// Ausleihen, hier um Geld. Die beiden teilen nur den Bildschirm.
//
// Die Zahl am Reiter zählt, was bei der Schule liegt (liegtBeiDerSchule): Forderungen ohne
// Brief, laufende und abgelaufene Fristen, Rückgaben nach der Übergabe. Mit den
// abgelaufenen Fristen allein stünde ein frischer Bescheid mit „0" am Reiter, obwohl eine
// Zeile darin wartet.

import { apiGet, apiPost } from '../apiFetch.js';
import { snackbars } from './snackbars.svelte.js';
import { fehlertext } from '../utils/fehlertext.js';
import { liegtBeiDerSchule } from '../components/mahnwesen/bescheidStatus.js';

class BescheideStore {
	/** @type {any[]} Die geschriebenen Briefe. */
	liste = $state([]);
	/** @type {any[]} Kinder mit offenen Forderungen, die noch auf keinem Brief stehen. */
	ausstehend = $state([]);
	laedt = $state(false);
	/** Wurde schon einmal geladen? false = die Zahl am Reiter ist noch unbekannt. */
	geladen = $state(false);
	/** Der Grund, wenn der letzte Abruf scheiterte; die Tabelle zeigt ihn statt einer leeren. */
	ladefehler = $state('');
	/** Der Bescheid, dessen Übergabe gerade läuft; leer = keiner. */
	uebergibt = $state('');

	/** Die Briefe, die der Reiter zeigt: erledigte (bezahlt, storniert) bleiben in der Akte. */
	zeilen = $derived(this.liste.filter((b) => b.status !== 'erledigt'));
	/** Die Klassen dieser Zeilen für den Klassenfilter der Seite: Nach einem gemeldeten Verlust
	 *  fällt das Kind aus der Mahnliste, deren Klassen es dann nicht mehr nennen. */
	klassen = $derived([
		...new Set([...this.ausstehend, ...this.zeilen].map((z) => z.klasse).filter(Boolean))
	]);
	/** Die Zahl am Reiter: was bei der Schule liegt. */
	beiDerSchule = $derived(this.ausstehend.length + this.liste.filter(liegtBeiDerSchule).length);
	/** Rückgabe nach der Übergabe: die Aufsicht ist zu informieren. */
	zuInformieren = $derived(this.liste.filter((b) => b.rueckgabe_nach_uebergabe).length);

	/** Der jüngste Abruf. Geladen wird bei jedem Besuch und nach jeder Übergabe; kommt eine
	 *  ältere Antwort zuletzt an, stünde sonst der Stand vor der Übergabe da. */
	#lauf = 0;

	/** Wie die Mahnliste: false heißt, die Listen kamen nicht und sind nachzuholen; ein fehlendes Recht
	 *  zählt nicht dazu. */
	async lade() {
		const meiner = ++this.#lauf;
		this.laedt = true;
		this.ladefehler = '';
		try {
			const [liste, ausstehend] = await Promise.all([
				apiGet('/api/bescheide'),
				apiGet('/api/bescheide/ausstehend')
			]);
			if (meiner !== this.#lauf) return true;
			this.liste = liste || [];
			this.ausstehend = ausstehend || [];
			this.geladen = true;
			return true;
		} catch (e) {
			if (meiner !== this.#lauf) return true;
			// Die Listen bleiben stehen, statt leer zu behaupten, es gäbe nichts. Ohne das Recht gehen
			// sie: Sie nennen Namen.
			const ohneRecht = /** @type {any} */ (e).status === 403;
			if (ohneRecht) this.#leere();
			this.ladefehler = fehlertext(e);
			return ohneRecht;
		} finally {
			if (meiner === this.#lauf) this.laedt = false;
		}
	}

	#leere() {
		this.liste = [];
		this.ausstehend = [];
		this.geladen = false;
	}

	/** Beim Abmelden; eine Antwort, die noch unterwegs ist, gilt nicht mehr. */
	verwirf() {
		this.#lauf++;
		this.#leere();
		this.laedt = false;
		this.ladefehler = '';
	}

	/** @param {string} id */
	async uebergebe(id) {
		// Ein zweiter Klick vor der Antwort schickte die Übergabe noch einmal: Der Server weist sie
		// ab, und neben „gebucht" stünde „Übergabe nicht möglich".
		if (this.uebergibt) return;
		this.uebergibt = id;
		try {
			await apiPost(`/api/bescheide/${id}/uebergeben`, {});
			snackbars.addToast('Bescheid als übergeben gebucht', 'success');
			await this.lade();
		} catch {
			/* apiPost meldet jeden Fehler selbst */
		} finally {
			this.uebergibt = '';
		}
	}
}

export const bescheideStore = new BescheideStore();
