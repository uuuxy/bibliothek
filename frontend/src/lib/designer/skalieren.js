/**
 * Die neuen Maße eines Elements beim Ziehen an einer Ecke, in mm: Die gegenüberliegende Ecke bleibt
 * stehen. Mindestens 5 mm breit und 3 mm hoch, ein kleineres Element wird nur nicht noch kleiner; ein
 * proportionales (Foto, Logo, Strichcode) behält sein Seitenverhältnis, seine Höhe folgt der Breite.
 * Mit `rand` hält die gezogene Ecke an den Rändern einer Fläche dieser Größe an, und die
 * Mindestbreite ist `rand.mindestBreite`; so bleibt ein Element des Ausweis-Designers auf der Karte
 * (kartenRand.js, KARTENFLAECHE), und so zieht der Rahmen des Passbilds seine Ecken
 * (leserakte/passbildAusschnitt.js).
 * @param {'nw'|'ne'|'sw'|'se'} ecke
 * @param {{ x: number, y: number, width: number, height: number, proportional?: boolean }} start
 * @param {number} dx  Weg des Zeigers nach rechts in mm
 * @param {number} dy  Weg des Zeigers nach unten in mm
 * @param {{ breite: number, hoehe: number, mindestBreite: number }} [rand]
 * @returns {{ x: number, y: number, width: number, height: number }}
 */
export function skaliere(ecke, start, dx, dy, rand) {
	const { x, y, width: breite, height: hoehe } = start;
	const rechts = ecke === 'ne' || ecke === 'se';
	const unten = ecke === 'sw' || ecke === 'se';
	// Platz von der stehenden Ecke bis zum Rand, in der Richtung der gezogenen.
	let platzX = Infinity;
	let platzY = Infinity;
	if (rand) {
		platzX = rechts ? rand.breite - x : x + breite;
		platzY = unten ? rand.hoehe - y : y + hoehe;
	}
	const verhaeltnis = breite / hoehe;
	const mindestBreite = Math.min(rand?.mindestBreite ?? 5, breite);
	const width = Math.min(
		Math.max(mindestBreite, rechts ? breite + dx : breite - dx),
		platzX,
		start.proportional ? platzY * verhaeltnis : Infinity
	);
	const mindestHoehe = Math.min(3, hoehe);
	const freieHoehe = Math.min(Math.max(mindestHoehe, unten ? hoehe + dy : hoehe - dy), platzY);
	const height = start.proportional ? width / verhaeltnis : freieHoehe;
	return {
		x: rechts ? x : Math.max(0, x + (breite - width)),
		y: unten ? y : Math.max(0, y + (hoehe - height)),
		width,
		height
	};
}
