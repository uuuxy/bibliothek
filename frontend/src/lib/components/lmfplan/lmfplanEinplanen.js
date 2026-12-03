// lmfplanEinplanen.js — was ohne Zutun in den Plan kommt und was ein Klick nachholt. Eine
// neue Klasse (nach dem LUSD-Import) setzt der Planer beim Öffnen an ihren Platz, denn dorthin
// käme sie ohnehin, und einzeln geklickt waren es nach dem Import Dutzende. Die Oberstufe
// bleibt beim Büchertausch draußen, bis „Oberstufe einplanen" sie holt: An manchen Schulen
// gehört sie dazu, an anderen organisiert sie sich selbst.
import { bewusstDraussen, entwurfAus, klasseHinein, normKey } from './lmfplanDienst.js';

/** @typedef {import('./lmfplanDienst.js').PlanStand} PlanStand */
/** @typedef {import('./lmfplanDienst.js').PlanEntwurf} PlanEntwurf */

/** Der Entwurf, mit dem der Planer öffnet: der gespeicherte Plan (oder der Vorschlag) und
 *  jede Klasse, die weder darin steht noch bewusst draußen bleibt, an ihrem Platz
 *  (lmfplanZeilen.einordnen). Gespeichert ist sie erst mit „Plan speichern"; bis dahin
 *  entsteht sie bei jedem Öffnen genauso wieder.
 *  @param {PlanStand} stand @returns {PlanEntwurf} */
export function ausgangsEntwurf(stand) {
	const e = entwurfAus(stand);
	const draussen = bewusstDraussen(stand);
	return e.ausgelassen.filter((k) => !draussen(k)).reduce((x, k) => klasseHinein(x, k).entwurf, e);
}

/** Wie viele Klassen im Entwurf stehen, im gespeicherten Plan aber nicht: Für sie gilt der
 *  Plan erst nach „Plan speichern". Ohne laufenden Plan ist ohnehin nichts gespeichert.
 *  @param {PlanStand | null} stand @param {PlanEntwurf} e */
export function neuImPlan(stand, e) {
	if (!stand?.plan || stand.vorbei) return 0;
	const gespeichert = new Set(stand.zeilen.flatMap((z) => z.klassen.map(normKey)));
	const neue = e.zeilen.flatMap((z) => z.klassen.map(normKey)).filter((k) => !gespeichert.has(k));
	return new Set(neue).size;
}

/** Die Klassen der Oberstufe, die draußen stehen. Beim Büchertausch lässt die Regel genau sie
 *  aus (service.IstAusgelassenImLMFPlan); bei der Ausgabe entscheiden die Eingangsjahrgänge.
 *  @param {string} art @param {PlanStand | null} stand @param {PlanEntwurf} e */
export function oberstufeDraussen(art, stand, e) {
	if (art !== 'rueckgabe') return [];
	const regel = new Set((stand?.ausgelassen_regel ?? []).map(normKey));
	return e.ausgelassen.filter((k) => regel.has(normKey(k)));
}
