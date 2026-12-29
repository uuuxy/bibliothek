// Was die Antwort der Katalogdienste (GET /api/lookup/{isbn}) in die Buchmaske schreibt.

/**
 * Welches Feld der Maske die Antwort der Katalogdienste füllt. Was sie nicht nennt, fehlt.
 * @param {any} daten
 * @returns {[string, any][]}
 */
function felderAus(daten) {
	const jahr = Number.parseInt(daten.jahr);
	// Die Stufe aus dem Titel: 0 heißt unbekannt, „von" und „bis" kommen zusammen oder gar nicht.
	const von = daten.jahrgangVon || undefined;
	const bis = daten.jahrgangBis || undefined;
	/** @type {[string, any][]} */
	const felder = [
		['title', daten.title],
		['untertitel', daten.subtitle],
		['author', daten.author],
		['verlag', daten.verlag],
		['erscheinungsjahr', jahr > 0 ? jahr : undefined],
		['reihe', daten.reihe],
		['sprache', daten.sprache],
		['coverUrl', daten.coverUrl],
		['subject', daten.subject],
		['jahrgangVon', bis && von],
		['jahrgangBis', von && bis]
	];
	return felder.filter(([, wert]) => wert !== undefined && wert !== '');
}

/** @param {any} wert */
const istLeer = (wert) => wert === null || wert === undefined || wert === '';

/**
 * Die Felder, die die Antwort jetzt in die Maske schreibt, mit ihrem Wert.
 * @param {any} formular
 * @param {any} beimBeginn Stand der Maske, als die Abfrage begann
 * @param {any} daten
 * @returns {[string, any][]}
 */
export function angabenFuer(formular, beimBeginn, daten) {
	// Was jemand tippt, während die Dienste antworten, bleibt stehen.
	const felder = felderAus(daten).filter(([feld]) => formular[feld] === beimBeginn[feld]);
	// Ladenpreis und Schulbuch der DNB sind Vorschläge für Listenpreis und Art: Sie füllen nur ein
	// leeres Feld. Was jemand eingetragen oder gewählt hat, bleibt.
	if (daten.preis > 0 && istLeer(formular.listenpreis)) felder.push(['listenpreis', daten.preis]);
	if (daten.lernmittelVorschlag && istLeer(formular.istLernmittel)) {
		felder.push(['istLernmittel', true]);
	}
	return felder;
}
