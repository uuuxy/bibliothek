/**
 * Der Fokus eines Suchfelds beim Betreten der Seite (`autofokus` an Suchpille und Suchfeld).
 *
 * Ohne ihn geht der erste Anschlag ins Leere: Ein Handscanner tippt wie eine Tastatur, und der Scan
 * wäre verloren, ohne dass jemand einen Fehler sieht. Per focus() statt per autofocus-Attribut: Das
 * wirkt nur beim Laden des Dokuments, und hier wechselt die Ansicht ohne Seitenwechsel.
 *
 * Ein Suchwort, das noch dasteht, etwa nach dem Rückweg aus einer Akte, ist markiert: Der nächste Scan
 * ersetzt es, statt sich hinten anzuhängen und nichts zu finden.
 *
 * Der Fokus darf nicht zum Feld rollen, sonst steht die Liste nach dem Rückweg doch am Anfang
 * (rollstandBehalten). Safari beachtet preventScroll erst, wenn das Feld ein Layout hat; das Messen
 * davor erzwingt es.
 * @param {HTMLInputElement} feld
 */
export function fokussiereSuche(feld) {
	feld.getBoundingClientRect();
	feld.focus({ preventScroll: true });
	feld.select();
}
