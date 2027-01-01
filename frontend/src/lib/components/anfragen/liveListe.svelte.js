import { onMount } from 'svelte';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { abonniereNeuladen } from '../../liveEvents.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';

/**
 * Eine Liste der Seite „Anfragen“, aus der ein Scan eine Zeile nimmt: Bücher, die ins Abholfach sollen
 * (FuerSchuelerZuruecklegen) oder von dort zurück (ZurueckInsRegal), und die Meldungen mit den gesuchten
 * Büchern (anliegenListe.svelte.js). Im Aufbau der Ansicht aufrufen: Sie lädt sich und hält sich aktuell,
 * denn gescannt wird oft an einem anderen Platz als dem mit dieser Liste.
 * @template T
 * @param {string} adresse
 * @param {'zurueckzulegen' | 'zurueckzustellen' | 'offeneAnliegen'} zahl - ihre Zahl in der Seitenleiste (uiStore)
 */
export function erzeugeLiveListe(adresse, zahl) {
	/** Null, bis die erste Antwort da ist. @type {T[] | null} */
	let liste = $state(null);
	let ladefehler = $state('');
	/** Es gilt der jüngste Abruf: Eine ältere Antwort nennte eine Zeile, die schon erledigt ist. */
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
			// Scheitert nur das Auffrischen, bleibt die Liste stehen: Danach wird gerade gearbeitet.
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
		},
		/**
		 * Nimmt heraus, was hier erledigt wurde; ein Abruf, der schon läuft, brächte es zurück.
		 * @param {(zeile: T) => boolean} bleibt
		 */
		behalte(bleibt) {
			abruf++;
			liste = liste?.filter(bleibt) ?? null;
		}
	});
}
