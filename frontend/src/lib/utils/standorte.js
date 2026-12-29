import { apiFetch } from '../apiFetch.js';
import { wertZeile } from './exemplarwerte.js';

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
 * in der Titel-Verwaltung (repository.zaehleFreitext): nur Exemplare im Bestand, die der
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

/**
 * Wo die Exemplare eines Titels stehen, in einer Zeile (wertZeile), für den Kopf der Buchakte, die
 * Titel-Verwaltung und den Druck.
 *
 * @param {StandortZahl[] | null | undefined} standorte
 * @param {number | string | null | undefined} bestand die Exemplare im Bestand
 * @returns {string} leer, wenn kein Exemplar einen Standort trägt
 */
export const standortZeile = (standorte, bestand) => wertZeile(standorte, bestand, 'standort');
