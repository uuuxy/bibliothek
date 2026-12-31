import { onMount } from 'svelte';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { abonniereNeuladen } from '../../liveEvents.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';

/**
 * Eine Liste der Bücher, die ins Abholfach sollen (FuerSchuelerZuruecklegen) oder von dort zurück
 * (ZurueckInsRegal). Im Aufbau der Ansicht aufrufen: Sie lädt sich und hält sich aktuell, denn gescannt
 * wird an der Theke, oft an einem anderen Platz als dem mit dieser Liste.
 * @template T
 * @param {string} adresse
 * @param {'zurueckzulegen' | 'zurueckzustellen'} zahl - ihre Zahl in der Seitenleiste (uiStore)
 */
export function erzeugeAbholfachListe(adresse, zahl) {
	/** Null, bis die erste Antwort da ist. @type {T[] | null} */
	let liste = $state(null);
	let ladefehler = $state('');
	/** Es gilt der jüngste Abruf: Eine ältere Antwort nennte ein Buch, das schon weggelegt ist. */
	let abruf = 0;

	/** Liefert false, wenn die Antwort nicht kam; die Live-Leitung holt sie dann nach. */
	async function laden() {
		const meiner = ++abruf;
		try {
			const res = await apiFetch(adresse);
			if (!res.ok) {
				// Ohne das Recht bleibt auch die Liste von vorhin nicht stehen: Sie nennt Namen.
				if (res.status === 403) liste = null;
				throw new Error(await leseApiFehler(res));
			}
			const neu = await res.json();
			if (meiner !== abruf) return true;
			liste = neu;
			ladefehler = '';
			uiStore[zahl] = neu.length;
			return true;
		} catch (err) {
			// Scheitert nur das Auffrischen, bleibt die Liste stehen: Danach wird gerade geholt.
			if (meiner === abruf && !liste) ladefehler = fehlertext(err);
			return false;
		}
	}

	onMount(() => {
		void laden();
		const abmelden = abonniereNeuladen('action', laden);
		// Nicht alles, was die Liste ändert, kommt über die Leitung, etwa eine Sperre oder ein neuer Standort.
		// Der Takt ist der der Zahl im Menü (stores/hintergrundAbrufe.svelte.js).
		const takt = setInterval(laden, 30_000);
		return () => {
			abmelden();
			clearInterval(takt);
		};
	});

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		get ladefehler() {
			return ladefehler;
		},
		laden,
		erneut() {
			ladefehler = '';
			void laden();
		}
	});
}

/**
 * Wo das Exemplar steht oder hingehört, für die Zeile unter dem Titel.
 * @param {{ signatur?: string, standort?: string }} e
 */
export const platzTeile = (e) => [
	e.signatur && `Signatur ${e.signatur}`,
	e.standort && `Standort ${e.standort}`
];
