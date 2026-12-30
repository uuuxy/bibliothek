// Vorbild ist der Schutz, den Chrome seinen eigenen Dialogen gibt (ui/views, DefaultInputProtectionPolicy):
// „to prevent unintentional clicks immediately after a UI change“.

const BEDIENELEMENT =
	'button, a, label, input, select, textarea, summary, tr, li, [role="button"], [role="option"]';

/** @param {Event} e */
const getroffen = (e) => (e.target instanceof Element ? e.target.closest(BEDIENELEMENT) : null);

// Safari auf iPhone und iPad meldet jedes Tippen als ersten Klick (WebKit, completeSyntheticClick:
// „int clickCount = 1“). Zweimal binnen TIPP_MS auf dieselbe halbe Trefferfläche ist dort ein Doppelklick.
const TIPP_MS = 500;
const TIPP_PX = 24;

/**
 * Der zweite Klick eines Doppelklicks gilt nur, wo schon der erste war. Antwortet der Server
 * dazwischen, liegt etwas anderes unter dem Zeiger: Nach „Buch zurückgeben“ rückt die nächste Zeile
 * nach, und der zweite Klick gäbe auch ihr Buch zurück. An einem Knopf mit `data-einmal` gilt er gar
 * nicht: Er nähme den ersten zurück („Ignorieren“) oder täte dasselbe noch einmal („Verlängern“).
 * @param {Document} doc
 * @returns {() => void} meldet den Schutz wieder ab
 */
export function richteDoppelklickSchutzEin(doc) {
	/** Die letzten Drücke, der jüngste hinten. @type {{ element: Element | null, galt: boolean }[]} */
	let druecke = [];
	let mitDemFinger = false;
	let getippt = 0;
	let zuletzt = { zeit: -Infinity, x: 0, y: 0 };

	// Nicht mousedown: Das fehlt bei einem abgeschalteten Knopf. Kommt die Antwort, bevor die Taste
	// wieder oben ist, folgt trotzdem ein Klick.
	/** @param {PointerEvent} e */
	const druck = (e) => {
		druecke = [...druecke, { element: getroffen(e), galt: false }].slice(-50);
		mitDemFinger = e.pointerType !== 'mouse';
		getippt++;
	};
	/** @param {MouseEvent} e detail zählt die Drücke in Folge, die Tastatur liefert 0 */
	const klick = (e) => {
		if (e.detail === 0) return;
		const nochmalGetippt =
			mitDemFinger &&
			e.timeStamp - zuletzt.zeit < TIPP_MS &&
			Math.hypot(e.clientX - zuletzt.x, e.clientY - zuletzt.y) < TIPP_PX;
		zuletzt = { zeit: e.timeStamp, x: e.clientX, y: e.clientY };
		if (!nochmalGetippt) getippt = 1;
		// Auch ein Druck auf einen abgeschalteten Knopf zählt mit, ohne dass er etwas bewirkt: Wer so
		// lange klickt, bis der Knopf frei ist, hat ihn von Anfang an gemeint.
		const folge = druecke.slice(-Math.max(e.detail, getippt));
		const letzter = folge.at(-1);
		const woanders = folge[0]?.element !== letzter?.element;
		const nochEinmal =
			folge.some((d) => d.galt) && letzter?.element?.hasAttribute('data-einmal') === true;
		if (!woanders && !nochEinmal) {
			if (letzter) letzter.galt = true;
			return;
		}
		e.preventDefault();
		e.stopPropagation();
	};
	doc.addEventListener('pointerdown', druck, true);
	doc.addEventListener('click', klick, true);
	return () => {
		doc.removeEventListener('pointerdown', druck, true);
		doc.removeEventListener('click', klick, true);
	};
}
