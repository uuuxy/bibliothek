/**
 * Die Klassensuche der Klassensätze, unter Bibliothek und in „Mein Portal“. Der Name filtert
 * direkt, statt einen Eintrag „auszuwählen“: „5“ zeigt alle fünften Klassen, „5f1“ genau eine.
 * @template {{ className: string }} G
 * @param {G[]} gruppen
 * @param {string} suche
 * @returns {{ namen: string[], gruppen: G[] }} die Vorschläge fürs Feld und die Klassen der Liste
 */
export function klassenTreffer(gruppen, suche) {
	const begriff = suche.trim().toLowerCase();
	// Set: Doppelte Namen wären doppelte each-Keys und rissen die Vorschlagsliste ab.
	const namen = [...new Set(gruppen.map((g) => g.className.replace('Klasse ', '')))];
	return {
		namen: namen.filter((n) => n.toLowerCase().includes(begriff)),
		gruppen: gruppen.filter((g) => g.className.toLowerCase().includes(begriff))
	};
}
