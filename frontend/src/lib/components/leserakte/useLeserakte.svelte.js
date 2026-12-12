import { untrack } from 'svelte';
import { apiFetch, apiClient, leseApiFehler } from '../../apiFetch.js';
import { istKollegium } from '../leser/leserArt.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { zeigePdf, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
import { ladeLeserakte } from './ladeLeserakte.js';
import { schadenGebuchtSatz } from './schadenGebuchtSatz.js';

export function useLeserakte() {
	let akte = $state(/** @type {any} */ (null));
	/** @type {any[]} */
	let vormerkungen = $state([]);
	/** @type {any[]} */
	let gebuehren = $state([]);
	/** @type {any[]} */
	let bescheide = $state([]);
	// Listen, deren Abruf gescheitert ist, mit Grund, wie in der Buch-Akte (useBuchakte): Ihre
	// Karte ist leer, weil nichts ankam, nicht weil nichts vorläge („bei uns liegt kein Bescheid vor").
	let fehlendeListen = $state(/** @type {{ name: string, grund: string }[]} */ ([]));
	// Der Grund, wenn die Akte selbst nicht kam.
	let ladefehler = $state('');
	let laedt = $state(true);
	let kameraOffen = $state(false);
	let fotoStand = $state(Date.now());
	let loeschfrageOffen = $state(false);
	let aktiverReiter = $state('ausleihen');
	let bearbeitenOffen = $state(false);
	let schadenOffen = $state(false);
	let sperreOffen = $state(false);
	let schadenExemplar = $state(/** @type {any} */ (null));
	let meldetSchaden = $state(false);
	let rechnungLaedt = $state(false);
	let kontoauszugLaedt = $state(false);

	// Sequenznummer wie im bestellStore: Was ein jüngeres Laden überholt hat, wird verworfen.
	let laufNr = 0;

	// Solange „Stammdaten bearbeiten" offen ist, lädt die Akte desselben Lesers nicht neu (Scan,
	// Live-Leitung): Das Neuladen baute die Maske samt Eingaben ab. „Zurück" holt es nach.
	// Gelesen ohne Abhängigkeit: Der $effect der Leserakte, der ladeAkte ruft, schlösse die Maske
	// sonst bei jedem Öffnen wieder (schliesseAlleBlaetter).
	let nachladen = false;
	const wartetAufMaske = (id) => untrack(() => (nachladen = bearbeitenOffen && id === akte?.id));

	// Wer neu lädt, meint den zuletzt geöffneten Leser, auch wenn er noch lädt. Zu sehen ist dann der
	// vorige; käme er zurück, gingen die nächsten Scans unter seiner Akte an den neuen.
	let geoeffnet = '';
	const ladeNeu = (optionen = {}) => ladeAkte(geoeffnet, optionen);

	// Still lädt die Live-Leitung: Was nicht kommt, bleibt stehen, sonst verlöre jemand, was er in
	// einem Dialog über der Akte eingibt. Nach einem eigenen Scan gilt das nicht, auch wenn ein stilles
	// Laden ihn überholt: Die alte Akte sähe aus, als wäre nichts gebucht. Liefert, ob alles kam.
	let lautUnterwegs = false;

	async function ladeAkte(studentId, { still = false } = {}) {
		if (!studentId || wartetAufMaske(studentId)) return true;
		geoeffnet = studentId;
		const meine = ++laufNr;
		// Derselbe Leser lädt nach jedem Scan neu; seine Akte bleibt dabei stehen, statt zu blinken.
		const steht = untrack(() => akte?.id === studentId);
		if (!steht) laedt = true;
		lautUnterwegs ||= !still || !steht;
		const neu = await ladeLeserakte(studentId);
		if (meine !== laufNr) return true;
		const behalte = !lautUnterwegs;
		[laedt, lautUnterwegs] = [false, false];
		if (wartetAufMaske(studentId)) return true;
		// Laut wird jeder der vier Teile zugewiesen, auch ein gescheiterter (wie useBuchakte): Sonst stünden
		// Teile des vorher geöffneten Lesers da, und „Zahlung verbucht" schriebe auf dessen Schadensfall.
		if (neu.akte || neu.weg || !behalte) [akte, ladefehler] = [neu.akte, neu.ladefehler];
		if (!akte) schliesseAlleBlaetter();
		const alt = behalte ? [vormerkungen, gebuehren, bescheide] : [[], [], []];
		[vormerkungen, gebuehren, bescheide] = alt.map((liste, i) => neu.listen[i] ?? liste);
		const fehlte = fehlendeListen.map((l) => l.name);
		fehlendeListen = neu.fehlendeListen.filter((l) => !behalte || fehlte.includes(l.name));
		return neu.weg || (!!neu.akte && neu.fehlendeListen.length === 0);
	}

	// Alles, was über einem Leser offen stehen kann, beim Wechsel schließen; wer ein weiteres
	// Blatt baut, trägt es hier ein. Ein offenes Bearbeiten-Blatt schickte „Speichern" sonst an
	// den neuen Leser.
	function schliesseAlleBlaetter() {
		bearbeitenOffen = false;
		schadenOffen = false;
		sperreOffen = false;
		loeschfrageOffen = false;
		kameraOffen = false;
		schadenExemplar = null;
	}

	function nachLoeschen(onDeselect, id) {
		if (akte?.id !== id) return;
		loeschfrageOffen = false;
		onDeselect?.();
	}

	function nachBearbeiten(/** @type {string} */ _id, /** @type {boolean} */ nochOffen) {
		if (nochOffen) bearbeitenOffen = false; // eine später geöffnete Maske bleibt offen
		ladeNeu();
	}

	function schliesseBearbeiten() {
		bearbeitenOffen = false;
		if (nachladen) ladeNeu();
	}

	function nachFoto(/** @type {string} */ _url, /** @type {boolean} */ nochOffen) {
		fotoStand = Date.now();
		if (nochOffen) kameraOffen = false; // eine später geöffnete Aufnahme bleibt offen
		ladeNeu();
	}

	async function zeigeRechnung() {
		if (!akte) return;
		rechnungLaedt = true;
		try {
			const res = await zeigePdf(() => apiFetch(`/api/print/rechnung/${akte.id}`));
			if (!res) {
				snackbars.addToast(PDF_BLOCKIERT, 'warning');
			} else if (!res.ok) {
				// leseApiFehler packt die Meldung aus dem JSON des Servers; roh stünden die
				// Klammern im Toast.
				throw new Error((await leseApiFehler(res)) || 'Keine ausstehenden Rechnungen gefunden');
			}
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		} finally {
			rechnungLaedt = false;
		}
	}

	async function zeigeKontoauszug() {
		if (!akte) return;
		kontoauszugLaedt = true;
		try {
			const res = await zeigePdf(() => apiFetch(`/api/print/kontoauszug/${akte.id}`));
			if (!res) {
				snackbars.addToast(PDF_BLOCKIERT, 'warning');
			} else if (!res.ok) {
				throw new Error((await leseApiFehler(res)) || 'Keine aktiven Ausleihen gefunden');
			}
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		} finally {
			kontoauszugLaedt = false;
		}
	}

	// Bei einem Kollegen entsteht keine Forderung (internal/repository/schaden_melden.go). Der Server
	// entscheidet das selbst; hier steht es, damit der Dialog nicht nach einem Betrag fragt.
	function oeffneSchaden(book) {
		schadenExemplar = { ...book, ohneForderung: istKollegium(akte) };
		schadenOffen = true;
	}

	/** Liefert den Grund, wenn die Meldung scheiterte; der Dialog nennt ihn in „Nicht gemeldet“. */
	async function meldeSchaden(studentId, reason, amount, art) {
		// Festgehalten: Schließt der Dialog vor der Antwort, steht hier ein anderes Buch oder keins.
		const exemplar = schadenExemplar;
		if (!exemplar) return '';
		meldetSchaden = true;
		try {
			const res = await apiClient.post(`/api/damage/report`, {
				loan_id: exemplar.ausleihe_id,
				schueler_id: studentId,
				// LaufendeAusleihe liefert die Exemplar-ID als `id` — ein
				// `exemplar_id`-Feld gibt es dort nicht (500: leere UUID).
				copy_id: exemplar.id,
				beschreibung: reason,
				art,
				betrag: amount
			});
			if (!res.ok) return await leseApiFehler(res, 'Fehler beim Melden');
			// Der Bescheid ist ein eigener Schritt: „Bescheid erstellen" an der Gebühren-Karte.
			snackbars.addToast(schadenGebuchtSatz(exemplar, art), 'success');
			if (schadenExemplar === exemplar) schadenOffen = false;
			if (geoeffnet === studentId) ladeNeu();
			return '';
		} catch {
			return 'Netzwerkfehler beim Melden des Schadens';
		} finally {
			meldetSchaden = false;
		}
	}

	function nachSperre(updated) {
		if (akte?.id === updated.id) {
			// Sofortiges Feedback: die zwei Sperren so, wie der Server sie nach dem Umschalten
			// meldet (Aufheben nimmt auch die der Ehemaligen weg), ohne eigene Formel (sperrStatus.js).
			akte.is_manually_blocked = updated.is_manually_blocked;
			akte.ist_gesperrt = updated.ist_gesperrt;
			// Dann wie nach Bearbeiten und Foto neu laden: Den Sperrgrund trägt die Antwort auf das
			// Sperren nicht (er steht hinter view_students, das Sperren hinter lock_students).
			ladeNeu();
		}
	}

	return /** @satisfies {object} */ ({
		get akte() {
			return akte;
		},
		set akte(v) {
			akte = v;
		},
		get vormerkungen() {
			return vormerkungen;
		},
		set vormerkungen(v) {
			vormerkungen = v;
		},
		get gebuehren() {
			return gebuehren;
		},
		get bescheide() {
			return bescheide;
		},
		get fehlendeListen() {
			return fehlendeListen;
		},
		get ladefehler() {
			return ladefehler;
		},
		get laedt() {
			return laedt;
		},
		get kameraOffen() {
			return kameraOffen;
		},
		set kameraOffen(v) {
			kameraOffen = v;
		},
		get fotoStand() {
			return fotoStand;
		},
		get loeschfrageOffen() {
			return loeschfrageOffen;
		},
		set loeschfrageOffen(v) {
			loeschfrageOffen = v;
		},
		get aktiverReiter() {
			return aktiverReiter;
		},
		set aktiverReiter(v) {
			aktiverReiter = v;
		},
		get bearbeitenOffen() {
			return bearbeitenOffen;
		},
		set bearbeitenOffen(v) {
			bearbeitenOffen = v;
		},
		get schadenOffen() {
			return schadenOffen;
		},
		set schadenOffen(v) {
			schadenOffen = v;
		},
		get sperreOffen() {
			return sperreOffen;
		},
		set sperreOffen(v) {
			sperreOffen = v;
		},
		get schadenExemplar() {
			return schadenExemplar;
		},
		get meldetSchaden() {
			return meldetSchaden;
		},
		get rechnungLaedt() {
			return rechnungLaedt;
		},
		get kontoauszugLaedt() {
			return kontoauszugLaedt;
		},
		ladeAkte,
		ladeNeu,
		schliesseAlleBlaetter,
		nachLoeschen,
		nachBearbeiten,
		schliesseBearbeiten,
		nachFoto,
		zeigeRechnung,
		zeigeKontoauszug,
		oeffneSchaden,
		meldeSchaden,
		nachSperre
	});
}
