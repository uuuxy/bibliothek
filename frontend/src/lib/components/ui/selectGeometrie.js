/** Geometrie des M3-Auswahlfelds — wo die Menüfläche aufgeht.
 *
 *  Eigene Datei, weil das reine Rechnerei ist: keine Svelte-Zustände, dafür
 *  testbar ohne Browser. Die Liste liegt `position: fixed` (sonst schneidet
 *  ein overflow-Container sie ab), also sind das Fensterkoordinaten aus
 *  getBoundingClientRect. */

/** Zeilenhöhe eines Menüeintrags in px (Material 3: 48). */
export const ZEILE = 48;
/** Höchsthöhe der Liste in px — darüber wird gescrollt (max-h-80). */
export const LISTE_MAX = 320;

/** Was die Trennlinie vor der letzten Zeile dazunimmt: 1 px und je 8 px darüber und darunter. */
const TRENNLINIE = 17;

/**
 * @param {HTMLElement} ausloeser
 * @param {number} anzahl Zahl der Einträge
 * @param {boolean} [mitLinie] vor dem letzten Eintrag steht eine Trennlinie
 * @returns {{ left: number, top: number, breite: number }}
 */
export function berechneBox(ausloeser, anzahl, mitLinie = false) {
	const hoehe = anzahl * ZEILE + 16 + (mitLinie ? TRENNLINIE : 0);
	return lageUnter(ausloeser, Math.min(LISTE_MAX, hoehe));
}

/**
 * Wo eine Fläche der Höhe hoehe am Auslöser aufgeht. Mit breite (der Kalender ist breiter als
 * sein Feld) bleibt sie auch rechts im Fenster; ist das Fenster kaum breiter als sie, steht sie mittig.
 * @param {HTMLElement} ausloeser
 * @param {number} hoehe
 * @param {number} [breite]
 * @returns {{ left: number, top: number, breite: number }}
 */
export function lageUnter(ausloeser, hoehe, breite) {
	const r = ausloeser.getBoundingClientRect();
	// Nach unten, wenn Platz ist; sonst nach oben. Sonst hinge die Liste bei
	// Feldern am unteren Bildrand unerreichbar außerhalb des Fensters.
	const untenPlatz = window.innerHeight - r.bottom;
	const nachOben = untenPlatz < hoehe && r.top > untenPlatz;
	// Passt sie auf keiner Seite, rückt sie ins Fenster und deckt das Feld zum Teil, wie das
	// Menü (menueGeometrie.js); sonst lägen die letzten Einträge unter dem Fensterrand.
	const unten = Math.min(r.bottom + 4, Math.max(8, window.innerHeight - hoehe - 8));
	const frei = window.innerWidth - (breite ?? 0);
	return {
		left:
			breite === undefined ? r.left : Math.max(Math.min(8, frei / 2), Math.min(r.left, frei - 8)),
		top: nachOben ? Math.max(8, r.top - hoehe - 4) : unten,
		breite: breite ?? r.width
	};
}
