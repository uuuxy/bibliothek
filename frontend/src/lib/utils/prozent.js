// Ganze Prozent, wie der Server sie nimmt: Nachlass eines Lieferanten, Wertverlust eines Exemplars.
// Seine Absage nennte das Feld bei seinem Namen in der Datenbank.

export const PROZENT_FEHLT = 'Bitte eine ganze Zahl von 0 bis 100 eintragen';

/** @param {number | null} wert ein leeres Zahlenfeld liefert null */
export const istProzent = (wert) =>
	wert !== null && Number.isInteger(wert) && wert >= 0 && wert <= 100;
