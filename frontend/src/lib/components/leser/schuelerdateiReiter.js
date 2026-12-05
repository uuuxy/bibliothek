// Die Reiter der Leserdatei — welche es gibt, hängt an den Rechten des Bedieners:
// Papierkorb an delete_students, „Vielleicht doppelt“ an merge_students. Reine Funktion, damit
// Schuelerdatei schlank bleibt.

/**
 * @param {{ loeschen: boolean, zusammenfuehren: boolean }} rechte
 * @param {number} [doppelte] die Zahl der Paare unter „Vielleicht doppelt“
 * @returns {{ id: string, label: string }[]}
 */
export function schuelerdateiReiter(rechte, doppelte = 0) {
	const liste = [
		// „Aktive Leser": Der Reiter zeigt Schüler und Kollegium.
		{ id: 'active', label: 'Aktive Leser' },
		// „Ehemalige", nicht „Abgänger": Abgänger sind die Abschlussklassen, die noch da sind
		// (eigene Ansicht /abgaenger); hier stehen die, die laut LUSD schon weg sind.
		{ id: 'graduates', label: 'Ehemalige' }
	];
	// Nur solange es Paare gibt, wie „Duplikate zusammenführen“ in Google Kontakte: „Wenn die
	// Option … nicht angezeigt wird, sind keine Kontakte vorhanden, die Sie zusammenführen
	// können“ (support.google.com/contacts/answer/7078226).
	if (rechte.zusammenfuehren && doppelte > 0)
		liste.push({ id: 'doppelt', label: 'Vielleicht doppelt' });
	if (rechte.loeschen) liste.push({ id: 'deleted', label: 'Papierkorb' });
	return liste;
}
