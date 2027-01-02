// An der Theke tippt ein Handscanner blind in das Element, das den Fokus hat. Steht der Fokus
// nach einem Klick auf einem Reiter, einem Knopf oder nirgends, bekommt das Scanfeld das Zeichen
// — eine Regel für die ganze Seite statt eines Rückrufs je Knopf. Steht er in einer Rückfrage,
// drückt das Enter des Scans dort keinen Knopf. Bücherstapel und Inventur nehmen dieselbe Regel für
// ihr Feld (holeScansInsFeld), „Anfragen“ und „Bestellen“ bekommen die Nummer (nimmScansAn). Auf jeder
// anderen Seite sagt eine Meldung, dass der Scan nicht zählt (meldeUebrigeScans).

import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { leerlaufSperre } from '../../stores/leerlaufSperre.svelte.js';
import { erzeugeScanErkennung } from '../../utils/scanErkennung.js';
import { erzeugeScanSchutz, lehneScanAb } from '../../utils/scanSchutz.js';
import { escapeIstBelegt } from '../ui/escapeSchliesst.js';

// Menüs und Auswahllisten springen beim Tippen zum passenden Eintrag. Die Trefferliste der Theke gehört
// dagegen zum Scanfeld und bleibt nach einer Suche offen: Ein Klick daneben oder der Fokus auf einem
// Treffer darf den nächsten Scan nicht still verschlucken.
const AUSWAHLLISTE = '[role="listbox"]:not(#omnibox-dropdown)';

// Elemente, die Getipptes selbst entgegennehmen. Kästchen und Knöpfe sind <input>, tippen aber
// nichts.
const NIMMT_TASTEN_AN = [
	'textarea',
	'select',
	'input:not([type="checkbox"]):not([type="radio"]):not([type="button"]):not([type="submit"]):not([type="reset"]):not([type="file"]):not([type="range"]):not([type="color"])',
	'[contenteditable=""]',
	'[contenteditable="true"]',
	'[role="combobox"]',
	AUSWAHLLISTE,
	'[role="menu"]',
	'[role="textbox"]',
	'[role="searchbox"]',
	'[role="slider"]',
	'[role="spinbutton"]'
].join(', ');

const AUSWAHL_OFFEN = `[role="menu"], ${AUSWAHLLISTE}`;

/**
 * Ein Zeichen, wie es Scanner und Tastatur tippen. Leertaste, Steuertasten und Kürzel mit
 * Strg, Alt oder Meta gehören dem Element, das den Fokus hat. Das keydown, mit dem Chrome ein
 * Feld ausfüllt, hat keine Taste (key fehlt) und ist kein Zeichen.
 * @param {KeyboardEvent} e
 */
export function istTippzeichen(e) {
	return (
		e.key?.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey && !e.isComposing
	);
}

/**
 * Nimmt das Element Getipptes selbst entgegen — ein Feld, eine Auswahlliste, ein Menü?
 * @param {Element | null} el
 */
export function nimmtTastenAn(el) {
	return !!el?.closest(NIMMT_TASTEN_AN);
}

/**
 * Liegt das Scanfeld frei? Ein Dialog, der Sperrbildschirm und die Webcam-Fläche liegen
 * darüber und behalten ihre Eingabe.
 * @param {HTMLElement} feld
 */
function liegtFrei(feld) {
	const r = feld.getBoundingClientRect();
	return document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) === feld;
}

/**
 * Tastendruck an der Theke: Fiele das Zeichen ins Leere, bekommt das Scanfeld den Fokus, bevor
 * der Browser das Zeichen einsetzt.
 * @param {KeyboardEvent} e
 * @param {() => boolean} bereit false, solange ein Fenster offen ist oder die Kamera scannt
 * @param {string} [scanfeld] die Kennung des Felds, ohne Angabe das der Theke
 */
export function tasteInsScanfeld(e, bereit, scanfeld = 'omnibox-input') {
	if (!istTippzeichen(e) || nimmtTastenAn(document.activeElement)) return;
	const feld = document.getElementById(scanfeld);
	if (!feld || !bereit() || document.querySelector(AUSWAHL_OFFEN) || !liegtFrei(feld)) return;
	feld.focus();
}

/**
 * Die Tasten der Theke, für einen Zuhörer der ganzen Seite in der Capture-Phase. Solange eine
 * Rückfrage offen ist, gilt das Enter eines Scans nicht: Sie bleibt stehen, bis ein Mensch sie
 * beantwortet, gebucht wird nichts, und scanBeiRueckfrage meldet es.
 *
 * Das Enter im Scanfeld kommt vom Scanner oder von einem Menschen, und nur der sieht auf den
 * Bildschirm: Vor jedem Abschicken steht in vomScanner, wer es war (omniboxEingabe.svelte.js).
 * @param {{ scanfeldBereit: () => boolean, rueckfrageOffen: () => boolean,
 *   scanBeiRueckfrage: () => void, vomScanner: boolean }} theke
 * @returns {(e: KeyboardEvent) => void}
 */
export function thekenTasten(theke) {
	const haeltAn = erzeugeScanSchutz(theke.rueckfrageOffen, theke.scanBeiRueckfrage);
	const erkennung = erzeugeScanErkennung();
	return (e) => {
		theke.vomScanner = erkennung.taste(e);
		if (!haeltAn(e)) tasteInsScanfeld(e, theke.scanfeldBereit);
	};
}

/**
 * Dasselbe für eine andere Seite, auf der man nacheinander scannt, als Inhalt eines $effect: Ein Scan
 * geht ins Feld, wo auch immer der Fokus steht, und in einem offenen Fenster drückt er keinen Knopf.
 * Ist das Feld nicht da, gilt beides nicht. Den Scan am Sperrbildschirm beantwortet die Sperre, auch
 * wenn dahinter ein Fenster offen steht.
 * @param {string} scanfeld die Kennung des Felds
 * @param {() => void} scanInsFenster sagt, dass der Scan nicht zählt
 * @param {() => boolean} [eigenesFenster] ob außer der Rückfrage des Hauses eins offen ist
 * @returns {() => void} beendet das Zuhören
 */
export function holeScansInsFeld(scanfeld, scanInsFenster, eigenesFenster = () => false) {
	const haeltAn = erzeugeScanSchutz(
		() =>
			!!document.getElementById(scanfeld) &&
			!leerlaufSperre.gesperrt &&
			(!!bestaetigungStore.anfrage || eigenesFenster()),
		scanInsFenster
	);
	/** @param {KeyboardEvent} e */
	const beiTaste = (e) => {
		if (!haeltAn(e)) tasteInsScanfeld(e, () => true, scanfeld);
	};
	window.addEventListener('keydown', beiTaste, true);
	return () => window.removeEventListener('keydown', beiTaste, true);
}

/**
 * Für eine Seite, auf der ein Scan zählt, wo auch immer der Cursor steht, als Inhalt eines $effect: Er geht
 * als Nummer an beiScan. Sein Enter drückt keinen Knopf, und ein Feld, in das er getippt wurde, steht danach
 * wieder wie davor. Am Sperrbildschirm zählt keiner.
 * @param {(nummer: string) => void} beiScan
 * @param {() => void} [scanInsFenster] sagt, dass der Scan nicht zählt, weil ein Fenster offen steht; ohne
 *   Angabe antwortet das Fenster selbst (scanSchutz an ui/Dialog)
 * @returns {() => void} beendet das Zuhören
 */
export function nimmScansAn(beiScan, scanInsFenster) {
	const imFenster = () => !!bestaetigungStore.anfrage || escapeIstBelegt();
	const beiTaste = erzeugeScanSchutz(
		() => !leerlaufSperre.gesperrt && (!!scanInsFenster || !imFenster()),
		(nummer) => {
			if (imFenster()) scanInsFenster?.();
			else beiScan(nummer);
		}
	);
	window.addEventListener('keydown', beiTaste, true);
	return () => window.removeEventListener('keydown', beiTaste, true);
}

/**
 * Für alle übrigen Seiten, als Inhalt eines $effect im Rahmen der Anwendung: Steht der Cursor in keinem
 * Feld, drückt das Enter eines Scans den zuletzt geklickten Knopf nicht noch einmal, und eine Meldung sagt,
 * dass er nicht zählt. Gehört wird nach allen anderen (Bubble-Phase): Seiten, Fenster und Masken mit
 * eigener Regel haben das Enter dann schon angehalten.
 * @returns {() => void} beendet das Zuhören
 */
export function meldeUebrigeScans() {
	const erkennung = erzeugeScanErkennung();
	let scan = false;
	/** @param {KeyboardEvent} e */
	const zaehle = (e) => {
		scan = erkennung.taste(e);
	};
	/** @param {KeyboardEvent} e */
	const beiTaste = (e) => {
		if (!scan || e.defaultPrevented || nimmtTastenAn(document.activeElement)) return;
		e.preventDefault();
		lehneScanAb('Der Scan zählt nicht: Erst in ein Feld klicken oder zur „Ausleihe“ gehen');
	};
	window.addEventListener('keydown', zaehle, true);
	window.addEventListener('keydown', beiTaste);
	return () => {
		window.removeEventListener('keydown', zaehle, true);
		window.removeEventListener('keydown', beiTaste);
	};
}
