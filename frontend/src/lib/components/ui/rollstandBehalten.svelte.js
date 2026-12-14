import { untrack } from 'svelte';

/** Womit jemand selbst weitermacht: Danach rollt ihm nichts mehr unter der Hand weg. */
const EINGRIFFE = ['wheel', 'touchstart', 'pointerdown', 'keydown'];

/**
 * Die Einzelansicht beginnt oben, und zurück steht die Liste wieder dort, wo sie stand. Material,
 * Understanding navigation: „Return users to their prior screen position and state, such as their
 * vertical scroll position, to speed up information recall and task resumption.“ Aufruf beim Erzeugen
 * des Bauteils, das zwischen Liste und Einzelansicht wechselt.
 * @param {() => unknown} offen ob die Einzelansicht offen ist
 * @param {() => string} [liste] welche Liste dasteht; nur in dieselbe führt der Weg an die alte Stelle
 * @param {{ stand: number }} [ablage] hält die Stelle, wenn die Einzelansicht das Bauteil überlebt
 */
export function rollstandBehalten(offen, liste, ablage) {
	const istOffen = $derived(Boolean(offen()));
	const diese = $derived(liste?.() ?? '');
	const stelle = ablage ?? { stand: 0 };
	/** @type {boolean | undefined} */
	let warOffen;
	let von = '';

	// Vor dem Umbau der Seite: Danach ist die Liste weg und mit ihr der Rollstand.
	$effect.pre(() => {
		const bereich = document.getElementById('hauptinhalt');
		const zurueck = warOffen && !istOffen && diese === von;
		if (bereich && istOffen && !warOffen) {
			// Geht das Bauteil schon mit offener Einzelansicht auf, gilt die Stelle aus der Ablage.
			if (warOffen === false) stelle.stand = bereich.scrollTop;
			bereich.scrollTop = 0;
		}
		if (!istOffen) von = diese;
		warOffen = istOffen;
		return bereich && zurueck ? untrack(() => rolleZurueck(bereich, stelle.stand)) : undefined;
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
