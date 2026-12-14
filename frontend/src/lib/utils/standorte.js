import { apiFetch } from '../apiFetch.js';
import { anzahlText } from './format.js';

/**
 * @typedef {{ standort: string, anzahl: number }} StandortZahl
 */

/**
 * Die Standorte, die an Exemplaren im Bestand vorkommen, der häufigste zuerst — die
 * Vorschläge des Dialogs „Standort ändern" und des Felds „Standort" der Titelmaske.
 * Antwortet der Server nicht, bleibt die Liste
 * leer: Das Feld nimmt weiter freien Text an, es fehlen nur die Vorschläge.
 *
 * @returns {Promise<StandortZahl[]>}
 */
export async function ladeStandorte() {
	try {
		const res = await apiFetch('/api/exemplare/standorte');
		if (!res.ok) {
			return [];
		}
		return (await res.json()) ?? [];
	} catch {
		return [];
	}
}

/**
 * Zählt gleiche Standorte zusammen.
 *
 * @param {StandortZahl[]} standorte
 * @returns {StandortZahl[]}
 */
export function standorteZusammen(standorte) {
	/** @type {Map<string, number>} */
	const zahl = new Map();
	for (const s of standorte) zahl.set(s.standort, (zahl.get(s.standort) ?? 0) + s.anzahl);
	return [...zahl].map(([standort, anzahl]) => ({ standort, anzahl }));
}

/**
 * Zählt die Standorte der Exemplare eines Titels für den Kopf der Buchakte. Gezählt wird wie
 * in der Titel-Verwaltung (repository.ladeStandorteDerTitel): nur Exemplare im Bestand, die der
 * Server mit `im_bestand` kennzeichnet.
 *
 * @param {{ standort?: string, im_bestand?: boolean }[]} exemplare
 * @returns {StandortZahl[]}
 */
export function standorteAusExemplaren(exemplare) {
	return standorteZusammen(
		(exemplare ?? []).flatMap((ex) =>
			ex.im_bestand && ex.standort ? [{ standort: ex.standort, anzahl: 1 }] : []
		)
	);
}

/** Das Leerzeichen hinter der Zahl ist geschützt: In einer schmalen Spalte bleibt sie bei ihrem Wort. Das
 *  davor nicht, sonst drängte die Spalte „Standort“ der Titel-Verwaltung die übrigen zusammen.
 *  @param {StandortZahl} s */
const zahlAmOrt = (s) =>
	`${s.standort}: ${anzahlText(s.anzahl, 'Exemplar', 'Exemplare').replace(' ', '\u00a0')}`;

/**
 * Wo die Exemplare eines Titels stehen, in einer Zeile. Stehen alle am selben Ort, nennt sie nur ihn:
 * „Regal 3B: 30“ läse sich, als gehörte die 30 zum Ort. Sonst zählt sie je Ort, der häufigste zuerst:
 * „Bibliothek, Regal 3B: 2 Exemplare · Lehrerschrank: 1 Exemplar“. Getrennt wird mit dem Punkt, weil
 * ein Standort selbst Kommas trägt.
 * Sortiert wird hier, damit Kopf der Akte und Titel-Verwaltung dieselbe Reihenfolge zeigen.
 *
 * @param {StandortZahl[] | null | undefined} standorte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @returns {string} leer, wenn kein Exemplar einen Standort trägt
 */
export function standortZeile(standorte, bestand) {
	const alleHier = gemeinsamerStandort(standorte, bestand);
	if (alleHier) return alleHier;
	return [...(standorte ?? [])]
		.sort(
			(a, b) => b.anzahl - a.anzahl || a.standort.localeCompare(b.standort, 'de', { numeric: true })
		)
		.map(zahlAmOrt)
		.join(' · ');
}

/**
 * Der Standort, den alle Exemplare im Bestand tragen: der Wert, mit dem das Feld „Standort" der
 * Titelmaske öffnet. Dieselbe Bedingung, unter der ein neues Exemplar ihn erbt
 * (repository.sqlGeerbterStandort); trägt eines keinen oder einen anderen, bleibt das Feld leer.
 *
 * @param {StandortZahl[] | null | undefined} standorte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @returns {string}
 */
export function gemeinsamerStandort(standorte, bestand) {
	const liste = standorte ?? [];
	const zahl = Number(bestand);
	return liste.length === 1 && zahl > 0 && liste[0].anzahl === zahl ? liste[0].standort : '';
}

/**
 * Der Text unter dem Feld „Standort", wenn die Exemplare an verschiedenen Orten stehen: die
 * Aufteilung und was ein Eintrag bewirkt. Sonst leer, dann nennt das Feld selbst den Ort.
 *
 * @param {StandortZahl[] | null | undefined} standorte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @returns {string}
 */
export function standortAufteilung(standorte, bestand) {
	const liste = standorte ?? [];
	if (liste.length === 0 || gemeinsamerStandort(liste, bestand)) return '';
	const ohne = Number(bestand) - liste.reduce((summe, s) => summe + s.anzahl, 0);
	const teile = [standortZeile(liste, bestand)];
	if (ohne > 0) teile.push(zahlAmOrt({ standort: 'ohne Standort', anzahl: ohne }));
	return `Verschieden: ${teile.join(' · ')}. Ein Eintrag gilt für alle Exemplare.`;
}
