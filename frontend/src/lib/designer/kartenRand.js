import { NUMMERNZEILE_MM } from '../utils/strichcodeBild.js';

/**
 * Der sichere Rand des Ausweises. Die Kartendrucker der Schule (Datacard Sigma DS1 und DS2)
 * drucken bis an den Rand, lassen dort aber einen schmalen weißen Streifen frei, weil der
 * Druckkopf am Rand angehoben und abgesenkt wird (Datacard, Installation and Administrator's
 * Guide, „Margins at the Edge of a Card"). Was darin steht, fehlt auf der Karte.
 */

/** Abstand zum Kartenrand in mm für Text, Bilder und Strichcode; der Designer zeigt ihn gestrichelt. */
export const SICHERHEITSRAND_MM = 3;

/** Abstand der Striche eines Strichcodes zum Kartenrand in mm, nach Datacard („Bar Code Placement"). */
export const STRICHCODE_RAND_MM = 6.3;

/** Die Karte nach ISO 7810 ID-1 in mm, wie Designer und Kartendruck sie zeichnen. */
export const KARTE_BREITE_MM = 85.6;
export const KARTE_HOEHE_MM = 53.98;

/**
 * So nah muss eine Kante beim Ziehen ihrer Linie kommen, damit sie einrastet, in mm. Fest in
 * Millimetern statt in Pixeln: So bleibt bei jedem Zoom der Streifen bis zum Kartenrand erreichbar.
 */
export const FANGWEITE_MM = 1;

/**
 * Ob ein Element mit Absicht bis an den Kartenrand reicht: Farbflächen und Motive über die ganze
 * Breite. Für sie gilt kein sicherer Rand.
 * @param {{ type: string, width: number }} el
 */
export function reichtBisAnDenRand(el) {
	return el.type === 'box' || (el.type === 'image' && el.width >= KARTE_BREITE_MM);
}

/**
 * Wie weit jede Kante des Elements vom Kartenrand bleiben muss, in mm; null, wenn es bis an den
 * Rand reichen darf. Beim Strichcode zählen die Striche: Unter ihnen steht die Nummernzeile, sie
 * enden um deren Höhe über der Unterkante des Elements.
 * @param {{ type: string, width: number }} el
 * @returns {{ links: number, oben: number, rechts: number, unten: number } | null}
 */
export function sichererAbstand(el) {
	if (reichtBisAnDenRand(el)) return null;
	if (el.type !== 'barcode') {
		const r = SICHERHEITSRAND_MM;
		return { links: r, oben: r, rechts: r, unten: r };
	}
	const s = STRICHCODE_RAND_MM;
	return { links: s, oben: s, rechts: s, unten: Math.max(SICHERHEITSRAND_MM, s - NUMMERNZEILE_MM) };
}

// Auf hundertstel Millimeter: 85,6 − 3 − 55,6 ergibt in Gleitkomma 2,999…, nicht 3.
const hundertstel = (/** @type {number} */ wert) => Math.round(wert * 100) / 100;

/**
 * Ob das Element dem Kartenrand näher steht als sein sicherer Abstand; dann fehlt am Drucker
 * womöglich ein Teil davon.
 * @param {{ type: string, x: number, y: number, width: number, height: number }} el
 */
export function stehtImRand(el) {
	const soll = sichererAbstand(el);
	if (!soll) return false;
	return (
		hundertstel(el.x) < soll.links ||
		hundertstel(el.y) < soll.oben ||
		hundertstel(KARTE_BREITE_MM - el.x - el.width) < soll.rechts ||
		hundertstel(KARTE_HOEHE_MM - el.y - el.height) < soll.unten
	);
}

/**
 * Eine Achse: Kommt die vordere oder die hintere Kante ihrer Linie näher als die Fangweite, steht
 * sie genau auf ihr; sonst bleibt die Lage auf ein Zehntel Millimeter gerundet, wie beim freien Ziehen.
 * @param {number} lage
 * @param {number} groesse
 * @param {number} karte
 * @param {number} vorn  Abstand der Linie an der vorderen Kante (links oder oben)
 * @param {number} hinten  Abstand der Linie an der hinteren Kante (rechts oder unten)
 */
function rasteAchse(lage, groesse, karte, vorn, hinten) {
	if (Math.abs(lage - vorn) <= FANGWEITE_MM) return { lage: vorn, eingerastet: true };
	const amEnde = hundertstel(karte - hinten - groesse);
	if (Math.abs(lage - amEnde) <= FANGWEITE_MM) return { lage: amEnde, eingerastet: true };
	return { lage: Math.round(lage * 10) / 10, eingerastet: false };
}

/**
 * Die Lage eines gezogenen Elements mit Einrasten: Kommt eine Kante der Linie ihres sicheren
 * Abstands näher als FANGWEITE_MM, steht sie genau auf ihr; weiter gezogen, läuft das Element frei
 * über die Linie hinaus. Was bis an den Rand reichen darf, rastet nicht ein.
 * @param {{ type: string, x: number, y: number, width: number, height: number }} el  mit der Lage aus der Zeigerbewegung
 * @returns {{ x: number, y: number, eingerastet: boolean }}
 */
export function rasteEin(el) {
	const soll = sichererAbstand(el);
	if (!soll) {
		return { x: Math.round(el.x * 10) / 10, y: Math.round(el.y * 10) / 10, eingerastet: false };
	}
	const x = rasteAchse(el.x, el.width, KARTE_BREITE_MM, soll.links, soll.rechts);
	const y = rasteAchse(el.y, el.height, KARTE_HOEHE_MM, soll.oben, soll.unten);
	return { x: x.lage, y: y.lage, eingerastet: x.eingerastet || y.eingerastet };
}

/** Die Karte als Fläche für `skaliere`: Eine gezogene Ecke hält an ihrem Rand an. */
export const KARTENFLAECHE = { breite: KARTE_BREITE_MM, hoehe: KARTE_HOEHE_MM, mindestBreite: 5 };

const zwischen = (
	/** @type {number} */ wert,
	/** @type {number} */ unten,
	/** @type {number} */ oben
) => Math.max(unten, Math.min(oben, wert));

/**
 * Die Maße eines Elements mit einer neuen Lage oder Größe, eingetragen oder gezogen: Es bleibt an
 * allen vier Kanten auf der Karte, und ein proportionales behält sein Seitenverhältnis. Eine
 * leere Breite oder Höhe ändert nichts, sie steht nur im Feld, während die neue Zahl getippt wird.
 * @param {{ x: number, y: number, width: number, height: number, proportional?: boolean }} el
 * @param {'x'|'y'|'width'|'height'} feld
 * @param {number} wert
 * @returns {{ x: number, y: number, width: number, height: number }}
 */
export function mitMass(el, feld, wert) {
	const { x, y, width, height } = el;
	if (feld === 'x') return { x: zwischen(wert, 0, KARTE_BREITE_MM - width), y, width, height };
	if (feld === 'y') return { x, y: zwischen(wert, 0, KARTE_HOEHE_MM - height), width, height };
	if (Number.isNaN(wert) || wert <= 0) return { x, y, width, height };
	const platzBreite = KARTE_BREITE_MM - x;
	const platzHoehe = KARTE_HOEHE_MM - y;
	if (el.proportional && width > 0 && height > 0) {
		const verhaeltnis = width / height;
		const soll = feld === 'width' ? wert : wert * verhaeltnis;
		const breite = Math.min(soll, platzBreite, platzHoehe * verhaeltnis);
		return { x, y, width: breite, height: breite / verhaeltnis };
	}
	if (feld === 'width') return { x, y, width: Math.min(wert, platzBreite), height };
	return { x, y, width, height: Math.min(wert, platzHoehe) };
}

/**
 * Legt den Rahmen eng um das Bild und hält ihn in dieser Form: Die Karte zeigt ein Bild unverzerrt
 * mittig im Rahmen, ein Rahmen anderer Form hätte leere Streifen, die am Kartenrand anstoßen. Das
 * Bild bleibt dabei stehen, nur was über die Karte ragte, rückt auf sie. Ein Bild ohne den Haken
 * „Proportionale Skalierung“ (stretch) füllt seinen Rahmen und behält ihn.
 *
 * Der Browser nennt die Maße eines Bilds in ganzen Bildpunkten, bei einem SVG ohne eigene Maße auf
 * 300 Bildpunkte Breite gerechnet. Passt die Form des Rahmens bis auf einen Bildpunkt dazu, gilt
 * sie: Ein Motiv über die ganze Karte würde sonst beim ersten Griff um die Rundung schmaler.
 * @param {{ x: number, y: number, width: number, height: number, proportional?: boolean, stretch?: boolean }} el
 * @param {number} breitePx  Breite des Bildes, wie der Browser sie nennt (naturalWidth)
 * @param {number} hoehePx  Höhe des Bildes (naturalHeight)
 */
export function legeRahmenUmsBild(el, breitePx, hoehePx) {
	if (el.stretch || breitePx <= 0 || hoehePx <= 0) return;
	const rahmen = el.width / el.height;
	const passt =
		rahmen >= (breitePx - 1) / (hoehePx + 1) && rahmen <= (breitePx + 1) / (hoehePx - 1);
	const verhaeltnis = passt ? rahmen : breitePx / hoehePx;
	if (!Number.isFinite(verhaeltnis) || verhaeltnis <= 0) return;
	const breite = Math.min(
		el.width,
		el.height * verhaeltnis,
		KARTE_BREITE_MM,
		KARTE_HOEHE_MM * verhaeltnis
	);
	const hoehe = breite / verhaeltnis;
	const eng = {
		x: zwischen(el.x + (el.width - breite) / 2, 0, KARTE_BREITE_MM - breite),
		y: zwischen(el.y + (el.height - hoehe) / 2, 0, KARTE_HOEHE_MM - hoehe),
		width: breite,
		height: hoehe
	};
	// Liegt er schon eng, bleibt er: Reste der Gleitkommarechnung wären sonst bei jedem Griff eine
	// Änderung, die gespeichert wird.
	const abweichung = Math.max(
		Math.abs(eng.x - el.x),
		Math.abs(eng.y - el.y),
		Math.abs(eng.width - el.width),
		Math.abs(eng.height - el.height)
	);
	if (abweichung >= 0.05) Object.assign(el, eng);
	el.proportional = true;
}
