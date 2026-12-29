// Standort und Hinweis beim Scannen sind Texte am Exemplar. Der Server zählt sie je Titel, wie viele
// Exemplare im Bestand welchen Wert tragen; hier wird daraus der gemeinsame Wert oder die Aufteilung.

import { anzahlText } from './format.js';

/** @typedef {'standort' | 'hinweis'} Exemplarwert */
/** @typedef {{ anzahl: number, standort?: string, hinweis?: string }} ExemplarwertZahl */

/** Das Leerzeichen hinter der Zahl ist geschützt: In einer schmalen Spalte bleibt sie bei ihrem Wort. Das
 *  davor nicht, sonst drängte die Spalte „Standort“ der Titel-Verwaltung die übrigen zusammen.
 *  @param {string | undefined} wert @param {number} anzahl */
const mitZahl = (wert, anzahl) =>
	`${wert}: ${anzahlText(anzahl, 'Exemplar', 'Exemplare').replace(' ', '\u00a0')}`;

/**
 * Der Wert, den alle Exemplare im Bestand tragen: Mit ihm öffnet das Feld der Titelmaske. Dieselbe
 * Bedingung, unter der ein neues Exemplar ihn erbt (repository.sqlGeerbteTexte); trägt eines keinen oder
 * einen anderen, bleibt das Feld leer.
 *
 * @param {ExemplarwertZahl[] | null | undefined} werte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @param {Exemplarwert} feld
 * @returns {string}
 */
export function gemeinsamerWert(werte, bestand, feld) {
	const liste = werte ?? [];
	const zahl = Number(bestand);
	return liste.length === 1 && zahl > 0 && liste[0].anzahl === zahl ? (liste[0][feld] ?? '') : '';
}

/**
 * Die Werte der Exemplare eines Titels in einer Zeile. Tragen alle denselben, nennt sie nur ihn:
 * „Regal 3B: 30“ läse sich, als gehörte die 30 zum Ort. Sonst zählt sie je Wert, der häufigste zuerst:
 * „Bibliothek, Regal 3B: 2 Exemplare · Lehrerschrank: 1 Exemplar“. Getrennt wird mit dem Punkt, weil
 * ein Wert selbst Kommas trägt. Sortiert wird hier, damit jede Ansicht dieselbe Reihenfolge zeigt.
 *
 * @param {ExemplarwertZahl[] | null | undefined} werte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @param {Exemplarwert} feld
 * @returns {string} leer, wenn kein Exemplar einen Wert trägt
 */
export function wertZeile(werte, bestand, feld) {
	const alle = gemeinsamerWert(werte, bestand, feld);
	if (alle) return alle;
	return [...(werte ?? [])]
		.sort(
			(a, b) =>
				b.anzahl - a.anzahl || (a[feld] ?? '').localeCompare(b[feld] ?? '', 'de', { numeric: true })
		)
		.map((w) => mitZahl(w[feld], w.anzahl))
		.join(' · ');
}

/**
 * Der Text unter dem Feld der Titelmaske, wenn die Exemplare verschiedene Werte tragen: die Aufteilung
 * und was ein Eintrag bewirkt. Sonst leer, dann nennt das Feld selbst den Wert.
 *
 * @param {ExemplarwertZahl[] | null | undefined} werte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @param {Exemplarwert} feld
 * @returns {string}
 */
export function wertAufteilung(werte, bestand, feld) {
	const liste = werte ?? [];
	if (liste.length === 0 || gemeinsamerWert(liste, bestand, feld)) return '';
	const ohne = Number(bestand) - liste.reduce((summe, w) => summe + w.anzahl, 0);
	const teile = [wertZeile(liste, bestand, feld)];
	if (ohne > 0) teile.push(mitZahl(feld === 'standort' ? 'ohne Standort' : 'ohne Hinweis', ohne));
	return `Verschieden: ${teile.join(' · ')}. Ein Eintrag gilt für alle Exemplare.`;
}
