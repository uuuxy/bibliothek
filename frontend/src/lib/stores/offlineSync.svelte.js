import {
	ladeWarteschlange,
	enqueueOfflineAction,
	normalisiereEintrag
} from './offlineWarteschlange.js';
import { baueNachbuchPayload } from './offlineNachbuchPayload.js';
import { apiClient, leseApiFehler } from '../apiFetch.js';
import { spieleErfolgston } from '../utils/audio.js';
import { netzLage } from './netzLage.svelte.js';
import { abonniere } from '../liveEvents.js';
import { anzahlText } from '../utils/format.js';
import { exportiereWarteschlange } from './offlineSicherung.js';
import {
	nichtErreicht,
	verarbeiteNachbuchErgebnisse,
	meldeZuPruefende
} from './offlineNachbuchAntwort.js';

function erzeugeOfflineSync() {
	let wartendeAnzahl = $state(0);
	let gleichtAb = $state(false);
	// Die Warteschlange ließ sich nicht lesen (Commit 5): Das Band sagt es, statt 0 zu zeigen.
	let warteschlangeFehler = $state(false);
	// Der Server hat den Stapel abgelehnt, und Warten hilft nicht (4xx): Status und Grund.
	/** @type {{ status: number, grund: string } | null} */
	let abgelehnt = $state(null);
	let erreicht = true; // der Server beim letzten Versand, die Antwort von starteAbgleich

	async function zaehleNeu() {
		try {
			const q = await ladeWarteschlange();
			wartendeAnzahl = q.length;
			warteschlangeFehler = false;
		} catch {
			warteschlangeFehler = true;
		}
	}

	// Abmelden beendet die Runde nach der Portion, die schon unterwegs ist: Die nächste ginge ohne
	// Sitzung hinaus. Die Sperre nach Inaktivität beendet sie nicht, sie wartet die Runde ab.
	let stand = 0;
	const beendeRunde = () => stand++;

	// Verschickt einen Batch und verarbeitet dessen Ergebnisse. Liefert false, wenn der
	// Sync abbrechen soll (kompletter Batch-Fehler wie 502, oder Netzwerkfehler).
	//
	// Dabei wird unterschieden, ob Warten hilft: Ein 502/503 heißt „der Server kommt gleich
	// wieder", die Runde endet still, in einer Minute läuft die nächste. Eine Antwort, die
	// sich von selbst nicht ändert (403, weil der gerade angemeldete Mensch nicht buchen darf;
	// 400 bei einem Rumpf, den der Server nicht annimmt), liefe sonst genauso still jede
	// Minute ins Leere, und der Zähler im Band sagt nur „noch nicht im System", nicht „geht
	// so nicht mehr". Deshalb merkt sich der Store solche Antworten, und das Band sagt sie an.
	async function sendeBatch(payload, batchItems, queueLength) {
		const standVorher = stand;
		erreicht = false;
		try {
			const res = await apiClient.post('/api/action/nachbuchen', payload);
			erreicht = !nichtErreicht(res);
			if (!res.ok) {
				// 5xx, 429 und 423 (gesperrt nach Inaktivität, bis jemand aufschließt): Warten
				// hilft. Sonst 4xx: Warten hilft nicht — das gehört gesagt.
				const wartenHilft = res.status >= 500 || res.status === 429 || res.status === 423;
				abgelehnt = wartenHilft ? null : { status: res.status, grund: await leseApiFehler(res) };
				return false;
			}
			abgelehnt = null;

			const antwort = await res.json();
			const { pruefen, weiter } = await verarbeiteNachbuchErgebnisse(antwort, batchItems);
			// Nach dem Abmelden nennte die Ansage am Anmeldebildschirm, für wen ein Buch ins Abholfach
			// gehört. Das nächste Konto mit Theken-Recht liest es in der Meldung des Servers.
			if (stand === standVorher) meldeZuPruefende(pruefen);
			await zaehleNeu();
			if (!weiter) return false;

			// 200 bis 500 ms Pause vor der nächsten Portion, damit mehrere Geräte nach einem
			// Ausfall nicht im Gleichtakt auf den Server laufen.
			if (queueLength > 50) {
				const jitter = 200 + Math.random() * 300; // NOSONAR — S2245: eine Wartedauer, kein Geheimnis
				await new Promise((resolve) => setTimeout(resolve, jitter));
			}
			return true;
		} catch (err) {
			console.warn('Offline-Sync: Netzwerkfehler beim Batch-Versand:', err);
			return false;
		}
	}

	// Ein Lauf zur Zeit. Wer während eines Laufs ruft, wartet auf dessen Ende — die Sperre
	// nach Inaktivität lässt so erst die Warteschlange durch (leerlaufSperre). Das Ergebnis ist
	// false, wenn der Server nicht erreicht wurde (offlineReihenfolge.js).
	/** @type {Promise<boolean> | null} */
	let laufenderSync = null;
	function starteAbgleich() {
		if (netzLage.offline) return Promise.resolve(false);
		laufenderSync ??= sendeWarteschlange().finally(() => {
			laufenderSync = null;
		});
		return laufenderSync;
	}

	async function sendeWarteschlange() {
		gleichtAb = true;
		erreicht = true;
		// finally: Wirft etwas in der Runde, bliebe die Anzeige sonst für immer auf „gleicht ab".
		try {
			await sendeRunden();
		} finally {
			gleichtAb = false;
		}
		return erreicht && !netzLage.offline;
	}

	async function sendeRunden() {
		const standBeimStart = stand;
		let syncedAny = false;

		while (!netzLage.offline) {
			/** @type {import('./offlineWarteschlange.js').OfflineEintrag[]} */
			let q;
			try {
				q = await ladeWarteschlange();
				warteschlangeFehler = false;
			} catch {
				warteschlangeFehler = true;
				break;
			}
			if (q.length === 0 || stand !== standBeimStart) break;

			// ladeWarteschlange liefert nach Scan-Zeitpunkt geordnet. Die Tür nimmt bis zu 50; von 25
			// läuft nach einem Abbruch weniger noch einmal.
			const batchItems = q.slice(0, 25);
			const payload = baueNachbuchPayload(batchItems);

			const ok = await sendeBatch(payload, batchItems, q.length);
			if (!ok) break;
			syncedAny = true;
		}

		if (syncedAny && wartendeAnzahl === 0) {
			spieleErfolgston();
		}
	}

	/**
	 * Spielt eine Notfall-Sicherung zurück in die lokale Warteschlange; der Auto-Sync
	 * schiebt sie danach zum Server.
	 *
	 * item.id muss mitwandern: Sie ist der Idempotenz-Schlüssel, den der Server kennt
	 * (internal/api/theke/nachbuchen_schluessel.go). Ohne sie buchte dieselbe Datei, zweimal
	 * eingespielt, jeden Vorgang zweimal.
	 *
	 * Sicherungen in Format 1 (`action_type`/`barcode_id`) und
	 * Format 2 (`art`/`barcode`, mit Scan-Zeitpunkt) werden gleich behandelt.
	 * @param {File} file
	 */
	async function importiereWarteschlange(file) {
		try {
			const items = JSON.parse(await file.text());
			if (!Array.isArray(items)) throw new Error('Invalid format');

			// Was schon wartet, bleibt stehen: Die zweite Sicherung eines Rechners trägt die Vorgänge
			// der ersten noch einmal. Ein zweites Einreihen derselben ID wiese IndexedDB ab, und die
			// Datei gälte als unlesbar, obwohl ihre übrigen Vorgänge schon eingereiht sind.
			// eslint-disable-next-line svelte/prefer-svelte-reactivity -- lebt nur in diesem Aufruf
			const wartend = new Set((await ladeWarteschlange()).map((e) => e.id));
			let gelesen = 0;
			try {
				for (const roh of items) {
					const eintrag = normalisiereEintrag(roh);
					if (!eintrag) continue;
					gelesen++;
					if (wartend.has(eintrag.id)) continue;
					wartend.add(eintrag.id);
					await enqueueOfflineAction(eintrag);
				}
			} finally {
				// Auch nach einem Abbruch mittendrin: Was eingereiht ist, zählt und geht hinaus.
				await zaehleNeu();
				starteAbgleich();
			}
			return gelesen;
		} catch (e) {
			console.error(e);
			throw new Error('Die Sicherungsdatei ist nicht lesbar');
		}
	}

	// Der Dialog nennt den Ausweg, nicht nur die Gefahr: "Nicht ausschalten" ist an
	// einem Schulrechner keine Handlungsanweisung, die jemand bis Feierabend
	// durchhalten kann. Verlassen darf man sich darauf ohnehin nicht — beim
	// Herunterfahren von Windows bekommt der Browser oft keine Gelegenheit mehr,
	// diesen Dialog zu zeigen. Deshalb steht dieselbe Anweisung dauerhaft im Banner.
	function warneVorDemSchliessen(e) {
		if (wartendeAnzahl > 0) {
			e.preventDefault();
			const msg = `${anzahlText(wartendeAnzahl, 'Vorgang ist', 'Vorgänge sind')} nur auf diesem Rechner gespeichert. Bitte zuerst "Sicherung speichern", danach darf der Rechner aus.`;
			e.returnValue = msg;
			return msg;
		}
	}

	// Jede Anmeldung ruft init(), Abmelden und Sperre das Ergebnis. Listener und Uhr gibt es einmal
	// je Seite, ohne Anmeldung ruhen sie: Sonst nennte das Band dem nächsten Konto ein 401.
	let initialisiert = false;
	let angemeldet = false;
	function init() {
		angemeldet = true;
		abgelehnt = null;
		// Was wartet, geht mit der Anmeldung; gelesen nach dem Effekt, sonst hinge er an der Zahl.
		queueMicrotask(() => angemeldet && wartendeAnzahl > 0 && starteAbgleich());
		if (!initialisiert && typeof window !== 'undefined') {
			initialisiert = true;
			zaehleNeu();
			// Ob das Netz da ist, misst netzLage — navigator.onLine allein ist eine Behauptung.
			netzLage.beiRueckkehr(() => angemeldet && starteAbgleich());
			// War nur der Server weg, meldet der Browser nichts; die Live-Leitung kommt dann wieder.
			abonniere('connected', () => angemeldet && wartendeAnzahl > 0 && starteAbgleich());
			window.addEventListener('beforeunload', warneVorDemSchliessen);
			// Jede Minute ein Anlauf: Das online-Ereignis kann fehlen, und nach 5xx/429 endet die Runde.
			setInterval(() => {
				if (angemeldet && wartendeAnzahl > 0 && !netzLage.offline) starteAbgleich();
			}, 60000);
		}
		return () => (angemeldet = false);
	}

	return /** @satisfies {object} */ ({
		get ohneNetz() {
			return netzLage.offline;
		},
		get wartendeAnzahl() {
			return wartendeAnzahl;
		},
		get gleichtAb() {
			return gleichtAb;
		},
		get warteschlangeFehler() {
			return warteschlangeFehler;
		},
		/** Status und Grund der letzten Ablehnung, bei der Warten nicht hilft, sonst null. */
		get abgelehnt() {
			return abgelehnt;
		},
		zaehleNeu,
		starteAbgleich,
		beendeRunde,
		exportiereWarteschlange,
		importiereWarteschlange,
		init
	});
}

export const offlineSync = erzeugeOfflineSync();
