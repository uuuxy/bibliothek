// anfrageBremse.js — weist die Anfragebremse des Servers ab (internal/api/anfrage_bremse.go), hat er
// die Anfrage nicht bearbeitet, und nach der genannten Zeit ist sein Vorrat wieder voll. Sie geht
// deshalb still noch einmal hinaus, mit wachsender Wartezeit und einer kleinen Zufallszugabe, damit
// eine abgewiesene Salve nicht wieder auf einmal ankommt. Die Bremse der Anmeldung nennt keine Zeit.

/** So oft geht eine abgewiesene Anfrage höchstens noch einmal hinaus: nach 1, 2 und 4 Sekunden. */
export const WIEDERHOLUNGEN_NACH_BREMSE = 3;

/** Eine längere Wartezeit als diese (Sekunden) wartet niemand an der Theke ab. */
const LAENGSTE_WARTEZEIT_S = 5;

/**
 * fetch, das eine Abweisung der Anfragebremse still wiederholt; die Argumente gehen unverändert an
 * fetch. Das Signal der Frist bricht auch das Warten ab, der nächste Versuch scheitert dann an ihm.
 * @param {Parameters<typeof fetch>} argumente
 * @returns {Promise<Response>}
 */
export async function holeTrotzBremse(...argumente) {
	for (let versuch = 0; ; versuch++) {
		const antwort = await fetch(...argumente);
		const sekunden = wartezeitDerBremse(antwort);
		if (sekunden === null || versuch >= WIEDERHOLUNGEN_NACH_BREMSE) return antwort;
		await warte(sekunden * 2 ** versuch * 1000 + Math.random() * 250, argumente[1]?.signal);
	}
}

/**
 * @param {Response} antwort
 * @returns {number | null} Sekunden bis zum nächsten Versuch; null, wenn nicht die Bremse abwies
 */
function wartezeitDerBremse(antwort) {
	if (antwort.status !== 429) return null;
	const sekunden = Number(antwort.headers?.get('Retry-After'));
	if (!Number.isFinite(sekunden) || sekunden <= 0 || sekunden > LAENGSTE_WARTEZEIT_S) return null;
	return sekunden;
}

/**
 * @param {number} ms
 * @param {AbortSignal | null} [signal]
 * @returns {Promise<void>}
 */
function warte(ms, signal) {
	return new Promise((weiter) => {
		const zeitgeber = setTimeout(weiter, ms);
		signal?.addEventListener(
			'abort',
			() => {
				clearTimeout(zeitgeber);
				weiter();
			},
			{ once: true }
		);
	});
}
