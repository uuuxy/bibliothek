import { SvelteSet } from 'svelte/reactivity';
import { apiFetch, leseApiFehlerMitDaten } from '../apiFetch.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import { formatDatum } from './format.js';

/** Ausleihen, deren Verlängern läuft: Ein zweiter Klick vor der Antwort verlängerte noch einmal. */
export const verlaengertAusleihe = new SvelteSet();

/**
 * Verlängert eine Ausleihe, in der Leserakte wie im Schülerkonto, und sagt, bis wann. Die gezeigte
 * Frist geht mit: Hat ein früherer Auftrag schon gewirkt, etwa einer, dessen Antwort verloren ging,
 * verlängert der Server nicht noch einmal.
 * @param {string} id
 * @param {string} gezeigt die Frist, die beim Klick zu sehen war
 * @param {(daten: object) => Promise<Response>} [sende] die Anfrage, im Schülerkonto die eigene
 * @returns {Promise<any>} was der Server antwortet, auch ablehnend; null, wenn er nichts sagt
 */
export async function verlaengereAusleihe(
	id,
	gezeigt,
	sende = (daten) =>
		apiFetch(`/api/ausleihen/${id}/verlaengern`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(daten)
		})
) {
	if (!id || verlaengertAusleihe.has(id)) return null;
	verlaengertAusleihe.add(id);
	try {
		const res = await sende({ frist_bisher: gezeigt });
		if (!res.ok) {
			// Die Begründung des Servers („Ausleihe gesperrt (Grund)“) sagt, was zu tun ist.
			const { meldung, daten } = await leseApiFehlerMitDaten(res, 'Verlängerung nicht möglich');
			melde(meldung, res.status === 409 ? 'info' : 'error');
			return daten;
		}
		const daten = await res.json();
		// Mit dem neuen Datum: Wer auf den Knopf sieht, sähe sonst nichts passieren.
		const neu = formatDatum(daten.neues_rueckgabe_datum ?? daten.rueckgabe_frist);
		melde(`Verlängert bis ${neu}`, 'success');
		return daten;
	} catch (e) {
		console.error(e);
		melde('Netzwerkfehler bei der Verlängerung', 'error');
		return null;
	} finally {
		verlaengertAusleihe.delete(id);
	}
}
