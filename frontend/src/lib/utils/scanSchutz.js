// Was ein Scan bewirkt, wenn er in ein Feld, ein Fenster oder eine Maske trifft. Ein Handscanner tippt
// blind in das Element mit dem Fokus: Seine Nummer hinge am Text, der dort steht, und sein Enter drückte
// einen Knopf oder schickte ein Formular ab. Ob es ein Scan war, sagt scanErkennung.js.

import { snackbars } from '../stores/snackbars.svelte.js';
import { spieleFehlerton } from './audio.js';
import { erzeugeScanErkennung } from './scanErkennung.js';

/**
 * Trägt einen Wert ein, wie Tippen es täte: Die Bindung des Felds liest ihn beim input-Ereignis.
 * @param {HTMLInputElement | HTMLTextAreaElement} feld
 * @param {string} wert
 */
function trageEin(feld, wert) {
	if (feld.value === wert) return;
	feld.value = wert;
	feld.dispatchEvent(new Event('input', { bubbles: true }));
}

/**
 * `{@attach scanErsetzt}` an einem Feld, das mit Enter sucht oder bucht: Endet dort ein Scan, trägt es
 * genau die gescannte Nummer, auch wenn schon Text dastand, und sein Enter geht weiter. Gezählt werden
 * die Tasten der ganzen Seite: Das erste Zeichen kann noch dem Knopf gelten, der den Fokus hatte
 * (tasteInsScanfeld).
 * @param {HTMLInputElement} feld
 */
export function scanErsetzt(feld) {
	const erkennung = erzeugeScanErkennung();
	/** @param {KeyboardEvent} e */
	const beiTaste = (e) => {
		if (erkennung.taste(e) && e.target === feld) trageEin(feld, erkennung.gescannt);
	};
	window.addEventListener('keydown', beiTaste, true);
	return () => window.removeEventListener('keydown', beiTaste, true);
}

/**
 * Hält das Enter eines Scans an, solange `gilt` ja sagt, und ruft beiScan mit der Nummer. Das Feld,
 * in das der Scanner getippt hat, steht danach wieder wie vor dem Scan. Für einen Zuhörer in der
 * Capture-Phase, damit das Enter abgefangen ist, bevor Feld oder Knopf es bekommen.
 *
 * Mit `mitMarken` nimmt ein markiertes Feld den Scan an: Bei `data-nimmt-scan`, am Feld oder an seinem
 * Formular, trägt es genau die gescannte Nummer, auch wenn schon eine dastand; bei
 * `data-nimmt-scan="text"` (eine Bemerkung) bleibt sie, wo der Cursor war.
 *
 * Geht ein Fenster von selbst auf, während jemand scannt, hört er auf die ganze Seite: Gezählt wird
 * auch, was vor dem Aufgehen ins Feld dahinter ging, sonst gälte der Rest des Scans als getippt.
 * @param {() => boolean} gilt
 * @param {(nummer: string, angenommen: boolean) => void} beiScan
 * @param {boolean} [mitMarken]
 * @returns {(e: KeyboardEvent) => boolean} true, wenn die Taste angehalten ist
 */
export function erzeugeScanSchutz(gilt, beiScan, mitMarken = false) {
	const erkennung = erzeugeScanErkennung();
	/** @type {{ feld: HTMLInputElement | HTMLTextAreaElement, wert: string } | null} */
	let vorDemScan = null;
	return (e) => {
		const scan = erkennung.taste(e);
		// Beim ersten Zeichen einer Nummer steht das Feld noch wie davor: Der Tastendruck kommt
		// vor dem Einsetzen.
		if (erkennung.begonnen) {
			const ziel = e.target;
			const istFeld = ziel instanceof HTMLInputElement || ziel instanceof HTMLTextAreaElement;
			vorDemScan = istFeld ? { feld: ziel, wert: ziel.value } : null;
		}
		if (!scan || !gilt()) return false;
		e.preventDefault();
		e.stopPropagation();
		let angenommen = false;
		if (vorDemScan?.feld.isConnected) {
			const { feld, wert } = vorDemScan;
			const marke = mitMarken ? feld.closest('[data-nimmt-scan]') : null;
			angenommen = !!marke;
			if (!marke?.matches('[data-nimmt-scan="text"]'))
				trageEin(feld, marke ? erkennung.gescannt : wert);
		}
		vorDemScan = null;
		beiScan(erkennung.gescannt, angenommen);
		return true;
	};
}

/**
 * Der Scanner piept auch, wenn sein Scan nichts bewirkt: Fehlerton und Meldung sagen es.
 * @param {string} grund
 */
export function lehneScanAb(grund) {
	snackbars.addToast(grund, 'error');
	spieleFehlerton();
}

/**
 * Was zu tun ist, damit der Scan zählt: der Cursor ins Feld, das ihn annimmt, sonst das Fenster zu.
 * @param {HTMLElement} bereich
 */
function ausweg(bereich) {
	const wahl = 'input[data-nimmt-scan]:not([data-nimmt-scan="text"]):enabled';
	const feld = /** @type {HTMLInputElement | null} */ (bereich.querySelector(wahl));
	// Am Pflichtfeld steht hinter dem Namen ein Sternchen (ui/Feld).
	const name =
		feld?.getAttribute('aria-label') ?? feld?.labels?.[0]?.textContent?.replace('*', '').trim();
	return name
		? `Erst in das Feld „${name}“ klicken, dann scannen`
		: 'Erst das Fenster schließen, dann scannen';
}

/**
 * `{@attach scanSchutz(beiScan)}` an einem Fenster oder einer Maske: Das Enter eines Scans schickt
 * nichts ab und drückt keinen Knopf darin (erzeugeScanSchutz); ui/Dialog trägt ihn für jedes Fenster.
 * Ohne beiScan zählt der Scan nur in einem Feld, das ihn annimmt; wohin er sonst gehört, sagt eine
 * Meldung.
 * @param {(nummer: string) => void} [beiScan]
 * @param {() => boolean} [gilt] sagt beim Enter, ob es angehalten wird
 * @returns {(node: HTMLElement) => () => void}
 */
export function scanSchutz(beiScan, gilt = () => true) {
	return (node) => {
		/** @param {string} nummer @param {boolean} angenommen */
		const nachScan = (nummer, angenommen) => {
			if (beiScan) beiScan(nummer);
			else if (!angenommen) lehneScanAb(`Der Scan zählt nicht: ${ausweg(node)}`);
		};
		const beiTaste = erzeugeScanSchutz(gilt, nachScan, true);
		node.addEventListener('keydown', beiTaste, true);
		return () => node.removeEventListener('keydown', beiTaste, true);
	};
}
