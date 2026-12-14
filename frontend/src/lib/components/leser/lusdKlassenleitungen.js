// Die Rubriken der LUSD-Vorschau zu den Klassenleitungen. Was der Server mit den Namen tut, steht
// in internal/lusd/klassenleitungen.go.

/**
 * @typedef {{ klasse: string, vorname: string, nachname: string }} Klassenleitung
 * @typedef {{ geaendert: Klassenleitung[], ohne_konto: Klassenleitung[] }} KlassenleitungenVorschau
 */

/** Je Klasse eine Zeile, mit der Klasse als Schlüssel. @param {Klassenleitung[]} leitungen */
const zeilen = (leitungen) =>
	leitungen.map(({ klasse, vorname, nachname }) => ({
		id: klasse,
		vorname,
		nachname,
		neue_klasse: klasse
	}));

/**
 * Nennt die Datei keine Klassenleitung, gibt es die Rubriken nicht.
 * @param {KlassenleitungenVorschau | null | undefined} vorschau
 * @param {boolean} [darfZuordnen]  Das Konto öffnet „Klassenleitungen“ (assign_class_teachers); sonst
 *   nennt der Satz das Recht statt des Wegs.
 * @returns {import('./lusdVorschauRubriken.js').Rubrik[]}
 */
export function klassenleitungsRubriken(vorschau, darfZuordnen = false) {
	if (!vorschau) return [];
	const weg = darfZuordnen
		? 'unter Einstellungen › Klassenleitungen'
		: 'braucht das Recht „Klassenleitungen eintragen“';
	return [
		{
			key: 'classTeachers',
			gruppe: 'aendert',
			label: 'Klassenleitungen',
			hint: 'Laut LUSD neu oder geändert, an sie geht künftig die Mahnliste der Klasse',
			items: zeilen(vorschau.geaendert),
			valueClass: 'text-primary'
		},
		{
			key: 'classTeachersWithoutAccount',
			gruppe: 'klaeren',
			label: 'Klassenleitungen ohne Konto',
			hint: `Kein aktives Konto mit Schuladresse passt eindeutig zum Namen. Eingetragen wird niemand, und ein Eintrag, der erkennbar jemand anderem gehört, entfällt; nachtragen ${weg}.`,
			items: zeilen(vorschau.ohne_konto),
			valueClass: 'text-on-surface-variant'
		}
	];
}
