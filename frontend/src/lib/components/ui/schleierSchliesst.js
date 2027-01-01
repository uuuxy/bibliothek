/** Was eine Eingabe zeigt. `data-eingabe` trägt, was in keinem Feld steht: ein Chip, ein Foto. */
const EINGABEN =
	'input, textarea, [role="combobox"], [role="switch"], [aria-pressed], [data-eingabe]';

/** Eine offene Auswahlliste, ein Menü oder ein Kalender. */
const AUFGEKLAPPT =
	'[aria-haspopup][aria-expanded="true"], [role="combobox"][aria-expanded="true"]';

/** @param {any} eingabe */
function zeigt(eingabe) {
	if (eingabe.type === 'checkbox' || eingabe.type === 'radio') return eingabe.checked;
	return (
		eingabe.value ||
		eingabe.getAttribute('aria-checked') ||
		eingabe.getAttribute('aria-pressed') ||
		eingabe.textContent
	);
}

/**
 * `{@attach schleierSchliesst(schliessen)}` — ein Klick neben das Fenster schließt es, solange
 * nichts eingetragen ist. Danach führen nur seine Knöpfe und Escape hinaus: Ein Fehlklick kostet
 * keine Eingabe.
 *
 * Verglichen wird, was die Eingaben zeigen, mit dem Stand vor dem ersten Handgriff. Ein Ereignis
 * am Feld genügt nicht: Auswahlfeld, Schalter und Kalender ändern ihren Wert mit einem Klick, und
 * was ein Fenster nach dem Öffnen lädt, hat niemand eingetragen.
 *
 * @param {() => void} schliessen
 */
export function schleierSchliesst(schliessen) {
	return (/** @type {HTMLElement} */ schleier) => {
		const stand = () => JSON.stringify([...schleier.querySelectorAll(EINGABEN)].map(zeigt));
		/** @type {string | undefined} */
		let anfang;
		let druckDaneben = true;

		function merke() {
			anfang ??= stand();
		}

		/** @param {PointerEvent} e */
		function druck(e) {
			merke();
			// Wer Text markiert und die Maus erst neben dem Fenster loslässt, hat nicht daneben geklickt.
			// Steht eine Liste offen, schließt der Druck nur sie, wie Escape.
			druckDaneben = e.target === schleier && !schleier.querySelector(AUFGEKLAPPT);
		}

		/** @param {MouseEvent} e */
		function klick(e) {
			// Öffnet der erste Klick eines Doppelklicks das Fenster, trifft der zweite schon den Schleier
			// (detail zählt die Klicks); er schlösse es, bevor jemand es lesen kann.
			if (e.target !== schleier || e.detail > 1 || !druckDaneben) return;
			if (anfang === undefined || stand() === anfang) schliessen();
		}

		// Am window: Dort schließt ein offener Kalender beim selben Druck, am Schleier wäre er schon zu.
		window.addEventListener('pointerdown', druck, true);
		schleier.addEventListener('keydown', merke, true);
		schleier.addEventListener('beforeinput', merke, true); // auch ohne Taste, etwa beim Diktat
		schleier.addEventListener('click', klick);
		return () => window.removeEventListener('pointerdown', druck, true);
	};
}
