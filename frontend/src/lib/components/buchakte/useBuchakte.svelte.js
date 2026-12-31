import { untrack } from 'svelte';
import { appState, oeffneMaske } from '../../../inventur/lib/store.svelte.js';
import { loescheTitelMitRueckfrage, meldungZumErgebnis } from './titelLoeschen.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { hatRecht } from '../../menue.js';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { ladeBuchakteListen } from './ladeBuchakteListen.js';

/**
 * Holt den Kopf eines Titels vom Server. Ein 404 heißt „den Titel gibt es nicht" und trägt
 * keinen Fehlertext. Jede andere Fehlantwort und ein Netzfehler tragen einen: Den Titel gibt
 * es dann womöglich, es kam nur nichts an.
 *
 * @param {string} id
 * @returns {Promise<{ kopf: any, fehler: string }>}
 */
async function holeKopf(id) {
	try {
		const res = await apiFetch(`/api/books/${id}`, { credentials: 'include' });
		if (res.ok) return { kopf: await res.json(), fehler: '' };
		return { kopf: null, fehler: res.status === 404 ? '' : await leseApiFehler(res) };
	} catch (err) {
		console.error('Fehler beim Laden des Buches:', err);
		return { kopf: null, fehler: 'Der Titel konnte nicht geladen werden: Server nicht erreichbar' };
	}
}

export function useBuchakte() {
	/** @type {any} */
	let buch = $state(null);
	/** @type {any[]} */
	let ausleiher = $state([]);
	/** @type {any[]} */
	let exemplare = $state([]);
	/** @type {any[]} */
	let verlauf = $state([]);
	/** @type {any[]} */
	let vormerkungen = $state([]);
	// Ausleiher und Historie nennen Personen (view_students), die Warteliste hängt am engen
	// Theken-Recht manage_vormerkungen (internal/db/rechte_vorgabe.go). Ohne das Recht fragt die Akte nicht
	// danach und bietet den Reiter nicht an.
	const darfPersonen = $derived(hatRecht(authStore.currentUser, 'view_students'));
	const darfVormerken = $derived(hatRecht(authStore.currentUser, 'manage_vormerkungen'));
	let aktiverReiter = $state(
		hatRecht(authStore.currentUser, 'view_students') ? 'ausleiher' : 'exemplare'
	);
	let laedt = $state(true);

	/** Listen, deren Abruf gescheitert ist, mit Grund — ihre Zahl ist keine Zahl, sondern ein
	 *  Fragezeichen. */
	let fehlendeListen = $state(/** @type {{ name: string, grund: string }[]} */ ([]));
	/** Der Kopf des Titels kam nicht an — im Unterschied zu „den Titel gibt es nicht". */
	let kopfFehler = $state('');

	// Sequenznummer wie in der Schülerakte (useLeserakte) und im bestellStore: Die
	// Buch-Akte bleibt beim Wechsel MONTIERT — die Omnibox setzt nur appState.activeBookId,
	// der Router hält `book_detail`. Zwei Titel kurz hintereinander geöffnet, und die
	// langsamere Antwort gewinnt.
	let laufNr = 0;

	/**
	 * Lädt Kopf und die Listen eines Titels, die das Konto sehen darf.
	 *
	 * Beim Wechsel wird alles zurückgesetzt, und eine gescheiterte Anfrage (500, oder 429 vom
	 * Rate-Limiter bei fünf parallelen Anfragen je Titel) lässt keinen alten Kopf stehen. Das
	 * ist nicht nur Anzeige: Unter dem Kopf des vorigen Titels schickte „Gesamten Titel
	 * löschen" dessen `buch.id`, samt allen Exemplaren, Ausleihen und offenen Forderungen,
	 * und „Titel bearbeiten" öffnete den Editor auf dem falschen Titel.
	 *
	 * @param {string} id
	 */
	async function ladeAlles(id) {
		const meine = ++laufNr;
		// Derselbe Titel lädt nach einer Änderung neu; seine Akte bleibt dabei stehen wie die des
		// Lesers (useLeserakte), sonst spränge die Seite nach oben.
		const steht = untrack(() => buch?.id === id && fehlendeListen.length === 0);
		if (!steht) {
			laedt = true;
			// Alles, was zum vorigen Titel gehört, geht mit ihm. Ein leerer Kopf ist die
			// ehrliche Antwort auf „konnte nicht geladen werden" — der alte Kopf ist eine
			// falsche.
			buch = null;
			ausleiher = [];
			exemplare = [];
			verlauf = [];
			vormerkungen = [];
			fehlendeListen = [];
		}
		kopfFehler = '';

		// Der Kopf läuft durch eine LOKALE Variable, nie durch `buch` zurück: Dieser Lauf
		// steht in einem $effect (Buchakte.svelte). Ein Effekt, der `buch` schreibt und im
		// selben Atemzug wieder liest, abonniert es — und löst sich beim nächsten Anlass
		// mit seinem eigenen `buch = null` endlos selbst aus, bis Svelte nach 1.000
		// Umläufen abbricht (effect_update_depth_exceeded) und laedt hängen bleibt.
		/** @type {any} */
		let kopf = null;
		if (appState.selectedBook?.id === id) {
			kopf = appState.selectedBook;
		} else {
			const geholt = await holeKopf(id);
			// Erst prüfen, wenn der Kopf ganz gelesen ist: Zwischen der Antwort und ihrem Körper
			// kann ein jüngerer Titel schon stehen, und dieser Kopf läge über dessen Listen.
			if (meine !== laufNr) return;
			kopf = geholt.kopf;
			kopfFehler = geholt.fehler;
		}
		buch = kopf;

		const { werte, fehlend } = await ladeBuchakteListen(id, { darfPersonen, darfVormerken });
		// Wie beim Kopf erst prüfen, wenn die Körper gelesen sind: Ist ein jüngerer Titel
		// inzwischen ganz geladen, lägen diese Listen sonst unter seinem Kopf.
		if (meine !== laufNr) return;
		ausleiher = werte.Ausleiher ?? [];
		exemplare = werte.Exemplare ?? [];
		verlauf = werte.Historie ?? [];
		vormerkungen = werte.Reservierungen ?? [];
		fehlendeListen = fehlend;
		laedt = false;
	}

	// Bleibt der Titel, weil verliehene Exemplare nicht bestätigt waren, lädt die Akte neu. Steht sie
	// nicht mehr da oder zeigt sie schon den nächsten (nochOffen), gibt es nur die Meldung.
	async function loescheTitel(melde, onBack, nochOffen = () => true) {
		if (!buch) return;
		const { id, title } = buch;
		try {
			const ergebnis = await loescheTitelMitRueckfrage([id], title);
			if (!ergebnis) return;
			if (melde) melde(meldungZumErgebnis(ergebnis), 'success');
			if (!nochOffen()) return;
			if (ergebnis.geloescht.length > 0) onBack?.();
			else await ladeAlles(id);
		} catch (e) {
			if (melde) melde(fehlertext(e), 'error');
		}
	}

	// Die Maske steht in der Titel-Verwaltung; geht sie zu, steht wieder diese Akte da.
	function bearbeiteTitel() {
		if (!buch) return;
		oeffneMaske(buch, buch.id);
		uiStore.activeTab = 'media_catalog';
		appState.activeBookId = null;
	}

	return /** @satisfies {object} */ ({
		get darfPersonen() {
			return darfPersonen;
		},
		get darfVormerken() {
			return darfVormerken;
		},
		get buch() {
			return buch;
		},
		get ausleiher() {
			return ausleiher;
		},
		get kopfFehler() {
			return kopfFehler;
		},
		get fehlendeListen() {
			return fehlendeListen;
		},
		get exemplare() {
			return exemplare;
		},
		set exemplare(v) {
			exemplare = v;
		},
		get verlauf() {
			return verlauf;
		},
		get vormerkungen() {
			return vormerkungen;
		},
		set vormerkungen(v) {
			vormerkungen = v;
		},
		get aktiverReiter() {
			return aktiverReiter;
		},
		set aktiverReiter(v) {
			aktiverReiter = v;
		},
		get laedt() {
			return laedt;
		},
		ladeAlles,
		loescheTitel,
		bearbeiteTitel
	});
}
