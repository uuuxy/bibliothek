import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { fehlertext } from '../../utils/fehlertext.js';

// Was die Oberfläche nach dem Löschen eines Kontos meldet. Gelöscht wird der Zugang; die Person
// dahinter bleibt in der Leserdatei, wenn sie einen Ausweis trägt oder etwas an ihrem Eintrag
// hängt (repository.LoescheKonto, leser_bleibt). Die Meldung sagt es, statt „gelöscht" zu melden.

/**
 * @param {{ leser_bleibt?: boolean } | null | undefined} antwort die Antwort von DELETE /api/benutzer/{id}
 * @returns {string}
 */
function meldungNachLoeschung(antwort) {
	return antwort?.leser_bleibt
		? 'Zugang gelöscht. Der Eintrag der Person in der Leserdatei bleibt; dort lässt er sich löschen.'
		: 'Benutzer erfolgreich gelöscht';
}

/**
 * Löscht ein Konto auf dem Server. Bei 409 (offene Handapparat-Ausleihen) trägt die Meldung des
 * Servers schon den Hinweis „Bitte zuerst zurückbuchen.“; leseApiFehler packt sie aus dem JSON aus.
 * @param {string} id
 * @returns {Promise<{ ok: boolean, meldung: string }>} bei ok die Meldung nach dem Löschen
 */
export async function sendeLoeschung(id) {
	try {
		const res = await apiFetch(`/api/benutzer/${id}`, { method: 'DELETE' });
		if (!res.ok) return { ok: false, meldung: await leseApiFehler(res) };
		return { ok: true, meldung: meldungNachLoeschung(await res.json()) };
	} catch (err) {
		return { ok: false, meldung: fehlertext(err) };
	}
}
