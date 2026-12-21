// papierkorbListe.svelte.js — der Zustand des Papierkorbs: laden, wiederherstellen,
// endgültig löschen. Jeder dieser Wege meldet seinen Fehlausgang:
//
//  1. Wiederherstellen: Endet die Karenzzeit eines Ehemaligen im Papierkorb, anonymisiert der
//     nächtliche DSGVO-Lauf die Zeile, und LeserWiederherstellen weist die Wiederherstellung
//     mit 409 ab, denn ein Pseudonym ist kein Schüler mehr. Ohne Meldung täte ein Klick nichts: eine Tür, die
//     sich nicht öffnet und nicht sagt, warum.
//  2. Laden: Ein gescheiterter Abruf ließe die Liste leer, und die Ansicht schriebe „Der
//     Papierkorb ist leer.", eine falsche Auskunft über gelöschte Schülerdaten.

// Gezeigt wird die Meldung des Servers, nicht unsere Vermutung: Er begründet 409 und 400 im
// Klartext („offene Ausleihen", „bereits anonymisiert").
import { SvelteSet } from 'svelte/reactivity';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { grenzeAus, istGekappt } from '../../utils/listenGrenze.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { ORDNUNG } from '../../utils/listenDruck.js';
import { naechsteSortierung, nachNamen, ordne } from '../ui/TabelleSortierKopf.svelte';
import { istKollegium, leserArtText } from './leserArt.js';

/**
 * Anonymisiert? Dann ist die Zeile kein Schüler mehr, sondern ein Pseudonym: Name,
 * Adresse, Geburtsdatum und Barcode sind getilgt (DSGVO), zurückholen lässt sich das
 * nicht. Das Feld kommt aus GET /api/schueler/deleted mit.
 * @param {{ anonymized_at?: string | null }} s
 */
export function istAnonymisiert(s) {
	return Boolean(s?.anonymized_at);
}

/** @param {string} iso */
const zeit = (iso) => Date.parse(iso) || 0;
/** Was in der Spalte „Klasse“ steht: beim Kollegium die Art. @param {any} s */
const klasse = (s) => (istKollegium(s) ? leserArtText(s.art) : (s.klasse ?? ''));
/** @type {Record<string, (a: any, b: any) => number>} */
const SPALTE = {
	name: nachNamen,
	klasse: (a, b) => ORDNUNG.compare(klasse(a), klasse(b)),
	geloescht: (a, b) => zeit(a.deleted_at) - zeit(b.deleted_at)
};

/** @param {() => void} onRestoreSuccess */
export function erzeugePapierkorb(onRestoreSuccess = () => {}) {
	/** @type {any[]} */
	let liste = $state.raw([]);
	/** Die Grenze, die der Server für die geladene Liste nennt; 0, wenn keine gilt. */
	let grenze = $state(0);
	let laedt = $state(false);
	let ladefehler = $state('');
	let loeschtGerade = $state(false);
	// Leser, deren Wiederherstellung läuft. Ein zweiter Klick vor der Antwort schickte eine zweite
	// Anfrage, und deren „nicht im Papierkorb" stand nach dem Erfolg der ersten da.
	const stelltHer = new SvelteSet();
	// Was dasteht, bleibt beim Nachladen stehen und bedienbar, sonst spränge die Seite nach oben. Von
	// zwei Abrufen nebeneinander gilt der jüngere.
	let ladeNr = 0;
	// Der Server schickt die jüngsten Löschungen zuerst, das sagt der Pfeil an „Gelöscht am“. Eine
	// andere Spalte ordnet im Browser, was der Server bis zu seiner Grenze geschickt hat.
	let sortierung = $state.raw({ spalte: 'geloescht', absteigend: true });
	const angezeigt = $derived(ordne(liste, sortierung, SPALTE, nachNamen));

	return /** @satisfies {object} */ ({
		get angezeigt() {
			return angezeigt;
		},
		get sortierung() {
			return sortierung;
		},
		/** @param {string} spalte */
		sortiere(spalte) {
			sortierung = naechsteSortierung(sortierung, spalte);
		},
		get liste() {
			return liste;
		},
		get laedt() {
			return laedt;
		},
		/** Leer heißt leer — ein Ladefehler heißt Ladefehler. */
		get ladefehler() {
			return ladefehler;
		},
		/** Ob der Server die Liste bei seiner Grenze gekappt hat (Kopf X-Grenze). */
		get gekappt() {
			return istGekappt(liste.length, grenze);
		},
		get loeschtGerade() {
			return loeschtGerade;
		},
		/** @param {string} id */
		stelltHer(id) {
			return stelltHer.has(id);
		},

		async laden() {
			const nr = ++ladeNr;
			laedt = !liste.length;
			try {
				const res = await apiFetch('/api/schueler/deleted');
				if (res.ok) {
					const daten = (await res.json()) || [];
					if (nr !== ladeNr) return;
					grenze = grenzeAus(res);
					liste = daten;
					ladefehler = '';
				} else {
					const grund = await leseApiFehler(res, 'Der Papierkorb konnte nicht geladen werden');
					if (nr !== ladeNr) return;
					liste = [];
					grenze = 0;
					ladefehler = grund;
				}
			} catch (err) {
				if (nr !== ladeNr) return;
				liste = [];
				grenze = 0;
				ladefehler = 'Der Papierkorb konnte nicht geladen werden: Server nicht erreichbar';
				console.error('Fehler beim Laden des Papierkorbs:', err);
			} finally {
				if (nr === ladeNr) laedt = false;
			}
		},

		/** @param {string} id */
		async wiederherstellen(id) {
			if (stelltHer.has(id)) return;
			stelltHer.add(id);
			try {
				const res = await apiFetch(`/api/schueler/${id}/restore`, { method: 'POST' });
				if (res.ok) {
					await this.laden();
					onRestoreSuccess();
					return;
				}
				snackbars.addToast(await leseApiFehler(res, 'Wiederherstellen fehlgeschlagen'), 'error');
				// Der Grund kann in der Zwischenzeit entstanden sein (der nächtliche Lauf
				// hat anonymisiert) — nachladen, damit die Liste die Wahrheit zeigt.
				await this.laden();
			} catch (err) {
				snackbars.addToast('Netzwerkfehler bei der Wiederherstellung', 'error');
				console.error('Fehler bei Wiederherstellung:', err);
			} finally {
				stelltHer.delete(id);
			}
		},

		/**
		 * Liefert den Grund, wenn es scheiterte, sonst ''; den nennt die Rückfrage, solange sie
		 * offen ist (Papierkorb).
		 * @param {string} id
		 */
		async endgueltigLoeschen(id) {
			loeschtGerade = true;
			try {
				const res = await apiFetch(`/api/schueler/deleted/${id}`, { method: 'DELETE' });
				if (!res.ok) return await leseApiFehler(res, 'Endgültiges Löschen fehlgeschlagen');
				// „Leser“ wie im Glossar: Im Papierkorb liegen Schüler und Kollegium.
				snackbars.addToast('Leser endgültig gelöscht', 'success');
				await this.laden();
				return '';
			} catch (err) {
				console.error(err);
				return 'Netzwerkfehler beim endgültigen Löschen';
			} finally {
				loeschtGerade = false;
			}
		}
	});
}
