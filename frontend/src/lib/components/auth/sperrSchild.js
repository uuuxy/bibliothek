// Hinter dem Sperrbildschirm bleibt die Anwendung stehen, damit Ungespeichertes die Sperre
// überlebt (App.svelte). Sie ist ausgeblendet und träge (hidden, inert); ihre Bauteile hören
// aber auch auf Tasten und Zeiger der ganzen Seite. Escape am Sperrbildschirm führte den
// Router an die Theke und schlösse die offene Maske, ein Klick das offene Menü. Der Schild
// hält diese Ereignisse von der Anwendung fern, solange gesperrt ist.

import { SCAN_HOECHSTABSTAND_MS } from '../../utils/scanErkennung.js';

/**
 * Bedienung, auf die Bauteile an window oder document hören. Welche Ereignisse dort ohne
 * Schild bleiben dürfen, begründet frontend-hygiene-seitenweite-zuhoerer.test.js.
 */
export const ABGESCHIRMT = [
	'keydown',
	'keyup',
	'keypress',
	'pointerdown',
	'pointerup',
	'pointermove',
	'pointercancel',
	'mousedown',
	'mouseup',
	'click',
	'dblclick',
	'auxclick',
	'contextmenu',
	'wheel',
	'touchstart',
	'touchmove',
	'touchend',
	'paste',
	'cut',
	'drop'
];

const SPERRBILDSCHIRM = '[data-sperrbildschirm]';

/**
 * Stellt den Schild auf — einmal beim Laden und vor den Bauteilen: Zuhörer am selben Ziel
 * laufen in der Reihenfolge ihrer Anmeldung, und der Schild muss der erste sein.
 * @param {{ readonly gesperrt: boolean, sperreNachSchlaf: () => boolean }} sperre  leerlaufSperre
 * @returns {() => void} baut ihn wieder ab
 */
export function stelleSperrSchildAuf(sperre) {
	let verschluckt = -Infinity;
	/**
	 * Die Eingabe, die nach dem Schlaf erst sperrt, tut sonst nichts: Sie speichert keine offene Maske und
	 * schreibt nichts in das Passwortfeld. Ist sie ein Scan, gilt das für jede seiner Tasten.
	 * @param {Event} e
	 */
	function loestSperreAus(e) {
		const taste = e.type === 'keydown';
		const imScan = taste && e.timeStamp - verschluckt <= SCAN_HOECHSTABSTAND_MS;
		if (!imScan && (sperre.gesperrt || !sperre.sperreNachSchlaf())) return false;
		if (taste) {
			verschluckt = e.timeStamp;
			e.preventDefault();
		}
		e.stopImmediatePropagation();
		return true;
	}
	/** @param {Event} e */
	function ausserhalb(e) {
		if (loestSperreAus(e) || !sperre.gesperrt) return;
		const ziel = e.target;
		if (ziel instanceof Element && ziel.closest(SPERRBILDSCHIRM)) return;
		// Nicht am Sperrbildschirm: Das Ereignis erreicht niemanden. Was der Browser selbst
		// damit tut (Tab, Neuladen), bleibt. Nur der Klick, den er aus einem Antippen macht, träfe, was beim
		// Loslassen unter dem Finger liegt: Sperrte erst das Antippen, wäre das etwa „Abmelden“.
		if (e.type === 'touchend') e.preventDefault();
		e.stopImmediatePropagation();
	}
	/** @param {Event} e */
	function nachDemSperrbildschirm(e) {
		// Am Sperrbildschirm: Seine eigenen Zuhörer sind durch. Weiter oben, an document und
		// window, hört nur noch die Anwendung dahinter.
		if (sperre.gesperrt) e.stopPropagation();
	}
	const wurzel = document.documentElement;
	for (const name of ABGESCHIRMT) {
		const passive = name !== 'keydown' && name !== 'touchend';
		window.addEventListener(name, ausserhalb, { capture: true, passive });
		wurzel.addEventListener(name, nachDemSperrbildschirm, { passive: true });
	}
	return () => {
		for (const name of ABGESCHIRMT) {
			window.removeEventListener(name, ausserhalb, { capture: true });
			wurzel.removeEventListener(name, nachDemSperrbildschirm);
		}
	};
}
