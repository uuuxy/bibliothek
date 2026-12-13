// Die Rückmeldung der Theke auf einen Scan: Leuchten von Bildschirm und Rand, Wackeln, Fehlerton und
// das Fehlerbanner samt der Nummern, die eine Reihe nicht gebucht hat. Nur der Omnibox-Store lädt
// diese Datei (frontend-hygiene-omnibox-teile.test.js), damit jeder Test, der ihre Zeitgeber
// startet, über ihn geht (frontend-hygiene-thekenzeitgeber.test.js).
import { ohnePruefzeichen } from '../utils/code39Pruefzeichen.js';
import { spieleFehlerton } from '../utils/audio.js';
import { fehlertext } from '../utils/fehlertext.js';

// Derselbe Ausweis, auch wenn eine alte Karte in Code 39 ihr Prüfzeichen mitliefert: Unter der
// Karte und am Konto steht die Nummer ohne, und der Server findet sie auch so. Ein Konto ohne
// Ausweisnummer hat keinen gleichen: Sonst stünde „kein Prüfzeichen“ (null) für dieselbe Nummer.
/** @param {string} a @param {string | null | undefined} b */
const gleicherAusweis = (a, b) =>
	!!b && (a === b || ohnePruefzeichen(a) === b || ohnePruefzeichen(b) === a);

export function erzeugeOmniboxRueckmeldung() {
	let randLeuchten = $state('');
	let bildschirmLeuchten = $state(''); // "success" | "error" | ""
	let wackelt = $state(false);
	let fehler = $state('');
	/** @type {any} Auto-Dismiss-Timer des Inline-Fehlerbanners */
	let meldungsZeitgeber = null;

	// Jeder Zeitgeber hat einen Griff und wird vor dem Neuplanen verworfen: Einer, der die Seite
	// überlebt, feuert nach dem Abbau von jsdom ins Leere und reißt den ganzen Testlauf mit.
	/** @type {ReturnType<typeof setTimeout> | null} */
	let bildschirmZeitgeber = null;
	/** @type {ReturnType<typeof setTimeout> | null} */
	let shakeTimer = null;
	/** @type {ReturnType<typeof setTimeout> | null} */
	let randZeitgeber = null;

	function leuchteBildschirm(type) {
		bildschirmLeuchten = type;
		if (bildschirmZeitgeber) clearTimeout(bildschirmZeitgeber);
		bildschirmZeitgeber = setTimeout(() => {
			bildschirmZeitgeber = null;
			bildschirmLeuchten = '';
		}, 300);
	}

	function wackle() {
		wackelt = true;
		if (shakeTimer) clearTimeout(shakeTimer);
		shakeTimer = setTimeout(() => {
			shakeTimer = null;
			wackelt = false;
		}, 500);
	}

	function leuchteRand(color) {
		randLeuchten = color;
		if (randZeitgeber) clearTimeout(randZeitgeber);
		randZeitgeber = setTimeout(() => {
			randZeitgeber = null;
			randLeuchten = '';
		}, 1000);
	}

	// Stoppt die Zeitgeber der Rückmeldung; der Store ruft es aus seinem stoppeZeitgeber.
	function stoppeZeitgeber() {
		for (const t of [bildschirmZeitgeber, shakeTimer, randZeitgeber, meldungsZeitgeber]) {
			if (t) clearTimeout(t);
		}
		bildschirmZeitgeber = null;
		shakeTimer = null;
		randZeitgeber = null;
		meldungsZeitgeber = null;
	}

	// Das Fehlerbanner hat zwei Teile. Was ein Scan meldet, verschwindet nach 6 s von selbst.
	// Die Nummern der Scans, die eine Reihe nicht gebucht hat, bleiben mit ihrem Grund stehen,
	// bis jede nachgescannt ist oder das Konto wechselt: Danach bekäme das Buch das nächste Kind.
	let bannerMeldung = '';
	let grund = '';
	/** @type {string[]} */
	let nichtGebucht = [];
	// Die Nummern, die vor dem laufenden Scan dran sind: Lädt er ein anderes Konto, gehören sie
	// zu dem davor. Leer, wenn keines offen war.
	/** @type {string[]} */
	let vorDemScan = [];
	// Der Scan ist der Ausweis des offenen Kontos, ohne Netz gemerkt oder am Netz geladen.
	let derselbeAusweis = false;

	function zeichneBanner() {
		if (nichtGebucht.length === 0) grund = '';
		const nummern = nichtGebucht.map((nummer) => `„${nummer}“`).join(', ');
		const rest = nummern ? `Gescannt und NICHT gebucht, bitte erneut scannen: ${nummern}` : '';
		fehler = [bannerMeldung, grund, rest].filter(Boolean).join(' · ');
	}

	function stoppeBannerUhr() {
		clearTimeout(meldungsZeitgeber);
		meldungsZeitgeber = null;
	}

	// Zeigt die Meldung im Fehlerbanner an der Omnibox. Eine laufende Uhr wird verworfen,
	// damit ein neuer Fehler die volle Anzeigedauer bekommt.
	function zeigeFehlerBanner(message) {
		stoppeBannerUhr();
		bannerMeldung = message;
		meldungsZeitgeber = setTimeout(() => {
			meldungsZeitgeber = null;
			bannerMeldung = '';
			zeichneBanner();
		}, 6000);
		zeichneBanner();
	}

	// Eine Antwort kam an, ihre Auswertung warf: Ein Scan, der nichts gebucht hat, ist zu sehen
	// und zu hören (nach einem gescheiterten Ausweis steht noch der Leser davor). Bei einer Sperre
	// spricht der Dialog (BLOCK_ALERT); sonst nur das Banner, kein Toast: Er stünde doppelt da.
	/** @param {unknown} e */
	function verarbeiteAntwortfehler(e) {
		leuchteBildschirm('error');
		spieleFehlerton();
		if (e instanceof Error && e.message === 'BLOCK_ALERT') return;
		zeigeFehlerBanner(`Fehler: ${fehlertext(e)}`);
	}

	// Leert das Fehlerbanner ganz, auch die Nummern der nicht gebuchten Scans.
	function clearFehlerBanner() {
		stoppeBannerUhr();
		bannerMeldung = '';
		vergissNichtGebucht();
	}

	// Escape, „Akte schließen“ und der Umschalter der Schnellrückgabe nehmen die Nummern weg.
	function vergissNichtGebucht() {
		nichtGebucht = [];
		vorDemScan = [];
		zeichneBanner();
	}

	// Ein Scan beginnt, die Meldung des vorigen geht. Seine Nummer fällt schon hier weg, nicht erst
	// nach der Antwort: Stünde sie nach der Buchung noch da, gäbe der nächste Scan das Buch zurück.
	/** @param {string} nummer @param {any} leser @param {string} gemerkterAusweis */
	function beginneScan(nummer, leser, gemerkterAusweis) {
		stoppeBannerUhr();
		bannerMeldung = '';
		const stelle = nichtGebucht.indexOf(nummer);
		const kontoOffen = !!(leser || gemerkterAusweis);
		derselbeAusweis = kontoOffen && gleicherAusweis(nummer, gemerkterAusweis || leser.barcode_id);
		const bis = stelle < 0 ? undefined : stelle;
		vorDemScan = kontoOffen ? nichtGebucht.slice(0, bis) : [];
		nichtGebucht = nichtGebucht.filter((n) => n !== nummer);
		zeichneBanner();
	}

	// Der laufende Scan hat das Konto gewechselt. Gleicht seine Nummer dem Ausweis davor, auch ohne
	// Prüfzeichen, bleibt es dasselbe Konto, es sei denn, die Kennungen beider Leser sind bekannt und
	// verschieden: Der Server sucht die genaue Nummer zuerst, und die kann einem anderen gehören.
	/** @param {boolean} [kennungenVerschieden] */
	function streicheVorDemScan(kennungenVerschieden = false) {
		const weg = derselbeAusweis && !kennungenVerschieden ? [] : vorDemScan;
		nichtGebucht = nichtGebucht.filter((n) => !weg.includes(n));
		zeichneBanner();
	}

	// Nennt im Banner die Nummern, die eine Reihe nicht gebucht hat, nach denen, die schon dastehen.
	// Die Meldung des gescheiterten Scans bleibt als Grund, mit seiner Nummer: In der Liste fehlt er,
	// und lag es am Ausweis, ist noch das Konto davor offen.
	/** @param {string[]} nummern @param {string} [gescheitert] */
	function nenneNichtGebucht(nummern, gescheitert = '') {
		if (bannerMeldung) {
			stoppeBannerUhr();
			const wer = bannerMeldung.includes(gescheitert) ? '' : ` bei „${gescheitert}“`;
			grund = bannerMeldung.replace(/^Fehler/, (fehlerwort) => fehlerwort + wer);
			bannerMeldung = '';
		}
		nichtGebucht = [...nichtGebucht.filter((n) => !nummern.includes(n)), ...nummern];
		zeichneBanner();
	}

	return /** @satisfies {object} */ ({
		get randLeuchten() {
			return randLeuchten;
		},
		get bildschirmLeuchten() {
			return bildschirmLeuchten;
		},
		get wackelt() {
			return wackelt;
		},
		get fehler() {
			return fehler;
		},
		leuchteBildschirm,
		wackle,
		leuchteRand,
		stoppeZeitgeber,
		zeigeFehlerBanner,
		verarbeiteAntwortfehler,
		clearFehlerBanner,
		vergissNichtGebucht,
		beginneScan,
		streicheVorDemScan,
		nenneNichtGebucht
	});
}
