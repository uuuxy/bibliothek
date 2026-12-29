// Inaktivitäts-Wächter der Sitzung.
//
// Zwei Stufen, beide in den Einstellungen justierbar (0 = aus):
//   1. Theke leeren — der geladene Schüler/Lehrer verschwindet aus der Omnibox, damit
//      der nächste an der Theke nicht das Profil des vorigen sieht.
//   2. Sperrbildschirm — die ganze Anwendung wird verdeckt, und der Server sperrt die
//      Anmeldung: Bis das Passwort der angemeldeten Person eingegeben ist, beantwortet er
//      keine Anfrage mehr, auch nicht nach dem Neuladen oder in einem neuen Tab. Die
//      Anmeldung selbst läuft weiter (der 30-Minuten-Refresh hält Kiosk-Tabs über Nacht).
//
// Als Aktivität zählt nur echte Bedienung (AKTIVITAETS_EREIGNISSE). SSE-Pings und Poller
// zählen nicht — sonst wäre ein offener Tab nie inaktiv.
//
// Die Anmeldung gehört dem ganzen Browser. Für die Sperre zählt deshalb die Bedienung in
// jedem seiner Fenster, und gesperrt wie aufgeschlossen wird in allen zugleich. Ob gesperrt
// ist, sagt dabei allein der Server; die Fenster geben sich nur Bescheid (fensterSignale.js).

import { tick, untrack } from 'svelte';
import { apiFetch, registriereSitzungGesperrtHandler } from '../apiFetch.js';
import { abonniere } from '../liveEvents.js';
import { authStore, registriereStartPruefung } from './authStore.svelte.js';
import {
	beobachteAndereFenster,
	fristVorbei,
	meldeAktivitaet,
	meldeSperre
} from './fensterSignale.js';
import { netzLage } from './netzLage.svelte.js';
import { offlineSync } from './offlineSync.svelte.js';
import { stelleSperrSchildAuf } from '../components/auth/sperrSchild.js';
import { gibFokusZurueck } from '../components/ui/fokusFalle.js';
import { AKTIVITAETS_EREIGNISSE } from '../utils/leerlauf.js';
import { entsperreAmServer, leseSperrzustand, sperreBisZumServer } from './sperreAmServer.js';
import { thekeLeeren as thekeLeerenAusfuehren } from './thekeLeeren.js';

/** Mehr als einmal pro Sekunde muss die Uhr nicht neu gestellt werden. */
const DROSSEL_MS = 1000;

export class LeerlaufSperre {
	gesperrt = $state(false);
	/**
	 * Steht hinter dem Sperrbildschirm die aufgebaute Anwendung dieses Fensters? Dann bleibt sie
	 * stehen (App.svelte), damit Ungespeichertes die Sperre überlebt. Nach einem Start in die Sperre
	 * steht nichts dahinter: Aufgebaut wird erst mit dem Passwort.
	 */
	anwendungSteht = $state(false);
	/** Läuft gerade eine Wiederanmeldung (Passwort geht zum IMAP-Server)? */
	entsperreLaeuft = $state(false);
	entsperrFehler = $state(/** @type {string | null} */ (null));
	/** Minuten bis Theke leeren / Sperre; 0 = aus. Vorgaben wie im Backend. */
	thekeLeerenMinuten = $state(5);
	sperreMinuten = $state(15);

	/** @type {ReturnType<typeof setTimeout> | undefined} */
	#timerTheke;
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	#timerSperre;
	#letzteAktivitaet = 0;
	#laeuft = false;
	// Führt der Server die Anmeldung als gesperrt? Nur dann folgt dieses Fenster, wenn
	// nebenan aufgeschlossen wird. Kann er sie nicht sperren, ist nur dieses Fenster
	// verdeckt und geht allein mit dem Passwort auf.
	#amServerGesperrt = false;
	// Das Feld, in dem beim Sperren der Fokus stand: Dort geht es nach dem Aufschließen weiter.
	/** @type {Element | null} */
	#fokusVorDerSperre = null;
	#aktivitaetHandler = () => this.aktivitaet();
	/** Beendet, was der Wächter sonst noch beobachtet. @type {(() => void)[]} */
	#abmeldungen = [];
	// Ohne Netz fällig geworden, als so viele Vorgänge warteten; null heißt, es steht keine Sperre aus.
	#faelligBei = /** @type {number | null} */ (null);
	// Ohne `storage`-Ereignis (privates Fenster) erfährt ein gesperrtes Fenster erst beim
	// Hinsehen, dass nebenan aufgeschlossen wurde.
	#fokusHandler = () => void this.#folgeDemServer();
	// „Zurück“ holt die Anwendung aus dem Speicher des Browsers, wie sie verlassen wurde, auch wenn der
	// Server sie inzwischen gesperrt hat. Sie geht deshalb verdeckt hinein und fragt ihn, bevor sie aufgeht.
	// Eine Sperre, die dort noch nicht angekommen ist, bleibt fällig.
	#verlassenHandler = () => {
		if (!this.gesperrt) this.#verdecke(true);
	};

	/** Holt die Fristen vom Server; bei Fehler bleiben die Vorgaben. */
	async ladeFristen() {
		try {
			const res = await apiFetch('/api/einstellungen/sitzung');
			if (!res.ok) return;
			const d = await res.json();
			if (Number.isFinite(d.theke_leeren_minuten)) this.thekeLeerenMinuten = d.theke_leeren_minuten;
			if (Number.isFinite(d.sperre_minuten)) this.sperreMinuten = d.sperre_minuten;
		} catch {
			/* offline — Vorgaben gelten */
		}
		if (this.#laeuft && !this.gesperrt) this.#planeTimer();
	}

	/**
	 * Wächter scharf stellen (nach Login / Session-Restore). Idempotent. Der Aufrufer ist ein
	 * $effect (App.svelte): Was hier gelesen und geschrieben wird, darf ihn nicht neu anstoßen.
	 */
	start() {
		untrack(() => this.#stelleScharf());
	}

	#stelleScharf() {
		if (this.#laeuft) return;
		this.#laeuft = true;
		for (const ev of AKTIVITAETS_EREIGNISSE) {
			window.addEventListener(ev, this.#aktivitaetHandler, { passive: true });
		}
		window.addEventListener('focus', this.#fokusHandler);
		window.addEventListener('pagehide', this.#verlassenHandler);
		window.addEventListener('pageshow', this.#fokusHandler);
		this.#letzteAktivitaet = Date.now();
		this.#abmeldungen = [
			// Wer „Datenschutz & Sitzung" speichert, sendet `sitzungsfristen` über die SSE-Leitung. Sonst
			// liefe der zweite Arbeitsplatz bis zum nächsten F5 mit den alten Werten.
			abonniere('sitzungsfristen', () => this.ladeFristen()),
			netzLage.beiRueckkehr(() => this.#netzZurueck()),
			beobachteAndereFenster({
				beiSperre: () => this.#verdecke(true),
				beiEntsperrt: () => void this.#folgeDemServer(),
				beiAktivitaet: () => this.#fremdeAktivitaet()
			})
		];
		this.#planeTimer();
		// Nach einem Start in die Sperre (pruefeStart) ruhen Uhren und Live-Leitung. Sonst zählt er als
		// Bedienung: Wer sich anmeldet und gleich in den Katalog wechselt, hat hier noch nichts bedient.
		if (this.#amServerGesperrt) this.#verdecke(true);
		else if (this.gesperrt) this.sperren();
		else meldeAktivitaet(this.#letzteAktivitaet);
	}

	/**
	 * Beim Öffnen (authStore.restoreSession): Führt der Server die Anmeldung als gesperrt oder hat seit
	 * der Frist niemand gearbeitet, ist verdeckt, bevor die Anwendung zum ersten Mal gerendert wird.
	 * Solange das Programm zu ist, läuft keine Uhr, die sperren könnte.
	 * @param {boolean} amServer
	 * @returns {Promise<boolean>} ob verdeckt ist
	 */
	async pruefeStart(amServer) {
		if (!amServer) await this.ladeFristen();
		this.#amServerGesperrt = amServer;
		this.gesperrt = amServer || this.#fristVorbei();
		return this.gesperrt;
	}

	/** Seit der Frist hat weder hier noch in einem anderen Fenster jemand gearbeitet. */
	#fristVorbei() {
		return fristVorbei(this.sperreMinuten, this.#letzteAktivitaet);
	}

	/** Vor jeder Eingabe (sperrSchild.js): Schlief der Rechner so lange, stand die Uhr der Sperre still. */
	sperreNachSchlaf() {
		if (this.#laeuft && this.#fristVorbei()) this.sperren();
		return this.gesperrt;
	}

	/** Wächter abschalten (Logout). Hebt auch eine Sperre auf — ohne Sitzung gibt es nichts zu verdecken. */
	stop() {
		if (!this.#laeuft) return;
		this.#laeuft = false;
		for (const ev of AKTIVITAETS_EREIGNISSE) {
			window.removeEventListener(ev, this.#aktivitaetHandler);
		}
		window.removeEventListener('focus', this.#fokusHandler);
		window.removeEventListener('pagehide', this.#verlassenHandler);
		window.removeEventListener('pageshow', this.#fokusHandler);
		for (const abmelden of this.#abmeldungen) abmelden();
		this.#abmeldungen = [];
		this.#loescheTimer();
		this.#faelligBei = null;
		this.#amServerGesperrt = false;
		this.gesperrt = false;
		this.anwendungSteht = false;
		this.#fokusVorDerSperre = null;
		this.entsperrFehler = null;
	}

	/** Echte Bedienung: Uhr neu stellen. Im gesperrten Zustand zählt nichts. */
	aktivitaet() {
		if (!this.#laeuft || this.gesperrt) return;
		const jetzt = Date.now();
		// Betrag: Zurückgestellt zählte die Uhr des Rechners sonst lange keine Bedienung.
		if (Math.abs(jetzt - this.#letzteAktivitaet) < DROSSEL_MS) return;
		this.#letzteAktivitaet = jetzt;
		this.#planeTimer();
		// Steht eine Sperre aus, hebt eine Mausbewegung sie nicht auf: Nach dem Aufwachen fehlt das Netz noch
		// einige Sekunden. Entschieden wird in #netzZurueck.
		if (this.#faelligBei === null) meldeAktivitaet(jetzt);
	}

	/**
	 * In einem anderen Fenster dieses Browsers wird gearbeitet: Die Sperre wartet. Die Theke
	 * dieses Fensters leert sich trotzdem nach ihrer eigenen Frist — an ihr war niemand.
	 */
	#fremdeAktivitaet() {
		if (!this.#laeuft || this.gesperrt) return;
		this.#faelligBei = null;
		this.#planeSperre();
	}

	/** Theken-Ansicht leeren — die Liste lebt in stores/thekeLeeren.js, weil das Abmelden dasselbe braucht. */
	thekeLeeren() {
		thekeLeerenAusfuehren();
	}

	/**
	 * Die Frist ist abgelaufen: Theke leeren, verdecken, am Server sperren.
	 *
	 * Ohne Netz wird nicht gesperrt: Aufgeschlossen wird am Server, und ohne ihn lägen die
	 * offline gescannten Vorgänge hinter einer Tür, die niemand öffnen kann. Geleert wird die
	 * Theke trotzdem; die Sperre holt #netzZurueck nach.
	 */
	sperren() {
		if (!this.#laeuft) return;
		if (offlineSync.ohneNetz) {
			this.thekeLeeren();
			this.#loescheTimer();
			this.#faelligBei = offlineSync.wartendeAnzahl;
			return;
		}
		this.#verdecke(false);
		void this.#sperreAmServer();
	}

	/** Der Server hat eine Anfrage mit „gesperrt" beantwortet: anderes Fenster oder Höchstdauer. */
	vomServerGesperrt() {
		if (!this.#laeuft || this.#amServerGesperrt) return;
		this.#verdecke(true);
		meldeSperre(true);
	}

	/**
	 * Verdeckt dieses Fenster. Den Server fragt es nicht; mehrfach gerufen ändert sich nichts.
	 * @param {boolean} amServer  Der Server führt die Anmeldung als gesperrt.
	 */
	#verdecke(amServer) {
		this.thekeLeeren();
		this.#loescheTimer();
		authStore.haltLiveAn();
		if (amServer) this.#amServerGesperrt = true;
		if (this.gesperrt) return;
		this.entsperrFehler = null;
		// Bis eben war die Anwendung aufgebaut; sie bleibt hinter dem Sperrbildschirm stehen.
		this.#fokusVorDerSperre = document.activeElement;
		this.anwendungSteht = true;
		this.gesperrt = true;
	}

	/**
	 * Erst die ohne Netz gescannten Vorgänge, dann die Sperre: Hinter ihr nimmt der Server
	 * sie nicht an, und sie lägen bis zum Aufschließen nur auf diesem Rechner.
	 */
	async #sperreAmServer() {
		if (offlineSync.wartendeAnzahl > 0) await offlineSync.starteAbgleich();
		// Inzwischen aufgeschlossen: Eine verspätete Sperre träfe jemanden bei der Arbeit.
		const faellig = () => this.#laeuft && this.gesperrt && !this.#amServerGesperrt;
		if ((await sperreBisZumServer(faellig)) !== 'gesperrt' || !faellig()) return;
		this.#amServerGesperrt = true;
		meldeSperre(true);
	}

	/**
	 * Das Netz ist zurück. War die Sperre fällig, greift sie jetzt; nur wer seither ohne Netz gescannt
	 * hat, arbeitet weiter. Steht sie nur in diesem Fenster, geht sie noch einmal an den Server.
	 */
	#netzZurueck() {
		if (this.gesperrt) {
			if (!this.#amServerGesperrt) void this.#sperreAmServer();
		} else if (this.#faelligBei !== null) {
			const gescannt = offlineSync.wartendeAnzahl > this.#faelligBei;
			this.#faelligBei = null;
			if (gescannt) meldeAktivitaet(this.#letzteAktivitaet);
			else this.sperren();
		}
	}

	/**
	 * Schließt mit dem Passwort der angemeldeten Person auf. Der Server prüft es beim Server des
	 * Kontos und, wenn der nicht erreichbar ist, gegen den Prüfwert der Anmeldung.
	 * @param {string} passwort
	 */
	async entsperren(passwort) {
		if (!passwort) {
			this.entsperrFehler = 'Bitte Passwort eingeben';
			return false;
		}
		// Gesperrt wurde noch mit Netz, verloren ging es danach. „Netzwerkfehler" sagte
		// weder, dass Warten hilft, noch dass die gescannten Vorgänge gespeichert bleiben.
		if (offlineSync.ohneNetz) {
			this.entsperrFehler =
				'Ohne Netz lässt sich das Passwort nicht prüfen, die Anmeldung läuft über den Schulserver. ' +
				'Sobald die Verbindung zurück ist, geht es hier weiter; gescannte Vorgänge bleiben gespeichert.';
			return false;
		}
		this.entsperreLaeuft = true;
		this.entsperrFehler = null;
		try {
			const res = await entsperreAmServer(passwort, (konto) => this.#schliesseAuf(konto));
			if (res.ok) return true;
			// 401 heißt „Passwort falsch" oder „diese Anmeldung gibt es nicht mehr".
			if (res.status === 401 && (await leseSperrzustand()).zustand === 'beendet') {
				authStore.sitzungAbgelaufen();
				return false;
			}
			this.entsperrFehler = res.grund;
			return false;
		} catch (err) {
			this.entsperrFehler = err instanceof Error ? err.message : 'Netzwerkfehler';
			return false;
		} finally {
			this.entsperreLaeuft = false;
		}
	}

	/** @param {any} konto  Antwort des Servers wie bei der Anmeldung */
	#schliesseAuf(konto) {
		// Inzwischen abgemeldet: Die späte Antwort zeigte sonst kurz das Programm, bis der Server ablehnt.
		if (!this.gesperrt) return;
		this.#amServerGesperrt = false;
		this.gesperrt = false;
		this.entsperrFehler = null;
		// Erst wenn die Anwendung wieder sichtbar ist, nimmt das Feld den Fokus an.
		const feld = this.#fokusVorDerSperre;
		void tick().then(() => gibFokusZurueck(feld, document.body));
		authStore.uebernimmKonto(konto);
		this.#letzteAktivitaet = Date.now();
		meldeAktivitaet(this.#letzteAktivitaet);
		meldeSperre(false);
		this.#planeTimer();
		void this.ladeFristen();
	}

	/**
	 * Ein anderes Fenster hat aufgeschlossen oder abgemeldet. Ob das stimmt, sagt der Server —
	 * das Signal im Browser kann jeder auslösen, der davor sitzt.
	 */
	async #folgeDemServer() {
		if (!this.#laeuft || !this.gesperrt || !this.#amServerGesperrt) return;
		const stand = await leseSperrzustand();
		if (!this.#laeuft || !this.gesperrt) return;
		if (stand.zustand === 'beendet') authStore.sitzungAbgelaufen();
		if (stand.zustand !== 'offen') return;
		if (!this.#fristVorbei()) return this.#schliesseAuf(stand.konto);
		// Mit „Zurück“ erst nach der Frist wieder da: Aufgeschlossen hat niemand, die Uhr stand still.
		this.#amServerGesperrt = false;
		void this.#sperreAmServer();
	}

	#planeTimer() {
		clearTimeout(this.#timerTheke);
		if (this.thekeLeerenMinuten > 0) {
			this.#timerTheke = setTimeout(() => this.thekeLeeren(), this.thekeLeerenMinuten * 60_000);
		}
		this.#planeSperre();
	}

	#planeSperre() {
		clearTimeout(this.#timerSperre);
		if (this.sperreMinuten > 0) {
			this.#timerSperre = setTimeout(() => this.sperren(), this.sperreMinuten * 60_000);
		}
	}

	#loescheTimer() {
		clearTimeout(this.#timerTheke);
		clearTimeout(this.#timerSperre);
	}
}

export const leerlaufSperre = new LeerlaufSperre();

// Einmal beim Modul-Laden, wie der 401-Haken des authStore.
registriereSitzungGesperrtHandler(() => leerlaufSperre.vomServerGesperrt());
registriereStartPruefung((amServer) => leerlaufSperre.pruefeStart(amServer));
// Vor jedem Bauteil: Der Schild muss an window der erste Zuhörer sein (sperrSchild.js).
if (typeof window !== 'undefined') stelleSperrSchildAuf(leerlaufSperre);
