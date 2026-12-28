// utils/leerlauf.js
// Was als Bedienung zählt, und was nach einer Zeit ohne sie geschieht.

/** Echte Bedienung: Zeiger, Tastatur (auch der Scanner), Rad, Berührung. */
export const AKTIVITAETS_EREIGNISSE = [
	'pointerdown',
	'pointermove',
	'keydown',
	'wheel',
	'touchstart'
];

/**
 * Ruft fn, sobald ms lang niemand die Seite bedient hat. Schlief der Rechner so lange, ruft es fn
 * bei der ersten Bedienung: Sein Zeitgeber stand währenddessen still.
 * @param {number} ms
 * @param {() => void} fn
 * @returns {() => void} beendet das Warten
 */
export function nachLeerlauf(ms, fn) {
	let zuletzt = Date.now();
	let zeitgeber = setTimeout(fn, ms);
	const bedient = () => {
		clearTimeout(zeitgeber);
		if (Date.now() - zuletzt >= ms) return fn();
		zuletzt = Date.now();
		zeitgeber = setTimeout(fn, ms);
	};
	for (const ev of AKTIVITAETS_EREIGNISSE) window.addEventListener(ev, bedient, { passive: true });
	return () => {
		clearTimeout(zeitgeber);
		for (const ev of AKTIVITAETS_EREIGNISSE) window.removeEventListener(ev, bedient);
	};
}
