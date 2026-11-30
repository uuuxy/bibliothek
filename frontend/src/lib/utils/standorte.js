import { apiFetch } from '../apiFetch.js';

/**
 * @typedef {{ standort: string, anzahl: number }} StandortZahl
 */

/**
 * Die Standorte, die an Exemplaren im Bestand vorkommen, der häufigste zuerst — die
 * Vorschläge des Dialogs „Standort ändern". Antwortet der Server nicht, bleibt die Liste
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

/**
 * Die Standorte eines Titels in einer Zeile, der häufigste zuerst: „Bibliothek, Regal 3B (2)
 * · Lehrerschrank (1)". Getrennt wird mit dem Punkt, weil ein Standort selbst Kommas trägt.
 * Sortiert wird hier, damit Kopf der Akte und Titel-Verwaltung dieselbe Reihenfolge zeigen.
 *
 * @param {StandortZahl[] | null | undefined} standorte
 * @returns {string} leer, wenn kein Exemplar einen Standort trägt
 */
export function standortZeile(standorte) {
	return [...(standorte ?? [])]
		.sort(
			(a, b) => b.anzahl - a.anzahl || a.standort.localeCompare(b.standort, 'de', { numeric: true })
		)
		.map((s) => `${s.standort}: ${s.anzahl}`)
		.join(' · ');
}
