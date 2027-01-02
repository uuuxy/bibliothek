// Nur für Tests: Tippt wie ein Handscanner, Zeichen für Zeichen und am Ende Enter. jsdom schickt ein
// Formular bei Enter nicht ab; hier tut es das Enter, das niemand anhält, wie im Browser.

// Die Uhr läuft über alle Aufrufe weiter, und vor jeder Eingabe liegt eine Pause wie zwischen zwei Scans.
let zeit = 0;

/** @param {HTMLElement} ziel @param {string} key @param {number} abstand */
function druecke(ziel, key, abstand) {
	const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
	zeit += abstand;
	Object.defineProperty(e, 'timeStamp', { value: zeit });
	ziel.dispatchEvent(e);
	return e;
}

/** @param {HTMLElement} ziel */
const textfeld = (ziel) =>
	ziel instanceof HTMLInputElement || ziel instanceof HTMLTextAreaElement ? ziel : null;

/**
 * Nur die Zeichen, ohne Enter: Jemand hat angefangen zu tippen.
 * @param {HTMLElement} ziel das Element mit dem Fokus
 * @param {string} text
 * @param {number} [abstand] Millisekunden je Taste; ein Scanner braucht wenige (scanErkennung.js)
 */
export function tippeText(ziel, text, abstand = 5) {
	zeit += 1000;
	const feld = textfeld(ziel);
	for (const key of text) {
		if (druecke(ziel, key, abstand).defaultPrevented || !feld) continue;
		// Wie im Browser ersetzt das Zeichen, was markiert ist.
		const [von, bis] = [feld.selectionStart ?? 0, feld.selectionEnd ?? 0];
		if (bis > von) feld.setRangeText(key, von, bis, 'end');
		else feld.value += key;
		feld.dispatchEvent(new Event('input', { bubbles: true }));
	}
}

/**
 * @param {HTMLElement} ziel das Element mit dem Fokus
 * @param {string} text
 * @param {number} [abstand]
 * @returns {KeyboardEvent} das Enter
 */
export function tippe(ziel, text, abstand = 5) {
	tippeText(ziel, text, abstand);
	const enter = druecke(ziel, 'Enter', abstand);
	const feld = textfeld(ziel);
	const mehrzeilig = feld instanceof HTMLTextAreaElement;
	if (!enter.defaultPrevented && !mehrzeilig && feld?.form?.checkValidity())
		feld.form.requestSubmit();
	return enter;
}
