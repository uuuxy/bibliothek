// Die Paare der LUSD-Vorschau: ein Schüler aus dem Bestand und eine Zeile der Datei, die dieselbe
// Person sein könnten (LusdUmbenennungen.svelte). Hier steht, was angekreuzt beginnt, was der Import
// davon zurückbekommt und was ein angekreuztes Paar an den übrigen Listen ändert.

/** @typedef {import('./lusdVorschauRubriken.js').UmbenennungDiff} UmbenennungDiff */
/** @typedef {import('./lusdVorschauRubriken.js').LusdPreviewResult} LusdPreviewResult */

/**
 * Vorauswahl der Umbenennungs-Paare: „sicher" ist angekreuzt, „vermutlich" nicht.
 * @param {UmbenennungDiff[]} paare
 * @returns {number[]}
 */
export function vorausgewaehlteZeilen(paare) {
	return paare.filter((p) => p.sicher).map((p) => p.zeile);
}

/**
 * Der Formularwert, den der Import erwartet: die gewählten Paare als JSON.
 * @param {UmbenennungDiff[]} paare
 * @param {{ has: (zeile: number) => boolean }} gewaehlt
 */
export function umbenennungenFormwert(paare, gewaehlt) {
	const wahl = paare
		.filter((p) => gewaehlt.has(p.zeile))
		.map((p) => ({ zeile: p.zeile, schueler_id: p.schueler_id }));
	return wahl.length ? JSON.stringify(wahl) : '';
}

/**
 * Die Vorschau so, wie der Import sie mit den angekreuzten Paaren bucht: Der Datensatz übernimmt die
 * Zeile, er ist also weder ehemalig noch die Zeile ein neuer Schüler. Dieselben Listen räumt der
 * Server beim Import (uebernimmUmbenennungen in internal/lusd/paarung.go).
 * @param {LusdPreviewResult} r
 * @param {{ has: (zeile: number) => boolean }} gewaehlt
 * @returns {LusdPreviewResult}
 */
export function mitGewaehltenPaaren(r, gewaehlt) {
	const paare = (r.umbenennungen ?? []).filter((p) => gewaehlt.has(p.zeile));
	const erledigt = new Set(paare.flatMap((p) => [p.schueler_id, `zeile-${p.zeile}`]));
	const uebrig = (/** @type {{ id: string }[] | undefined} */ liste) =>
		/** @type {any[]} */ (liste ?? []).filter((s) => !erledigt.has(s.id));
	return {
		...r,
		new_students: uebrig(r.new_students),
		graduates: uebrig(r.graduates),
		nicht_im_export: uebrig(r.nicht_im_export),
		nicht_abgleichbar: uebrig(r.nicht_abgleichbar)
	};
}
