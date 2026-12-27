// stores/bestellStore.svelte.js
// Zustand und Logik des Bestellwesens: Lieferanten, Warenkorb, Titel-Suche,
// Zulauf und Bestellbedarf. Die Views (Bestellwesen & Kinder) bleiben rein
// darstellend.

import {
	apiClient,
	apiGet,
	apiPost,
	apiPut,
	apiDelete,
	leseApiFehler,
	FRIST_MAILVERSAND_MS
} from '../apiFetch.js';
import { snackbars } from './snackbars.svelte.js';
import { warenkorb } from './warenkorb.svelte.js';
import { fehlertext } from '../utils/fehlertext.js';
import { MITTEL, MITTEL_REIHENFOLGE, mittelVorschlag } from '../components/bestellungen/mittel.js';
import { nachlassFuer, summeNachNachlass } from '../components/bestellungen/nachlass.js';
import { bestellMeldung, topfSatz } from '../components/bestellungen/bestellMeldung.js';

/** @typedef {import('../components/bestellungen/mittel.js').Mittel} Mittel */
/** @typedef {{ id: string, name: string, email: string, customerNumber: string, ist_hauptlieferant?: boolean, kundennummer_schultraeger?: string, nachlass_land?: number, nachlass_schultraeger?: number, nachlass_je_topf?: Record<string, number> }} Supplier */
/** @typedef {{ id: string, titel: string, autor: string, isbn: string, verlag: string, cover_url: string, menge: number, preis: number, preis_vorschlag: number, ist_lernmittel: boolean, mittel: Mittel }} CartItem */
/** @typedef {{ mittel: Mittel, label: string, traeger: string, items: CartItem[], menge: number, summe: number, satz: number | null, netto: number }} Warenkorbgruppe */

class BestellStore {
	/** @type {Supplier[]} */
	suppliers = $state([]);
	selectedSupplierId = $state('');
	selectedSupplier = $derived(this.suppliers.find((s) => s.id === this.selectedSupplierId) ?? null);

	/** Der Warenkorb der Bücherei, wie ihn der Server führt (stores/warenkorb.svelte.js). */
	get cart() {
		return warenkorb.positionen;
	}
	totalQty = $derived(this.cart.reduce((sum, i) => sum + i.menge, 0));
	/**
	 * Der Warenkorb nach Topf: Lernmittelfreiheit des Landes und Schülerbücherei des Schulträgers,
	 * jede Gruppe mit eigener Summe. Eine Bestellung = ein Topf — beim Auslösen entsteht je
	 * nicht-leerer Gruppe eine eigene Bestellung an denselben Händler (zwei Mails, zwei
	 * Anschreiben), weil der Händler Nachlass und Rechnungsweg nach dem Topf richtet.
	 * Leere Gruppen fehlen: Ein leerer Abschnitt „Schülerbücherei" unter jedem
	 * Lernmittel-Warenkorb wäre Rauschen. summe ist die Summe der Ladenpreise, netto die nach dem
	 * Nachlass des gewählten Lieferanten für diesen Topf (satz); ohne Lieferant gibt es keinen Satz.
	 * @type {Warenkorbgruppe[]}
	 */
	gruppen = $derived(
		MITTEL_REIHENFOLGE.map((mittel) => {
			const items = this.cart.filter((i) => i.mittel === mittel);
			const summe = items.reduce((sum, i) => sum + i.menge * (Number(i.preis) || 0), 0);
			const satz = nachlassFuer(this.selectedSupplier, mittel);
			return {
				mittel,
				...MITTEL[mittel],
				items,
				menge: items.reduce((sum, i) => sum + i.menge, 0),
				summe,
				satz,
				netto: satz === null ? summe : summeNachNachlass(items, satz)
			};
		}).filter((g) => g.items.length > 0)
	);
	/** Was die Bestellungen kosten: je Topf nach dem Nachlass des gewählten Lieferanten. */
	total = $derived(this.gruppen.reduce((sum, g) => sum + g.netto, 0));
	submitting = $state(false);
	/**
	 * Idempotenz-Schlüssel des laufenden Absende-Vorgangs (Doppelklick-Schutz), einer je
	 * Topf: Ein gemischter Warenkorb schickt zwei Bestellungen, und ein wiederholter
	 * Versuch nach einem Netzfehler darf die schon durchgelaufene nicht verdoppeln, die
	 * gescheiterte aber nachholen.
	 *
	 * Gemerkt wird der Schlüssel mit dem Inhalt, für den er gilt (`signatur`): Ginge nach
	 * einer verlorenen Antwort und einem geänderten Warenkorb derselbe Schlüssel mit anderem
	 * Inhalt hinaus, antwortete der Server mit der alten Bestellung, und der geänderte
	 * Warenkorb wäre still verschwunden, während die Oberfläche Erfolg meldet.
	 * @type {Partial<Record<Mittel, { signatur: string, key: string }>>}
	 */
	pendingIdempotencyKeys = {};
	/** Die Wahl von Hand mit dem Lieferanten, für den sie gilt. @type {{ lieferant: string, an: boolean } | null} */
	#barcodeWahl = $state(null);
	/** „Barcodes mitschicken“, einmal je Bestellung; vorbelegt beim Hauptlieferanten, er beklebt selbst. */
	get attachBarcodes() {
		const wahl = this.#barcodeWahl;
		if (wahl?.lieferant === this.selectedSupplierId) return wahl.an;
		return Boolean(this.selectedSupplier?.ist_hauptlieferant);
	}
	set attachBarcodes(an) {
		this.#barcodeWahl = { lieferant: this.selectedSupplierId, an };
	}
	/** Systemeinstellungen, Vorgabe an wie im Backend: Arbeitet das Bestellwesen mit Preisen (sonst
	 * verschwänden Preisfeld und Beträge, bis die Antwort da ist)? Fragt es vor dem Senden? */
	preiseErfassen = $state(true);
	rueckfrage = $state(true);
	/** Es gibt einen Hauptlieferanten, aber keine öffentliche Adresse: Seine Bestellmails gehen ohne
	 * Bestätigungs-Link hinaus. Vorgabe aus, sonst blitzte die Warnung beim Öffnen auf. */
	bestelllinkOhneAdresse = $state(false);

	searchQuery = $state('');
	/** @type {any[]} */
	searchResults = $state([]);
	showDropdown = $state(false);
	searchLoading = $state(false);
	// Die DNB hat auf die jüngste Suche nicht geantwortet: Die Treffer stammen dann nur aus
	// dem eigenen Katalog, und die Trefferliste sagt es.
	dnbAusfall = $state(false);
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	#searchTimeout;
	#searchSeq = 0;

	/** @type {any[]} */
	recommendations = $state([]);
	/** Worauf der Bestellbedarf rechnet: Ohne das hieße eine leere Liste „es fehlt nichts". */
	bedarfGrundlage = $state({ kinder: 0, kinder_mit_schulbuch: 0, ausgeschaltet: false });
	/** @type {any[]} */
	incomingShipments = $state([]);
	/** Der Grund, wenn eine Liste nicht kam (lieferanten, zulauf, bedarf, konfiguration); die Seite
	 * zeigt ihn. Ohne Eintrag steht die Antwort noch aus, ein leerer heißt: sie kam. */
	nichtGeladen = $state(/** @type {Record<string, string>} */ ({}));

	/** Zeitpunkt des letzten vollständigen Ladens (0 = noch nie). */
	#zuletztGeladen = 0;
	/** Je Liste die Nummer ihrer jüngsten Anfrage. @type {Record<string, number>} */
	#laeufe = {};

	/**
	 * Lädt die Arbeitsdaten des Bestellwesens.
	 *
	 * Der Store ist ein Singleton, seine Daten überleben den Unmount der Ansicht, und Bestellwesen
	 * wird bei jedem Tab-Wechsel neu aufgebaut. Deshalb stehen vorhandene Daten sofort da und
	 * werden erst nach frischeDauerMs im Hintergrund aufgefrischt. Nach jeder verändernden
	 * Aktion (Wareneingang, Bestellung) laden die Aufrufer ohnehin gezielt neu, Zulauf und Bedarf
	 * außerdem ihre Reiter beim Öffnen (Wareneingang.svelte, Bestellbedarf.svelte).
	 */
	async init() {
		const frischeDauerMs = 60_000;
		const alter = Date.now() - this.#zuletztGeladen;

		if (this.#zuletztGeladen !== 0 && alter < frischeDauerMs) {
			return; // Daten sind da und frisch genug — nichts tun.
		}
		if (this.#zuletztGeladen !== 0) {
			// Daten sind da, aber älter: im Hintergrund auffrischen. Bewusst ohne await —
			// die Ansicht zeigt sofort den vorhandenen Stand.
			void this.#ladeAlles();
			return;
		}
		await this.#ladeAlles(); // Erster Aufruf: es gibt noch nichts zu zeigen.
	}

	async #ladeAlles() {
		const ergebnisse = await Promise.all([
			this.loadSuppliers(),
			this.loadIncomingShipments(),
			this.loadRecommendations(),
			this.loadKonfiguration()
		]);
		// Nur vollen Erfolg als "frisch" stempeln: Nach einem Netzwerkfehler soll der
		// nächste Mount sofort erneut laden, nicht 60 Sekunden leere Listen zeigen.
		if (ergebnisse.every(Boolean)) {
			this.#zuletztGeladen = Date.now();
		}
	}

	// Holt eine Liste; false heißt, sie kam nicht, und ihr Grund steht in nichtGeladen. Statt eines
	// Leerzustands zeigt die Seite dann ihn: „Keine Lieferanten" wäre eine falsche Auskunft. Es gilt
	// die jüngste Anfrage je Liste: Eine späte Antwort brächte eben Eingebuchtes zurück, eine späte
	// Absage nennte einen Fehler, obwohl die Liste kam.
	/** @param {string} name @param {string} url @param {(antwort: any) => void} uebernimm */
	async #hole(name, url, uebernimm) {
		const lauf = (this.#laeufe[name] = (this.#laeufe[name] ?? 0) + 1);
		try {
			const liste = (await apiGet(url)) || [];
			if (lauf !== this.#laeufe[name]) return true;
			uebernimm(liste);
			this.nichtGeladen = { ...this.nichtGeladen, [name]: '' };
			return true;
		} catch (e) {
			if (lauf === this.#laeufe[name]) {
				this.nichtGeladen = { ...this.nichtGeladen, [name]: fehlertext(e) };
			}
			return false;
		}
	}

	// Die Loader melden zurück, ob sie durchkamen: #ladeAlles stempelt den Cache nur bei vollem
	// Erfolg, sonst lädt der nächste Mount sofort neu.
	async loadSuppliers() {
		const kam = await this.#hole('lieferanten', '/api/lieferanten', (l) => (this.suppliers = l));
		// Auswahl per ID stabil halten; Index-basierte Auswahl kippt bei Reload/Umsortierung
		//
		// Vorgewählt wird der als Standard hinterlegte Lieferant: Einmal vergessen hieße, die
		// Bestellung geht an den falschen raus.
		const standard = this.suppliers.find((s) => s.ist_hauptlieferant);
		const auswahlUngueltig = !this.suppliers.some((s) => s.id === this.selectedSupplierId);

		// Der hinterlegte Standard greift auch, wenn schon eine gültige Auswahl steht. Sonst bliebe
		// ein neu markierter Standard an der Oberfläche wirkungslos.
		//
		// Nur bei LEEREM Warenkorb: Mitten in einer angefangenen Bestellung darf der
		// Lieferant nicht unter der Hand wechseln, sonst geht sie an den falschen raus.
		const standardWeicht = standard && standard.id !== this.selectedSupplierId;
		if (auswahlUngueltig || (this.cart.length === 0 && standardWeicht)) {
			this.selectedSupplierId = (standard ?? this.suppliers[0])?.id ?? '';
		}
		return kam;
	}

	/** Anzeige-Regeln des Bestellwesens laden. Bei einem Fehler, den apiGet meldet, bleiben die Werte
	 * stehen: Fiele bestelllinkOhneAdresse auf `false`, verschwände der Hinweis darauf
	 * (BestelllinkHinweis), und die nächsten Bestellmails gingen ohne Bestätigungs-Link hinaus. Nur
	 * die Rückfrage geht wieder an: Ohne Auskunft des Servers fragt die Seite. */
	async loadKonfiguration() {
		try {
			const daten = await apiGet('/api/bestellungen/konfiguration');
			this.preiseErfassen = daten?.preise_erfassen ?? true;
			this.rueckfrage = daten?.bestellrueckfrage_aktiv ?? true;
			this.bestelllinkOhneAdresse = daten?.bestelllink_ohne_adresse ?? false;
			this.nichtGeladen = { ...this.nichtGeladen, konfiguration: '' };
			return true;
		} catch (e) {
			// Bewusst KEIN Zurücksetzen: Ein unbekannter Zustand ist nicht „kein Problem".
			this.rueckfrage = true;
			this.nichtGeladen = { ...this.nichtGeladen, konfiguration: fehlertext(e) };
			return false;
		}
	}

	async loadIncomingShipments() {
		return this.#hole('zulauf', '/api/bestellungen/zulauf', (l) => (this.incomingShipments = l));
	}

	async loadRecommendations() {
		return this.#hole('bedarf', '/api/bestellungen', ({ zeilen = [], ...grundlage }) => {
			this.recommendations = zeilen;
			this.bedarfGrundlage = { ...this.bedarfGrundlage, ...grundlage };
		});
	}

	/**
	 * Legt einen Lieferanten an, in den Namen der Anfrage wie beim Ändern (lieferantFormular.js):
	 * kundennummer_schultraeger ist das zweite Kundenkonto für die Schülerbücherei, leer dieselbe
	 * Nummer (Migration 109); die beiden Sätze sind Prozent Nachlass je Topf (Migration 212). Ein
	 * Fehler geht an den Aufrufer, die Meldung zeigt apiFetch: Das Formular behält dann die
	 * Eingabe (LieferantAnlegen.svelte).
	 * @param {Omit<Supplier, 'id'>} lieferant
	 */
	async addSupplier(lieferant) {
		if (!lieferant.name || !lieferant.email || !lieferant.customerNumber) return;
		// Auch nach einem Fehler neu laden: Ging nur die Antwort verloren, steht er schon in der Liste.
		await apiPost('/api/lieferanten', lieferant).finally(() => this.loadSuppliers());
	}

	/**
	 * Schickt die geänderten Felder eines Lieferanten (lieferantFormular.js). Der Server schreibt
	 * nur, was der Rumpf nennt. Ein Fehler geht an den Aufrufer wie beim Anlegen; die Zeile
	 * bleibt dann offen.
	 * @param {string} id @param {Record<string, any>} aenderung
	 */
	async editSupplier(id, aenderung) {
		await apiPut(`/api/lieferanten/${id}`, aenderung);
		await this.loadSuppliers();
		snackbars.addToast('Lieferant aktualisiert', 'success');
	}

	/** Meldet das Löschen wie das Ändern; einen Fehler meldet apiFetch. @param {string} id */
	async removeSupplier(id) {
		await apiDelete(`/api/lieferanten/${id}`)
			.then(() => {
				// Auch ohne die neue Liste ist er weg: Sonst bliebe er beim Bestellen gewählt.
				this.suppliers = this.suppliers.filter((s) => s.id !== id);
				return this.loadSuppliers();
			})
			.then(() => snackbars.addToast('Lieferant gelöscht', 'success'))
			.catch(() => {});
	}

	handleSearchInput() {
		clearTimeout(this.#searchTimeout);
		const raw = this.searchQuery.trim();
		// „Keine Titel gefunden“ gilt der Suche davor; was gefunden ist, bleibt beim Weitertippen stehen.
		if (raw.length < 2 || this.searchResults.length === 0) this.#leereTreffer();
		if (raw.length >= 2) {
			this.#searchTimeout = setTimeout(() => this.#performSearch(raw), 300);
			return;
		}
		// Auch was noch unterwegs ist, gilt nicht mehr: Die Liste ginge unter dem leeren Feld wieder auf.
		this.#searchSeq++;
		this.searchLoading = false;
	}

	/**
	 * Sofort suchen statt nach 300 ms, für den Scanner: Ein gescannter Code ist vollständig. Derselbe
	 * Weg (#performSearch), damit es nicht zwei Suchen mit verschiedenen Regeln gibt. Hat der nächste
	 * Scan diesen überholt, bekommt er keine Treffer: Was in der Liste steht, gehört nicht zu ihm.
	 * @param {string} query
	 */
	async sucheSofort(query) {
		clearTimeout(this.#searchTimeout);
		this.searchQuery = query;
		const seq = this.#searchSeq + 1; // die Nummer, die #performSearch jetzt vergibt
		await this.#performSearch(String(query).trim());
		return seq === this.#searchSeq ? this.searchResults : [];
	}

	/** @param {string} query */
	async #performSearch(query) {
		// Sequenznummer verwirft Out-of-Order-Antworten (DNB/Google-Latenzen schwanken stark)
		const seq = ++this.#searchSeq;
		this.searchLoading = true;
		try {
			// Die rohe Antwort statt apiPost: Den Ausfall der DNB nennt ein Kopf, weil der
			// Rumpf die Liste der Treffer ist.
			const res = await apiClient.post('/api/bestellungen/suche', { query });
			if (seq !== this.#searchSeq) return;
			if (!res.ok) {
				snackbars.addToast(await leseApiFehler(res), 'error');
				this.#leereTreffer();
				return;
			}
			const antwort = await res.json();
			if (seq !== this.#searchSeq) return;
			this.searchResults = antwort || [];
			this.dnbAusfall = res.headers.get('X-DNB-Ausfall') === '1';
			this.showDropdown = true; // auch ohne Treffer: Die Liste sagt dann „Keine Titel gefunden“
		} catch {
			if (seq === this.#searchSeq) this.#leereTreffer();
		} finally {
			if (seq === this.#searchSeq) this.searchLoading = false;
		}
	}

	#leereTreffer() {
		this.searchResults = [];
		this.dnbAusfall = false;
		this.showDropdown = false;
	}

	/** Leert das Feld auf demselben Weg wie jemand, der es von Hand löscht. */
	resetSearch() {
		this.searchQuery = '';
		this.handleSearchInput();
	}

	/** Beim Abmelden: Suche und Barcode-Wahl gehören dem, der sie getroffen hat. */
	verwirf() {
		this.resetSearch();
		this.#barcodeWahl = null;
	}

	/**
	 * Legt das Buch mit der Menge in den Warenkorb. Liegt es schon darin, zählt der Server die Menge
	 * dazu; Topf und ein getippter Preis bleiben.
	 * @param {any} book @param {number} menge
	 */
	async addToCart(book, menge = 1) {
		const titelId = book.titel_id ?? book.id;
		// Der DNB-Ladenpreis (MARC21 020 $c) als VORSCHLAG: Der Warenkorb unterscheidet damit einen
		// übernommenen Preis von einem getippten.
		const vorschlag = Number(book.preis_vorschlag) || 0;
		const kam = await warenkorb.lege({
			titel_id: titelId,
			menge,
			preis_vorschlag: vorschlag,
			// Der Titel schlägt den Topf vor (Lernmittel → Land); die Position darf ihn überstimmen.
			mittel: mittelVorschlag(book.ist_lernmittel)
		});
		// Ohne mitgelieferten Vorschlag (Weg über den Bestellbedarf) einen nachladen. Bewusst hier
		// und nicht beim Laden der Liste: Der Bestellbedarf umfasst hunderte Titel, das wären
		// hunderte DNB-Abfragen bei jedem Öffnen der Ansicht, für Preise, die fast alle niemand braucht.
		if (kam && !vorschlag) await this.#ladePreisvorschlag(titelId, book.isbn ?? book.ISBN ?? '');
	}

	/**
	 * Holt den DNB-Ladenpreis zu einer ISBN und trägt ihn ein, falls im Warenkorb noch keiner steht;
	 * hat inzwischen jemand einen getippt, auch an einem anderen Platz, lässt der Server ihn stehen.
	 *
	 * Nutzt die vorhandene Bestellsuche: Sie fragt zu einer ISBN ohnehin die DNB ab und liefert
	 * preis_vorschlag mit; ein zweiter Endpunkt antwortete früher oder später anders.
	 *
	 * Still im Fehlerfall, deshalb die rohe Antwort statt apiPost: Wer keinen Vorschlag
	 * bekommt, tippt den Preis wie bisher selbst.
	 * @param {string} titelId @param {string} isbn
	 */
	async #ladePreisvorschlag(titelId, isbn) {
		if (!isbn || !this.preiseErfassen) return;
		try {
			const antwort = await apiClient.post('/api/bestellungen/suche', { query: isbn });
			if (!antwort.ok) return;
			const treffer = (await antwort.json()) ?? [];
			const vorschlag = Number(
				treffer.find((/** @type {any} */ t) => t.preis_vorschlag > 0)?.preis_vorschlag
			);
			const pos = this.cart.find((i) => i.id === titelId);
			if (vorschlag && pos && !pos.preis)
				await warenkorb.aendere(pos, { preis_vorschlag: vorschlag });
		} catch {
			/* ohne Vorschlag weiterarbeiten */
		}
	}

	/**
	 * Löst je Topf EINE Bestellung aus — nacheinander, damit ein Fehler bei der zweiten die erste
	 * nicht verschleiert: Was durch ist, verlässt den Warenkorb sofort; was scheitert, bleibt liegen
	 * und lässt sich erneut auslösen (mit demselben Schlüssel). Bestellt wird, was der Warenkorb
	 * zeigt: Erst kommt an, was noch unterwegs ist, und die Lieferanten laden neu, weil der Server an
	 * die Adresse schickt, die er führt; dann prüft `nochGleich` die Rückfrage davor.
	 * @param {() => boolean} [nochGleich] Stimmt die Rückfrage noch (BestellZusammenfassung)?
	 */
	async submitOrder(nochGleich = () => true) {
		const lieferant = this.selectedSupplier;
		if (!this.cart.length || !lieferant || this.submitting) return; // auch kein zweiter Lauf
		this.submitting = true;
		try {
			if (!(await warenkorb.abgeschlossen())) return;
			await this.loadSuppliers();
			if (!nochGleich()) return;
			const meldungen = [];
			for (const gruppe of this.gruppen) {
				meldungen.push(await this.#bestelleGruppe(lieferant.id, gruppe));
			}
			const satz = bestellMeldung(meldungen);
			const fehler = meldungen.some((m) => m.fehler);
			if (satz) snackbars.addToast(satz, fehler ? 'error' : 'success');
			// Die nächste Bestellung beginnt mit der Vorbelegung, ein zweiter Versuch behält die Wahl.
			if (!this.cart.length) this.#barcodeWahl = null;
			void warenkorb.lade();
			await this.loadIncomingShipments();
			this.loadRecommendations();
		} finally {
			this.submitting = false;
		}
	}

	/**
	 * Eine Bestellung für einen Topf, mit ihrer Meldung; scheitert sie, bleibt er im Warenkorb.
	 * @param {string} supplierId @param {Warenkorbgruppe} gruppe
	 */
	async #bestelleGruppe(supplierId, gruppe) {
		const rumpf = {
			supplier_id: supplierId,
			mittel: gruppe.mittel,
			items: gruppe.items.map((item) => ({
				titel_id: item.id,
				menge: item.menge,
				// Ohne Preiserfassung geht kein Betrag mit: Den Vorschlag der DNB hat dann niemand
				// gesehen, das Preisfeld fehlt.
				preis: this.preiseErfassen ? Number(item.preis) || 0 : 0,
				generate_barcodes: this.attachBarcodes
			}))
		};

		// Derselbe Inhalt geht mit demselben Schlüssel hinaus, ein geänderter mit einem neuen
		// (pendingIdempotencyKeys). Verglichen wird der Rumpf selbst; damit kann der Vergleich nicht
		// vergessen, was mitgeschickt wird.
		const signatur = JSON.stringify(rumpf);
		const offen = this.pendingIdempotencyKeys[gruppe.mittel];
		const key = offen?.signatur === signatur ? offen.key : crypto.randomUUID();
		this.pendingIdempotencyKeys[gruppe.mittel] = { signatur, key };

		try {
			// Der Server speichert und verschickt danach die Mail. Gäbe die Oberfläche vorher auf,
			// meldete der zweite Versuch „war bereits erfasst", ohne dass die Mail hinausging.
			const antwort = await apiPost(
				'/api/bestellungen',
				{ ...rumpf, idempotency_key: key },
				{ timeoutMs: FRIST_MAILVERSAND_MS }
			);
			warenkorb.nimmHeraus(new Set(gruppe.items.map((i) => i.id)));
			delete this.pendingIdempotencyKeys[gruppe.mittel]; // erfolgreich → nächste Bestellung bekommt neuen Schlüssel
			const n = antwort?.ordered_qty;
			const satz = topfSatz(gruppe.label, antwort?.message, n);
			return { satz, fehler: antwort?.status === 'warning', menge: n };
		} catch (e) {
			return { satz: `${gruppe.label}: ${fehlertext(e)}`, fehler: true };
		}
	}
}

export const bestellStore = new BestellStore();
