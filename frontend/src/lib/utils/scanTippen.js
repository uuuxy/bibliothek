// Nur für Tests: Tippt wie ein Handscanner, Zeichen für Zeichen und am Ende Enter. jsdom schickt ein
// Formular bei Enter nicht ab; hier tut es das Enter, das niemand anhält, wie im Browser.

/**
 * @param {HTMLElement} ziel das Element mit dem Fokus
 * @param {string} text
 * @param {number} [abstand] Millisekunden je Taste; ein Scanner braucht wenige (scanErkennung.js)
 * @returns {KeyboardEvent} das Enter
 */
export function tippe(ziel, text, abstand = 5) {
	let zeit = 1000;
	/** @param {string} key */
	const druecke = (key) => {
		const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
		zeit += abstand;
		Object.defineProperty(e, 'timeStamp', { value: zeit });
		ziel.dispatchEvent(e);
		return e;
	};
	const mehrzeilig = ziel instanceof HTMLTextAreaElement;
	const feld = ziel instanceof HTMLInputElement || mehrzeilig ? ziel : null;
	for (const key of text) {
		if (druecke(key).defaultPrevented || !feld) continue;
		// Wie im Browser ersetzt das Zeichen, was markiert ist.
		const [von, bis] = [feld.selectionStart ?? 0, feld.selectionEnd ?? 0];
		if (bis > von) feld.setRangeText(key, von, bis, 'end');
		else feld.value += key;
		feld.dispatchEvent(new Event('input', { bubbles: true }));
	}
	const enter = druecke('Enter');
	if (!enter.defaultPrevented && !mehrzeilig && feld?.form?.checkValidity())
		feld.form.requestSubmit();
	return enter;
}
