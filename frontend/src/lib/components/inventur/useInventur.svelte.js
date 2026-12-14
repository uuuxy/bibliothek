import { scanne, deuteScanErgebnis } from './inventurApi.js';
import { useFehlbestand } from './useFehlbestand.svelte.js';
import { useFruehereInventuren } from './useFruehereInventuren.svelte.js';
import { useInventurlauf } from './useInventurlauf.svelte.js';
import { spieleErfolgston, spieleFehlerton } from '../../utils/audio.js';
import { useInventurAbschluss } from './useInventurAbschluss.svelte.js';

/** Hook für die Inventur. Der Fortschritt hängt an einer session_id (inventur_sessions); mehrere
 * Inventuren laufen parallel, ohne sich zu überschreiben. */
export function useInventur() {
	let letzterScan = $state(/** @type {any} */ (null));
	let barcodeEingabe = $state('');
	let scanLaeuft = $state(false);

	// onActivate: Start/Fortsetzen einer Session gehört zu useInventurlauf, aber
	// letzterScan bleibt hier — es ist Zustand des Scan-Bildschirms, nicht der Session.
	const lauf = useInventurlauf({ onActivate: () => (letzterScan = null) });
	const fb = useFehlbestand();
	const frueher = useFruehereInventuren(lauf.nichtGeladen, fb.schliesseBerichtVon);

	// Scans, die eintreffen, solange einer am Server ist. Ein Handscanner wartet nicht auf die
	// Antwort; ein verworfener Scan fiele beim Abschluss als Verlust auf.
	/** @type {string[]} */
	const wartend = [];
	// Löst sich auf, sobald kein Scan mehr unterwegs oder eingereiht ist.
	let scansGebucht = Promise.resolve();
	const abschluss = useInventurAbschluss({
		lauf,
		fb,
		warteAufScans: () => scansGebucht,
		zurueckZumStart
	});

	/** @param {string} barcode */
	async function bucheScan(barcode) {
		try {
			const r = await scanne(lauf.laufKennung, barcode);
			const ergebnis = deuteScanErgebnis(r, barcode);
			if (ergebnis.zaehlen) Object.assign(lauf.stand, ergebnis.stand);
			letzterScan = ergebnis.lastScan;
			// Der Ton folgt wie an der Theke der Buchung: Gezählt klingt nach Erfolg, auch mit
			// Hinweis; was nicht zählt, gibt den Fehlerton, damit man auf den Bildschirm sieht.
			(ergebnis.zaehlen ? spieleErfolgston : spieleFehlerton)();
		} catch (e) {
			console.error('Scan fehlgeschlagen:', e);
			spieleFehlerton();
			letzterScan = {
				success: false,
				barcode,
				title: 'Fehler',
				warnings: ['Netzwerkfehler beim Scannen']
			};
		}
	}

	/**
	 * Reiht den Scan ein und bucht die Reihe ab, einen nach dem anderen.
	 * @param {string} barcodeVal @param {Function} [focusInput]
	 */
	async function verarbeiteScan(barcodeVal, focusInput) {
		const barcode = barcodeVal.trim();
		if (!barcode) return;
		barcodeEingabe = '';
		wartend.push(barcode);
		if (scanLaeuft) return scansGebucht;
		scanLaeuft = true;
		scansGebucht = (async () => {
			try {
				while (wartend.length > 0) {
					await bucheScan(/** @type {string} */ (wartend.shift()));
				}
			} finally {
				scanLaeuft = false;
				if (focusInput) focusInput();
			}
		})();
		return scansGebucht;
	}

	// Zurück zum Startschirm; ein Fehlbestand bleibt stehen. Beide Listen kommen neu vom Server, die
	// beendete Inventur steht damit sofort unter den früheren, ohne dass jemand die Seite neu lädt.
	async function zurueckZumStart() {
		lauf.setzeZurueck();
		letzterScan = null;
		await lauf.ladeOffeneLaeufe();
		await frueher.lade();
	}

	/**
	 * Zur Übersicht, ohne abzuschließen: Dort lässt sich die Inventur fortsetzen oder verwerfen.
	 * Eingereihte Scans werden vorher gebucht, sonst gingen sie an keinen Lauf mehr.
	 */
	async function zurueckZurUebersicht() {
		await scansGebucht;
		await zurueckZumStart();
	}

	/** @param {any} offene laufende Session aus offeneLaeufe */
	async function verwerfeLauf(offene) {
		await lauf.verwerfeLauf(offene);
		// Wie nach dem Abschluss: Die verworfene Inventur steht sofort unter den früheren —
		// als verworfen, nicht als vollständig (Migration 149).
		await frueher.lade();
	}

	return /** @satisfies {object} */ ({
		get fehlbestand() {
			return fb.fehlbestand;
		},
		get fehlbestandBezeichnung() {
			return fb.fehlbestandBezeichnung;
		},
		get fehlbestandNr() {
			return fb.fehlbestandNr;
		},
		fehlbestandSchliessen: fb.fehlbestandSchliessen,
		fehlbestandGefunden: fb.fehlbestandGefunden,
		fehlbestandEndgueltigLoeschen: fb.fehlbestandEndgueltigLoeschen,
		frueher,
		get ladeFruehereLaeuft() {
			return fb.ladeFruehereLaeuft;
		},
		zeigeFrueherenFehlbestand: fb.zeigeFrueherenFehlbestand,
		get status() {
			return lauf.status;
		},
		get bereichArt() {
			return lauf.bereichArt;
		},
		set bereichArt(v) {
			lauf.bereichArt = v;
		},
		get gewaehlteSignatur() {
			return lauf.gewaehlteSignatur;
		},
		set gewaehlteSignatur(v) {
			lauf.gewaehlteSignatur = v;
		},
		get signaturen() {
			return lauf.signaturen;
		},
		get gewaehltesFach() {
			return lauf.gewaehltesFach;
		},
		set gewaehltesFach(v) {
			lauf.gewaehltesFach = v;
		},
		get gewaehlterJahrgang() {
			return lauf.gewaehlterJahrgang;
		},
		set gewaehlterJahrgang(v) {
			lauf.gewaehlterJahrgang = v;
		},
		get faecher() {
			return lauf.faecher;
		},
		get offeneLaeufe() {
			return lauf.offeneLaeufe;
		},
		nichtGeladen: lauf.nichtGeladen,
		get stand() {
			return lauf.stand;
		},
		get letzterScan() {
			return letzterScan;
		},
		get barcodeEingabe() {
			return barcodeEingabe;
		},
		set barcodeEingabe(v) {
			barcodeEingabe = v;
		},
		get scanLaeuft() {
			return scanLaeuft;
		},
		get schliesstAb() {
			return abschluss.schliesstAb;
		},
		get startOffen() {
			return lauf.startOffen;
		},
		set startOffen(v) {
			lauf.startOffen = v;
		},
		get fehler() {
			return lauf.fehler;
		},
		leereFehler: lauf.leereFehler,
		ladeSignaturen: lauf.ladeSignaturen,
		ladeFaecher: lauf.ladeFaecher,
		ladeOffeneLaeufe: lauf.ladeOffeneLaeufe,
		starteInventur: lauf.starteInventur,
		setzeLaufFort: lauf.setzeLaufFort,
		verwerfeLauf,
		verarbeiteScan,
		abschliessenNachRueckfrage: abschluss.abschliessenNachRueckfrage,
		zurueckZurUebersicht
	});
}
