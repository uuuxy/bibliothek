import { holeBuecherListe } from './admin_api.js';
import { appState } from './store.svelte.js';
import { keineAenderungen, merkeAenderungen, mitAenderungen } from './titelListeAenderungen.js';
import { fehlertext } from '../../lib/utils/fehlertext.js';

/**
 * Die Titelliste des Medienkatalogs, je Sicht einmal für alle, die sie zeigen: „Suche & Filter“,
 * die Titel-Verwaltung und „Klasse & Bücher zuweisen“. Wer sie öffnet, sieht sofort den zuletzt
 * geladenen Stand, und der Abruf frischt ihn im Hintergrund auf; gewartet wird nur beim ersten
 * Mal. Die ganze Liste sind bei 15.000 Titeln rund 7 MB.
 *
 * Je Sicht gilt nur die jüngste Abfrage: Eine späte Antwort ersetzte sonst eine neuere.
 *
 * Was die Maske ändert, solange ein Abruf läuft (gespeichert, gelöscht, neues Cover), kennt
 * dessen Antwort nicht. Sie ersetzte die Liste samt der Änderung: Der eben angelegte Titel
 * verschwand, bis die Seite neu lud. Die Änderungen werden deshalb gemerkt und auf die
 * Antwort gelegt.
 */
class Stand {
	/** @type {any[]} */
	buecher = $state.raw([]);
	geladen = $state(false);
	wirdGeladen = $state(false);
	ladefehler = $state('');
	lauf = 0;
	unterwegs = keineAenderungen();
}

/** @type {Record<'mit' | 'ohne', Stand>} */
const staende = { mit: new Stand(), ohne: new Stand() };

/**
 * Beim Abmelden: Das nächste Konto lädt seine Liste selbst, statt die des vorigen zu sehen, und
 * ein Abruf, der noch unterwegs ist, gilt nicht mehr.
 */
export function vergissTitelListen() {
	for (const stand of Object.values(staende)) {
		stand.lauf++;
		stand.buecher = [];
		stand.geladen = false;
		stand.wirdGeladen = false;
		stand.ladefehler = '';
		stand.unterwegs = keineAenderungen();
	}
}

/** @param {'mit' | 'ohne'} sicht */
async function lade(sicht) {
	const stand = staende[sicht];
	const meiner = ++stand.lauf;
	stand.wirdGeladen = true;
	stand.ladefehler = '';
	stand.unterwegs = keineAenderungen();
	try {
		const geladene = await holeBuecherListe(sicht);
		if (meiner !== stand.lauf) return;
		stand.buecher = mitAenderungen(geladene, stand.unterwegs);
		stand.geladen = true;
		appState.adminAuthenticated = true;
	} catch (e) {
		// Ein gescheitertes Laden ist keine Abmeldung (die meldet apiFetch bei 401): Die Suche
		// lädt weiter, und die Seite nennt den Grund statt „Keine Titel gefunden".
		if (meiner === stand.lauf) stand.ladefehler = fehlertext(e);
	} finally {
		if (meiner === stand.lauf) stand.wirdGeladen = false;
	}
}

/**
 * Die Liste einer Sicht, wie eine Seite sie liest und ändert.
 * @param {() => 'mit' | 'ohne'} [sichtVon] ohne Angabe die gewählte Sicht der Titel-Verwaltung
 */
export function erstelleTitelListe(sichtVon = () => appState.bestandsAnsicht) {
	const stand = () => staende[sichtVon()];
	return /** @satisfies {object} */ ({
		get buecher() {
			return stand().buecher;
		},
		/** Die Maske oder eine Massenaktion hat die Liste geändert. */
		set buecher(neu) {
			const jetzt = stand();
			if (jetzt.wirdGeladen) merkeAenderungen(jetzt.buecher, neu, jetzt.unterwegs);
			jetzt.buecher = neu;
		},
		get wirdGeladen() {
			return stand().wirdGeladen;
		},
		/**
		 * Für die gewählte Sicht ist noch keine Liste da. Dann steht der Ladekreis statt ihrer:
		 * Unter der neuen Sicht sähe die Liste der anderen aus wie deren Ergebnis.
		 */
		get sichtLaedt() {
			return !stand().geladen;
		},
		/** Der Grund, aus dem der letzte Abruf scheiterte; leer, solange er gelingt. */
		get ladefehler() {
			return stand().ladefehler;
		},
		/** Holt die Liste der Sicht; bis zur Antwort bleibt der bisherige Stand stehen. */
		lade: () => lade(sichtVon())
	});
}

/**
 * Lädt die Liste nach jedem Wechsel der Sicht sofort neu. Die Suche fragt den Server nicht, sie
 * filtert die geladene Liste. Den Aufbau lädt die Seite selbst; der erste Lauf des Effekts ist
 * deshalb kein Wechsel, mit ihm lüde die ganze Liste zweimal.
 * @param {() => unknown} lade
 */
export function ladeNachWechsel(lade) {
	let ersterLauf = true;
	$effect(() => {
		const sicht = appState.bestandsAnsicht;
		if (ersterLauf) {
			ersterLauf = false;
			return;
		}
		const warten = setTimeout(() => {
			if (appState.adminAuthenticated && sicht) lade();
		}, 0);
		return () => clearTimeout(warten);
	});
}
