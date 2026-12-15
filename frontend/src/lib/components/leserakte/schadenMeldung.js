import { apiClient } from '../../apiFetch.js';

/**
 * Schickt die Wahl aus „Verlust oder Schaden melden“ an den Server. Verlust und Schaden beenden die
 * Ausleihe und buchen eine Forderung; „gesucht“ lässt sie stehen und meldet nur die Suche
 * (internal/api/schaden/ausleihe_gesucht.go).
 * @param {{ id: string, ausleihe_id: string }} exemplar die Zeile der Leserakte
 * @param {string} leserId
 * @param {string} grund
 * @param {number} betrag
 * @param {string} art 'nicht_zurueckgegeben', 'beschaedigt' oder 'gesucht'
 * @returns {Promise<Response>}
 */
export function sendeSchadenMeldung(exemplar, leserId, grund, betrag, art) {
	if (art === 'gesucht') {
		return apiClient.post(`/api/ausleihen/${exemplar.ausleihe_id}/gesucht`, { grund });
	}
	return apiClient.post(`/api/damage/report`, {
		loan_id: exemplar.ausleihe_id,
		schueler_id: leserId,
		// LaufendeAusleihe liefert die Exemplar-ID als `id` — ein
		// `exemplar_id`-Feld gibt es dort nicht (500: leere UUID).
		copy_id: exemplar.id,
		beschreibung: grund,
		art,
		betrag
	});
}
