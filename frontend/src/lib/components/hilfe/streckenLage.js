/**
 * @file streckenLage.js
 * Wo in einer Klickstrecke das Bild und der Zettel an der markierten Stelle stehen. Reine Rechnung,
 * damit sie ohne Browser geprüft werden kann.
 */

/** @typedef {{ x: number, y: number, b: number, h: number, rund: number, blick: number }} Stelle Maße in Prozent des Bilds, `rund` in px */

/** Unter dieser Breite ist im ganzen Bild nichts mehr zu lesen; gezeigt wird ein Ausschnitt. */
const SCHMAL = 640;
const BREITE_IM_AUSSCHNITT = 900;
/** Kleiner wird das Bild im Ausschnitt nicht, auch wenn eine breite Stelle dann nicht ganz hineinpasst. */
const KLEINSTE_BREITE_IM_AUSSCHNITT = 720;
const ABSTAND = 24;
export const RAND = 8;

/** @param {number} wert @param {number} min @param {number} max */
const begrenze = (wert, min, max) => Math.max(min, Math.min(max, wert));

/**
 * Bildbreite und Blickpunkt im Ausschnitt: Eine Stelle, die samt Ring hineinpasst, steht mittig, wenn
 * nötig in einem etwas kleineren Bild. Passt sie auch so nicht, zeigt der Ausschnitt ihren Anfang.
 * @param {number} rahmenBreite
 * @param {Stelle} stelle
 */
function ausschnitt(rahmenBreite, stelle) {
	const passend = Math.floor((rahmenBreite - 4 * RAND) / (stelle.b / 100));
	if (passend < KLEINSTE_BREITE_IM_AUSSCHNITT) {
		return { breite: BREITE_IM_AUSSCHNITT, blick: stelle.blick };
	}
	return { breite: Math.min(BREITE_IM_AUSSCHNITT, passend), blick: stelle.x + stelle.b / 2 };
}

/**
 * @param {{ breite: number, hoehe: number }} rahmen
 * @param {{ b: number, h: number }} bild
 * @param {Stelle | undefined} stelle
 * @param {{ breite: number, hoehe: number }} zettel
 * @param {'oben' | 'unten'} wunsch - Seite des Zettels, wenn dort Platz ist
 */
export function berechneLage(rahmen, bild, stelle, zettel, wunsch) {
	if (!stelle) return { breite: rahmen.breite, x: 0, y: 0, zettel: null };
	const eng = rahmen.breite < SCHMAL;
	const { breite, blick } = eng
		? ausschnitt(rahmen.breite, stelle)
		: { breite: rahmen.breite, blick: stelle.x + stelle.b / 2 };
	const hoehe = (breite * bild.h) / bild.b;

	const x = eng
		? begrenze(rahmen.breite / 2 - (blick / 100) * breite, rahmen.breite - breite, 0)
		: 0;
	const y = eng
		? begrenze(
				rahmen.hoehe / 2 - ((stelle.y + stelle.h / 2) / 100) * hoehe,
				rahmen.hoehe - hoehe,
				0
			)
		: 0;

	const mitte = x + (blick / 100) * breite;
	const kante = y + (stelle.y / 100) * hoehe;
	const platz = {
		unten: kante + (stelle.h / 100) * hoehe + ABSTAND,
		oben: kante - ABSTAND - zettel.hoehe
	};
	const passt = {
		unten: platz.unten + zettel.hoehe <= rahmen.hoehe,
		oben: platz.oben >= 0
	};
	const andere = wunsch === 'unten' ? 'oben' : 'unten';
	const seite = passt[wunsch] || !passt[andere] ? wunsch : andere;
	const links = begrenze(
		mitte - zettel.breite / 2,
		RAND,
		Math.max(RAND, rahmen.breite - RAND - zettel.breite)
	);
	const oben = begrenze(platz[seite], RAND, Math.max(RAND, rahmen.hoehe - RAND - zettel.hoehe));
	return { breite, x, y, zettel: { x: links, y: oben, seite, spitze: mitte - links } };
}
