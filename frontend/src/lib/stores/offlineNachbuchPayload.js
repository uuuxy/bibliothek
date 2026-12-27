import { leserFuerVersand } from './offlineWarteschlange.js';

/** @typedef {import('./offlineWarteschlange.js').OfflineEintrag} OfflineEintrag */

// Baut die Portion für die Nachbuch-Tür (POST /api/action/nachbuchen). Sie kann den
// Scan-Zeitpunkt buchen, einen Schlüssel genau einmal buchen, einen offline gescannten
// Ausweis auflösen und jede Abweichung als Meldung festhalten.
//
// Die Uhr: `gescannt_am` und `gesendet_am` müssen von derselben Uhr kommen, sonst rechnet
// der Server den Versatz falsch. Das ist hier kein Randfall: Die Uhr eines Theken-Rechners
// wird oft in dem Moment korrigiert, in dem das Netz zurückkommt, also zwischen Scan und
// Versand.
//
// Deshalb wird der Scan-Zeitpunkt neu bestimmt, wenn der Eintrag aus diesem Seitenaufruf
// stammt: `performance.now()` läuft gleichmäßig weiter und springt nicht. Aus dem Abstand
// seit dem Scan und der Wanduhr von jetzt ergibt sich ein Scan-Zeitpunkt, der zu
// `gesendet_am` passt, auch wenn die Wanduhr dazwischen gesprungen ist. Was vor dem Laden
// dieser Seite gescannt wurde, trägt noch die alte Uhr: Dafür gilt der Sprung zurück, den die
// Wanduhr seither gemacht hat. Ohne Anker (eingespielte Sicherung) gilt der gespeicherte Wert.

// Die Wanduhr beim Laden der Seite, auf den Nullpunkt von performance.now() gerechnet.
const uhrBeimLaden = Date.now() - performance.now();

/**
 * @param {OfflineEintrag[]} eintraege
 * @returns {number[]} je Eintrag der Zeitpunkt des Scans auf der Wanduhr von jetzt (ms)
 */
function scanZeitpunkte(eintraege) {
	const jetzt = Date.now();
	const mono = Math.round(performance.now());
	const ursprung = Math.round(performance.timeOrigin ?? 0);
	// Nur zurück: Nach vorn ändert ein Sprung die Reihenfolge nicht, und performance.now() steht auf
	// manchen Rechnern im Ruhezustand still, was wie ein Sprung nach vorn aussieht.
	const sprung = Math.min(0, Math.round(jetzt - mono - uhrBeimLaden));
	return eintraege.map((posten) => {
		if (typeof posten.mono !== 'number') return posten.gescannt_am;
		if (posten.ursprung === ursprung) return jetzt - (mono - posten.mono);
		return posten.gescannt_am + sprung;
	});
}

/**
 * Ordnet die Warteschlange nach dem Scan. Der Server bucht in dieser Reihenfolge, Portion für
 * Portion; nach der Wanduhr geordnet stünde nach einem Sprung eine Rückgabe vor ihrer Ausleihe.
 * @param {OfflineEintrag[]} eintraege
 * @returns {OfflineEintrag[]}
 */
export function ordneNachScan(eintraege) {
	const zeitpunkte = scanZeitpunkte(eintraege);
	return eintraege
		.map((posten, i) => ({ posten, zeitpunkt: zeitpunkte[i] }))
		.sort((a, b) => a.zeitpunkt - b.zeitpunkt)
		.map((e) => e.posten);
}

/**
 * @param {OfflineEintrag[]} batchItems in der Reihenfolge, in der gebucht wird (ordneNachScan)
 * @returns {{ gesendet_am: string, eintraege: any[] }}
 */
export function baueNachbuchPayload(batchItems) {
	const zeitpunkte = scanZeitpunkte(batchItems);
	const eintraege = batchItems.map((posten, i) => {
		/** @type {any} */
		const e = {
			schluessel: posten.id,
			absicht: posten.art,
			barcode: posten.barcode,
			gescannt_am: new Date(zeitpunkte[i]).toISOString()
		};
		// Die Person nur bei einer Ausleihe (leserFuerVersand); ein ohne Netz gescannter
		// Ausweis steht in `ausweis_barcode`, die Dauer des Besuchs in `besuch_seit_ms`.
		if (leserFuerVersand(posten)) e.leser_id = leserFuerVersand(posten);
		if (posten.ausweis_barcode) e.ausweis_barcode = posten.ausweis_barcode;
		if (posten.art === 'ausleihe' && typeof posten.besuch_seit_ms === 'number') {
			e.besuch_seit_ms = posten.besuch_seit_ms;
		}
		return e;
	});
	return { gesendet_am: new Date().toISOString(), eintraege };
}
