import {
	ladeWarteschlange,
	dequeueOfflineAction,
	enqueueOfflineAction,
	normalisiereEintrag
} from './offlineWarteschlange.js';
import { baueNachbuchPayload } from './offlineNachbuchPayload.js';
import { apiClient, leseApiFehler } from '../apiFetch.js';
import { spieleErfolgston } from '../utils/audio.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import { netzLage } from './netzLage.svelte.js';
import { anzahlText, verbindeSaetze } from '../utils/format.js';
import { exportiereWarteschlange } from './offlineSicherung.js';
import { zuPruefendeFuer } from './offlinePruefung.js';

// Endgueltige Ergebnisse: Der Eintrag ist erledigt und fliegt aus der Warteschlange.
// „wiederholen" ist das einzige, das NICHT endgueltig ist (Server nicht erreichbar, oder
// der Schluessel wird gerade gebucht) — dort endet die Runde.
const NACHBUCH_ENDGUELTIG = new Set([
	'ausgeliehen',
	'umgebucht',
	'bereits_ausgeliehen',
	'zurueckgegeben',
	'nur_reaktiviert',
	'nicht_gebucht',
	'veraltet',
	'bereits_gebucht'
]);

// Erledigt ist nur, was der Server entschieden hat. Acht der neun Antworten der Nachbuch-Tür
// sind endgültig (gebucht, umgebucht, schon dagewesen, abgelehnt): Der Eintrag gehört aus der
// Warteschlange. „wiederholen" heißt das Gegenteil (Server nicht erreichbar, oder derselbe
// Schlüssel wird gerade gebucht): Der Eintrag bleibt liegen, und die Runde endet. Ein Schlüssel
// ohne Antwort bleibt ebenfalls liegen: Schweigen ist kein Erfolg.
/**
 * @param {any} antwort
 * @param {import('./offlineWarteschlange.js').OfflineEintrag[]} batchItems
 * @returns {Promise<{ pruefen: { barcode: string, meldung: string }[], weiter: boolean }>}
 */
async function verarbeiteNachbuchErgebnisse(antwort, batchItems) {
	/** @type {{ barcode: string, meldung: string }[]} */
	const pruefen = [];
	let weiter = true;

	const versatz = Number(antwort?.uhr_versatz_sekunden ?? 0);
	if (Math.abs(versatz) > 60) {
		// Kein Abbruch: Der Server rechnet den Versatz selbst heraus. Die Zeile sagt nur,
		// dass die Uhr dieses Rechners deutlich falsch geht — das gehoert in die Wartung.
		console.warn(`Offline-Sync: Uhr dieses Rechners weicht um ${versatz} s ab.`);
	}

	// Nachschlagewerk als schlichtes Objekt, nicht als Map: In einer `.svelte.js` ist eine
	// gewoehnliche Map verboten (svelte/prefer-svelte-reactivity), und reaktiv muss hier
	// nichts sein — das Ding lebt nur fuer die Dauer dieser Auswertung.
	/** @type {Record<string, any>} */
	const nachSchluessel = Object.create(null);
	for (const e of antwort?.ergebnisse ?? []) if (e?.schluessel) nachSchluessel[e.schluessel] = e;

	for (const posten of batchItems) {
		const erg = nachSchluessel[posten.id];
		if (!erg || !NACHBUCH_ENDGUELTIG.has(erg.ergebnis)) {
			weiter = false;
			continue;
		}

		pruefen.push(...zuPruefendeFuer(posten, erg));
		await dequeueOfflineAction(posten.id);
	}
	return { pruefen, weiter };
}

// Sagt dem Bediener, was er von Hand klären muss — mit Barcode und Grund je Eintrag. Das
// Muster steht im Haus schon fertig (useFehlbestand: „n gelöscht, m übersprungen").
/** @param {{ barcode: string, meldung: string }[]} pruefen */
function meldeZuPruefende(pruefen) {
	if (pruefen.length === 0) return;
	const liste = pruefen.map((p) => `„${p.barcode}“: ${p.meldung}`).join('; ');
	const n = pruefen.length;
	const satz = n === 1 ? `Offline-Scan ${liste}` : `${n} Offline-Scans brauchen Prüfung: ${liste}`;
	melde(verbindeSaetze(satz, 'Bitte von Hand prüfen'), 'error');
}

function erzeugeOfflineSync() {
	let wartendeAnzahl = $state(0);
	let gleichtAb = $state(false);
	// Die Warteschlange ließ sich nicht lesen (Commit 5): Das Band sagt es, statt 0 zu zeigen.
	let warteschlangeFehler = $state(false);
	// Der Server hat den Stapel abgelehnt, und Warten hilft nicht (4xx): Status und Grund.
	/** @type {{ status: number, grund: string } | null} */
	let abgelehnt = $state(null);

	async function zaehleNeu() {
		try {
			const q = await ladeWarteschlange();
			wartendeAnzahl = q.length;
			warteschlangeFehler = false;
		} catch {
			warteschlangeFehler = true;
		}
	}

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
		try {
			const res = await apiClient.post('/api/action/nachbuchen', payload);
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
			meldeZuPruefende(pruefen);
			await zaehleNeu();
			if (!weiter) return false;

			// Network Jitter: 200-500 ms Pause vor dem nächsten Batch, damit mehrere
			// Geräte nach einer Offline-Phase nicht im Gleichtakt auf den Server laufen.
			//
			// Math.random() ist hier bewusst richtig und kein Sicherheitsmangel
			// (SonarQube javascript:S2245 meldet jede Verwendung): Das Ergebnis ist eine
			// Wartedauer, kein Geheimnis. Es schützt nichts, identifiziert nichts und ist
			// für niemanden von Vorteil, wenn er es vorhersagt. Eine kryptografische
			// Quelle brächte hier keinerlei Schutz — nur Aufwand.
			if (queueLength > 50) {
				const jitter = 200 + Math.random() * 300; // NOSONAR — Jitter, kein Sicherheitskontext (siehe Kommentar oben; S2245 ist hier ein False Positive)
				await new Promise((resolve) => setTimeout(resolve, jitter));
			}
			return true;
		} catch (err) {
			console.warn('Offline-Sync: Netzwerkfehler beim Batch-Versand:', err);
			return false;
		}
	}

	// Ein Lauf zur Zeit. Wer während eines Laufs ruft, wartet auf dessen Ende — die Sperre
	// nach Inaktivität lässt so erst die Warteschlange durch (leerlaufSperre).
	/** @type {Promise<void> | null} */
	let laufenderSync = null;
	function starteAbgleich() {
		if (netzLage.offline) return Promise.resolve();
		laufenderSync ??= sendeWarteschlange().finally(() => {
			laufenderSync = null;
		});
		return laufenderSync;
	}

	async function sendeWarteschlange() {
		gleichtAb = true;
		// finally: Wirft etwas in der Runde, bliebe die Anzeige sonst für immer auf „gleicht ab".
		try {
			await sendeRunden();
		} finally {
			gleichtAb = false;
		}
	}

	async function sendeRunden() {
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
			if (q.length === 0) break;

			// ladeWarteschlange liefert nach Scan-Zeitpunkt geordnet.
			//
			// Portion 25 (Vorgabe des Plans): Die Tuer nimmt bis zu 50, aber jede Portion
			// laeuft in EINER Transaktion je Eintrag, und eine kleinere Portion laesst nach
			// einem Abbruch weniger erneut laufen.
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
	 * item.id muss mitwandern: Diese ID ist der Idempotenz-Schlüssel, den der Server kennt
	 * (siehe baueNachbuchPayload und internal/api/theke/nachbuchen_schluessel.go). Ohne sie vergibt
	 * normalisiereEintrag eine frische UUID, und dieselbe Datei zweimal eingespielt würde
	 * jede Aktion zweimal ausführen. Bei zehn Kiosk-Rechnern mit
	 * einem gemeinsamen Sicherungsordner ist doppeltes Einspielen der Normalfall,
	 * nicht der Ausnahmefall: Zwei Admins, oder einer, der unsicher ist, ob er es
	 * schon getan hat. Mit dem Schlüssel ist der zweite Durchlauf wirkungslos.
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
		const ruhe = () => (angemeldet = false);
		if (initialisiert || typeof window === 'undefined') return ruhe;
		initialisiert = true;
		zaehleNeu();
		// Ob das Netz da ist, misst netzLage — navigator.onLine allein ist eine Behauptung.
		netzLage.beiRueckkehr(() => angemeldet && starteAbgleich());
		window.addEventListener('beforeunload', warneVorDemSchliessen);
		// Jede Minute ein Anlauf: Das online-Ereignis kann fehlen, und nach 5xx/429 endet die Runde.
		setInterval(() => {
			if (angemeldet && wartendeAnzahl > 0 && !netzLage.offline) starteAbgleich();
		}, 60000);
		return ruhe;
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
		exportiereWarteschlange,
		importiereWarteschlange,
		init
	});
}

export const offlineSync = erzeugeOfflineSync();
