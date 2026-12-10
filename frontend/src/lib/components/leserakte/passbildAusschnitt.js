import { skaliere } from '../../designer/skalieren.js';

/** Form des gespeicherten Passbilds, Breite zu Höhe. */
export const PASSBILD_BILDFORM = 4 / 5;

/**
 * Der größte mittige Ausschnitt eines Kamerabilds in der Form des Passbilds, in Bildpunkten.
 * Der Sucher zeichnet seinen hellen Bereich nach derselben Regel: Was dort hell ist, wird
 * gespeichert.
 *
 * @param {number} breite Breite des Kamerabilds
 * @param {number} hoehe Höhe des Kamerabilds
 * @returns {{ x: number, y: number, breite: number, hoehe: number }}
 */
export function passbildAusschnitt(breite, hoehe) {
	const hochkant = breite / hoehe < PASSBILD_BILDFORM;
	const b = hochkant ? breite : Math.round(hoehe * PASSBILD_BILDFORM);
	const h = hochkant ? Math.round(breite / PASSBILD_BILDFORM) : hoehe;
	return { x: Math.round((breite - b) / 2), y: Math.round((hoehe - h) / 2), breite: b, hoehe: h };
}

/** @typedef {{ x: number, y: number, breite: number, hoehe: number }} Rahmen */
/** @typedef {{ breite: number, hoehe: number }} Bildmass */

/**
 * Der Rahmen, um dx und dy Bildpunkte verschoben, ohne das Kamerabild zu verlassen.
 * @param {Rahmen} r
 * @param {number} dx
 * @param {number} dy
 * @param {Bildmass} bild
 * @returns {Rahmen}
 */
export function verschiebeRahmen(r, dx, dy, bild) {
	const x = Math.min(Math.max(0, r.x + dx), bild.breite - r.breite);
	const y = Math.min(Math.max(0, r.y + dy), bild.hoehe - r.hoehe);
	return { ...r, x, y };
}

/**
 * Der Rahmen nach dem Ziehen an einer Ecke, mit der Regel des Ausweis-Designers (skaliere): Die
 * gegenüberliegende Ecke steht, die Form bleibt, die Ecke hält am Bildrand an. Kleiner als ein
 * Viertel des größten Ausschnitts wird er nicht, sonst trüge das Passbild zu wenige Bildpunkte.
 * Gezählt wird der Weg entlang der Diagonale des Rahmens, damit die Ecke auch einem Zug nur zur
 * Seite oder nur nach unten folgt.
 * @param {'nw'|'ne'|'sw'|'se'} ecke
 * @param {Rahmen} r
 * @param {number} dx Weg nach rechts in Bildpunkten
 * @param {number} dy Weg nach unten in Bildpunkten
 * @param {Bildmass} bild
 * @returns {Rahmen}
 */
export function zieheEcke(ecke, r, dx, dy, bild) {
	const sx = ecke.endsWith('e') ? 1 : -1;
	const sy = ecke.startsWith('s') ? 1 : -1;
	const f = r.breite / r.hoehe;
	const zuwachs = (f * (sx * dx * f + sy * dy)) / (f * f + 1);
	const mindestBreite = passbildAusschnitt(bild.breite, bild.hoehe).breite / 4;
	const start = { x: r.x, y: r.y, width: r.breite, height: r.hoehe, proportional: true };
	const neu = skaliere(ecke, start, sx * zuwachs, 0, { ...bild, mindestBreite });
	return { x: neu.x, y: neu.y, breite: neu.width, hoehe: neu.height };
}

/**
 * Der Rahmen in ganzen Bildpunkten, innerhalb des Bilds: So schneidet ihn die Zeichenfläche aus.
 * @param {Rahmen} r
 * @param {Bildmass} bild
 * @returns {Rahmen}
 */
export function inBildpunkten(r, bild) {
	const breite = Math.min(Math.round(r.breite), bild.breite);
	const hoehe = Math.min(Math.round(r.hoehe), bild.hoehe);
	return verschiebeRahmen({ x: Math.round(r.x), y: Math.round(r.y), breite, hoehe }, 0, 0, bild);
}

/**
 * Hält das Kamerabild an: das ganze Bild auf einer Zeichenfläche und als Adresse für die Anzeige.
 * @param {HTMLVideoElement} video
 */
export function halteAn(video) {
	const leinwand = zeichenflaeche(video.videoWidth, video.videoHeight);
	leinwand.ctx.drawImage(video, 0, 0);
	const url = leinwand.flaeche.toDataURL('image/jpeg', 0.9);
	return { leinwand: leinwand.flaeche, url, breite: video.videoWidth, hoehe: video.videoHeight };
}

/**
 * Der Rahmen aus dem angehaltenen Bild als JPEG, so wie es gespeichert wird.
 * @param {HTMLCanvasElement} leinwand
 * @param {Rahmen} r in ganzen Bildpunkten (inBildpunkten)
 */
export function schneideAus(leinwand, r) {
	const aus = zeichenflaeche(r.breite, r.hoehe);
	aus.ctx.drawImage(leinwand, r.x, r.y, r.breite, r.hoehe, 0, 0, r.breite, r.hoehe);
	return aus.flaeche.toDataURL('image/jpeg', 0.95);
}

/**
 * @param {number} breite
 * @param {number} hoehe
 */
function zeichenflaeche(breite, hoehe) {
	const flaeche = document.createElement('canvas');
	flaeche.width = breite;
	flaeche.height = hoehe;
	const ctx = flaeche.getContext('2d');
	if (!ctx) throw new Error('Zeichenfläche nicht verfügbar');
	return { flaeche, ctx };
}
