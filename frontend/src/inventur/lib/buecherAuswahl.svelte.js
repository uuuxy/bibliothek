import { SvelteMap } from 'svelte/reactivity';

// Die im Medienkatalog angekreuzten Bücher für die Bücherliste. Sie stehen hier und nicht in
// „Suche & Filter“: Die Kreuze bleiben, wenn jemand etwas anderes sucht oder aus der
// Titel-Verwaltung zurückkommt. Wer den Medienkatalog verlässt, beginnt ohne (beginneKatalogVorn).

/** @type {SvelteMap<string, string>} je Buch der Suchtext, unter dem es angekreuzt wurde */
const gewaehlt = new SvelteMap();

/** Ein Buch in mehreren Auflagen ist eine Kachel (buecherJeBuch) und damit ein Kreuz.
 * @param {any} titel */
const kennung = (titel) => titel.werkId || titel.id;

/** @param {any} titel */
export const istGewaehlt = (titel) => gewaehlt.has(kennung(titel));

/** @param {any} titel @param {string} suchtext */
export function schalteAuswahlUm(titel, suchtext) {
	if (!gewaehlt.delete(kennung(titel))) gewaehlt.set(kennung(titel), suchtext);
}

/** @param {any[]} titelListe @param {string} suchtext */
export function waehleAlle(titelListe, suchtext) {
	for (const t of titelListe) if (!istGewaehlt(t)) gewaehlt.set(kennung(t), suchtext);
}

export function leereAuswahl() {
	gewaehlt.clear();
}

/**
 * Die angekreuzten Bücher, je Buch seine Auflagen, die neueste zuerst. Ein Buch, das inzwischen
 * gelöscht ist, zählt nicht mehr mit.
 * @param {any[]} alle die ganze Katalogliste
 * @returns {any[][]}
 */
export function gewaehlteBuecher(alle) {
	if (gewaehlt.size === 0) return [];
	/** @type {Record<string, any[]>} */
	const jeBuch = {};
	for (const t of alle) {
		if (!istGewaehlt(t)) continue;
		const buch = kennung(t);
		jeBuch[buch] ??= [];
		jeBuch[buch].push(t);
	}
	return Object.values(jeBuch).map((auflagen) =>
		[...auflagen].sort((a, b) => (a.werkRang ?? 0) - (b.werkRang ?? 0))
	);
}

/**
 * Die Suchwörter über der Liste, in der Reihenfolge des Ankreuzens. Das Wort eines Buchs, das
 * inzwischen gelöscht ist, gilt nicht mehr; eine Nummer (Barcode, ISBN) ist kein Thema.
 * @param {any[][]} buecher die angekreuzten Bücher (gewaehlteBuecher)
 */
export function suchwoerterDerAuswahl(buecher) {
	const da = buecher.map(([titel]) => kennung(titel));
	const woerter = [...gewaehlt].filter(([id]) => da.includes(id)).map(([, wort]) => wort);
	return woerter.filter((w, i, alle) => alle.indexOf(w) === i && /\p{L}{2}/u.test(w));
}
