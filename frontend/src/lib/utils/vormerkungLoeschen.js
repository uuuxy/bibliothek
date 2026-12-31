import { SvelteSet } from 'svelte/reactivity';
import { apiFetch, leseApiFehler } from '../apiFetch.js';
import { loeschenBestaetigen } from '../stores/bestaetigung.svelte.js';
import { omniboxStore } from '../stores/omnibox.svelte.js';
import { melde } from '../../inventur/lib/store.svelte.js';

/**
 * Vormerkungen, deren Löschen läuft. Ein zweiter Auftrag vor der Antwort schickte eine zweite
 * Anfrage, und deren „Reservierung nicht gefunden" stand nach dem Erfolg der ersten da.
 */
export const loeschtVormerkung = new SvelteSet();

/**
 * Löscht eine Vormerkung nach der Rückfrage, in der Leser- wie in der Buchakte und im
 * Schülerkonto. Lag das Buch für den Leser an der Theke im Abholfach, nennt der Hinweis dort es
 * danach nicht mehr; die anderen Plätze erfahren es über die Live-Leitung (OmniboxThekeHinweise).
 * @param {{ id: string, status?: string, titel?: string, schueler_id?: string }} v
 * @param {() => Promise<Response>} [sende] die Anfrage, im Schülerkonto die eigene
 * @returns {Promise<boolean>} ob die Vormerkung gelöscht ist
 */
export async function loescheVormerkung(
	v,
	sende = () => apiFetch(`/api/vormerkungen/${v.id}`, { method: 'DELETE' })
) {
	if (loeschtVormerkung.has(v.id)) return false;
	if (!(await loeschenBestaetigen('Reservierung löschen?'))) return false;
	loeschtVormerkung.add(v.id);
	try {
		const res = await sende();
		if (!res.ok) {
			melde(await leseApiFehler(res, 'Fehler beim Löschen'), 'error');
			return false;
		}
		const anDerTheke = !!v.schueler_id && v.schueler_id === omniboxStore.aktiverLeser?.id;
		if (v.status === 'abholbereit' && anDerTheke && v.titel)
			omniboxStore.nimmAusDemAbholfach(v.titel);
		melde('Reservierung gelöscht', 'success');
		return true;
	} catch {
		melde('Netzwerkfehler', 'error');
		return false;
	} finally {
		loeschtVormerkung.delete(v.id);
	}
}
