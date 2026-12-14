/** Womit jemand selbst weitermacht: Danach rollt ihm nichts mehr unter der Hand weg. */
const EINGRIFFE = ['wheel', 'touchstart', 'pointerdown', 'keydown'];

/**
 * Die Einzelansicht beginnt oben, und zurück steht die Liste wieder dort, wo sie stand. Material,
 * Understanding navigation: „Return users to their prior screen position and state, such as their
 * vertical scroll position, to speed up information recall and task resumption.“ Aufruf beim Erzeugen
 * des Bauteils, das zwischen Liste und Einzelansicht wechselt.
 * @param {() => unknown} offen ob die Einzelansicht offen ist
 * @param {() => string} [liste] welche Liste dasteht; nur in dieselbe führt der Weg an die alte Stelle
 */
export function rollstandBehalten(offen, liste = () => '') {
	const istOffen = $derived(Boolean(offen()));
	const diese = $derived(liste());
	let warOffen = false;
	let von = '';
	let stand = 0;

	// Vor dem Umbau der Seite: Danach ist die Liste weg und mit ihr der Rollstand.
	$effect.pre(() => {
		const bereich = document.getElementById('hauptinhalt');
		const zurueck = warOffen && !istOffen && diese === von;
		if (bereich && istOffen && !warOffen) {
			stand = bereich.scrollTop;
			bereich.scrollTop = 0;
		}
		if (!istOffen) von = diese;
		warOffen = istOffen;
		return bereich && zurueck ? rolleZurueck(bereich, stand) : undefined;
	});
}

/**
 * Rollt an die Stelle, sobald die Liste dasteht; manche lädt beim Zurückkommen erst. Ist sie kürzer
 * geworden, bleibt ihr Ende im Bild.
 * @param {HTMLElement} bereich
 * @param {number} stand
 * @returns {() => void} beendet das Warten
 */
function rolleZurueck(bereich, stand) {
	const beobachter = new MutationObserver(() => {
		bereich.scrollTop = stand;
		if (bereich.scrollTop > stand - 1) ende();
	});
	function ende() {
		beobachter.disconnect();
		for (const art of EINGRIFFE) bereich.removeEventListener(art, ende, true);
	}
	beobachter.observe(bereich, { childList: true, subtree: true });
	for (const art of EINGRIFFE) bereich.addEventListener(art, ende, true);
	return ende;
}
