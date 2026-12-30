import { apiFetch } from '../apiFetch.js';

class UIStore {
	#activeTab = $state('kiosk');
	/**
	 * Verlassen-Schutz: Ein Bildschirm mit ungespeicherter Arbeit trägt hier über
	 * schuetzeUngespeichertes (stores/verlassenSchutz.svelte.js) eine Funktion ein, die sagt,
	 * ob gerade etwas verloren ginge. Der Setter von activeTab fragt sie an einer Stelle, statt
	 * an den ~40 Stellen, die den Tab setzen (Seitenleiste, Router, Deep-Links, Escape-Regel).
	 * Blockiert der Wächter, bleibt das Ziel in blockierterWechsel stehen; die gemeinsame
	 * Rückfrage ruft danach bleibe() oder erzwingeWechsel().
	 * @type {(() => boolean) | null}
	 */
	verlassenSperre = null;
	/** Ziel eines angehaltenen Wechsels; null = nichts offen. */
	blockierterWechsel = $state(/** @type {string | null} */ (null));
	/**
	 * Läuft bei jedem Wechsel zur Ausleihe, auch wenn sie schon offen ist. Die Omnibox trägt
	 * hier ein, was dem Scanfeld den Fokus zurückgibt: Sonst bliebe nach einem Klick auf
	 * „Ausleihe" der Fokus auf dem Knopf der Seitenleiste, und der nächste Scan liefe ohne
	 * Meldung ins Leere. Hier und nicht in der Seitenleiste, weil auch Escape, Router und „Zur
	 * Startseite" zur Ausleihe führen.
	 * @type {(() => void) | null}
	 */
	beimWechselZurTheke = null;

	/** Der Bildschirm vor dem jetzigen: Die Hilfe öffnet das Kapitel, das zu ihm gehört. */
	vorigerBildschirm = 'kiosk';

	/**
	 * Die Seite, aus der die offene Leserakte aufging (Mahnwesen, Abgänger): Das Kreuz der Akte führt
	 * dorthin zurück. null heißt, sie ging in der Leserdatei auf, oder es steht keine da.
	 */
	leserakteAus = $state(/** @type {string | null} */ (null));
	/** Ob diese Seite wieder dasteht, weil ihre Leserakte zuging: Dann bleibt sie, wie sie war. */
	zurueckAusLeserakte = false;
	/**
	 * Die Seite, aus der die offene Buchakte aufging: Ihr Pfeil führt dorthin zurück, ebenso die Maske,
	 * die aus ihr aufging, wenn es den Titel nicht mehr gibt (verlasseBuchakte). Gesetzt im Router.
	 */
	buchakteAus = $state('media_catalog');

	get activeTab() {
		return this.#activeTab;
	}
	/** @param {string} id */
	#wechsle(id) {
		if (id !== this.#activeTab) {
			this.zurueckAusLeserakte = id === this.leserakteAus;
			this.leserakteAus = id === 'students_dir' && this.requestedStudentId ? this.#activeTab : null;
			this.vorigerBildschirm = this.#activeTab;
		}
		this.#activeTab = id;
		if (id === 'kiosk') this.beimWechselZurTheke?.();
	}
	/** @param {string} id */
	set activeTab(id) {
		if (id !== this.#activeTab && this.verlassenSperre?.()) {
			this.blockierterWechsel = id;
			return;
		}
		this.#wechsle(id);
	}
	/** Der Mensch hat sich fürs Bleiben entschieden: nichts passiert, der Dialog geht zu. */
	bleibe() {
		this.blockierterWechsel = null;
	}
	/** Der Mensch verwirft die Arbeit: der angehaltene Wechsel wird ausgeführt. */
	erzwingeWechsel() {
		this.verlasseOhneRueckfrage(this.blockierterWechsel);
	}
	/**
	 * Wechselt ohne den Wächter zu fragen; ungespeicherte Arbeit geht verloren.
	 * @param {string | null} ziel
	 */
	verlasseOhneRueckfrage(ziel) {
		this.blockierterWechsel = null;
		this.verlassenSperre = null;
		if (ziel !== null) this.#wechsle(ziel);
	}
	selectedBook = $state(/** @type {any} */ (null));
	/**
	 * Was der Doppelpfeil der Seitenleiste zuletzt gewählt hat: true eingeklappt, false
	 * ausgeklappt. Ohne Wahl (null) entscheidet die Fensterbreite, siehe Seitenleiste.svelte.
	 */
	sidebarWahl = $state(/** @type {boolean | null} */ (null));
	pendingReservierungen = $state(0);
	/** Vorgemerkte Bücher im Regal (Reiter „Reservierungen“): Jemand legt sie für die Schüler zurück. */
	zurueckzulegen = $state(0);
	/** Nicht abgeholte Bücher im Abholfach (derselbe Reiter): Jemand stellt sie zurück ins Regal. */
	zurueckzustellen = $state(0);
	/**
	 * Exemplare ohne gedrucktes Etikett. Liegt hier und nicht im Bestellwesen, weil die
	 * Zahl die SEITENLEISTE speist: Die Arbeit wartet im Druck-Center, also gehoert der
	 * Zaehler an dessen Navigationsziel. Vorher stand sie als Banner ueber dem
	 * Bestellbedarf — einer Seite, die damit nichts zu tun hat.
	 */
	offeneEtiketten = $state(0);
	// Offene Anliegen der Lehrkräfte (Reiter „Meldungen" unter Bestellungen). Die Zahl am
	// Menüpunkt zeigt sie auch dem, der gerade nichts bestellen will.
	offeneAnliegen = $state(0);
	isInitialRouteMatched = $state(false);
	/**
	 * Aus einer anderen Ansicht (Mahnwesen/Abgänger) angefordertes Schülerprofil.
	 * Zentral im Store, bewusst NICHT localStorage: welches Profil DU gerade ansiehst,
	 * ist Session-lokal und nicht PC-übergreifend zu teilen (Multi-PC). Schuelerdatei
	 * greift die ID auf, öffnet das Profil und setzt sie zurück.
	 */
	requestedStudentId = $state(/** @type {string | null} */ (null));
	/** Reiter, auf dem die angeforderte Akte öffnet; ohne Angabe „Ausleihen". */
	requestedStudentReiter = $state(/** @type {'ausleihen' | 'gebuehren' | null} */ (null));

	/**
	 * Öffnet die Akte eines Lesers aus einer anderen Ansicht heraus. Wer nach den Büchern fragt
	 * (Mahnliste, Abgänger), landet auf „Ausleihen"; wer nach dem Geld fragt, auf „Gebühren &
	 * Schäden".
	 * @param {string} id
	 * @param {'ausleihen' | 'gebuehren'} [reiter]
	 */
	oeffneAkte(id, reiter = 'ausleihen') {
		this.requestedStudentId = id;
		this.requestedStudentReiter = reiter;
		this.activeTab = 'students_dir';
	}
	/**
	 * Aus einem System-Alert angeforderte Kategorie der Einstellungen (ihre id, z. B.
	 * 'erreichbarkeit'). Gleiche Mechanik wie requestedStudentId: Einstellungen greift den
	 * Wert auf und setzt ihn zurück. Damit verweist ein Alert direkt dorthin, wo sich das
	 * Problem beheben lässt, statt den Nutzer auf der ersten Kategorie abzusetzen.
	 */
	requestedSettingsTab = $state(/** @type {string | null} */ (null));
	/**
	 * Angeforderter Reiter des Druck-Centers, gleiche Mechanik. Das Bestellwesen weist
	 * auf offene Etiketten hin und schickt von dort direkt in die Nachdruck-Liste —
	 * ohne den Hinweis "wechseln Sie bitte ins Druck-Center und dann auf den dritten
	 * Reiter", der eine Arbeit beschreibt, die das Programm selbst erledigen kann.
	 */
	requestedDruckCenterTab = $state(/** @type {string | null} */ (null));
	/**
	 * Vorbelegung für den Filter der Nachdruck-Liste. Die Bestellhistorie verweist damit
	 * auf genau den Titel, den man dort gerade ansieht — statt den Benutzer die Liste
	 * noch einmal von Hand durchsuchen zu lassen, obwohl das Programm den Titel kennt.
	 */
	requestedEtikettenFilter = $state(/** @type {string | null} */ (null));

	/**
	 * Holt eine Zahl der Seitenleiste. Ein fehlender Zähler hält die Navigation nicht auf: Ohne
	 * Antwort bleibt die letzte Zahl stehen.
	 * @param {'pendingReservierungen' | 'zurueckzulegen' | 'zurueckzustellen' | 'offeneAnliegen' | 'offeneEtiketten'} feld
	 * @param {string} adresse
	 */
	async #holeZahl(feld, adresse) {
		try {
			const res = await apiFetch(adresse);
			if (res.ok) this[feld] = (await res.json()).anzahl ?? 0;
		} catch {
			/* Der nächste Takt fragt wieder. */
		}
	}

	fetchPendingReservierungen() {
		return this.#holeZahl('pendingReservierungen', '/api/reservierungen/klassensatz/anzahl');
	}

	fetchZurueckzulegen() {
		return this.#holeZahl('zurueckzulegen', '/api/vormerkungen/zuruecklegen/anzahl');
	}

	fetchZurueckzustellen() {
		return this.#holeZahl('zurueckzustellen', '/api/vormerkungen/nicht-abgeholt/anzahl');
	}

	fetchOffeneAnliegen() {
		return this.#holeZahl('offeneAnliegen', '/api/anliegen/anzahl');
	}

	fetchOffeneEtiketten() {
		return this.#holeZahl('offeneEtiketten', '/api/exemplare/etiketten-offen/anzahl');
	}
}

export const uiStore = new UIStore();
