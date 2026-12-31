/**
 * Exemplare löschen, in der Buchakte, in der Buchmaske und im Bücherstapel: Der Dialog fragt nach
 * dem Grund, vorgewählt „Alter Bestand"; das Exemplar wird ausgesondert und steht mit diesem Grund im
 * Abgangsbuch (DELETE /api/buecher/exemplare/{id}), außer es war nur bestellt: Dann kam es nie in den
 * Bestand. Ein verliehenes lehnt der Server ab und nennt den Weg über die Leserakte.
 */
import { melde } from '../../../inventur/lib/store.svelte.js';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { loeschenMitGrund } from '../../stores/bestaetigung.svelte.js';
import { aufgedruckteNummer } from '../../utils/altsoftwareEtikett.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { anzahlText } from '../../utils/format.js';

/**
 * Was mit den Exemplaren geschieht, ein Satz.
 * @param {number} anzahl @param {number} bestellt
 */
function folgeDesLoeschens(anzahl, bestellt) {
	if (bestellt === anzahl)
		return anzahl === 1
			? 'Es ist nur bestellt und kommt nicht ins Abgangsbuch'
			: 'Sie sind nur bestellt und kommen nicht ins Abgangsbuch';
	if (anzahl === 1) return 'Es kommt mit diesem Grund ins Abgangsbuch';
	const satz = 'Sie kommen mit diesem Grund ins Abgangsbuch';
	if (bestellt === 0) return satz;
	const ausgenommen = bestellt === 1 ? 'dem bestellten' : `den ${bestellt} bestellten`;
	return `${satz}, außer ${ausgenommen}`;
}

/**
 * Fragt nach dem Grund für die genannten Exemplare.
 * @param {string[]} barcodes
 * @param {number} bestellt so viele davon sind nur bestellt (exemplarZahlen)
 * @returns {Promise<string | null>} der Grund, null: abgebrochen
 */
export async function frageGrundFuerExemplare(barcodes, bestellt) {
	const eines = barcodes.length === 1;
	const wahl = await loeschenMitGrund({
		titel: eines
			? `Exemplar ${aufgedruckteNummer(barcodes[0])} löschen?`
			: `${barcodes.length} Exemplare löschen?`,
		text: folgeDesLoeschens(barcodes.length, bestellt)
	});
	return wahl?.grund ?? null;
}

/**
 * Löscht ein Exemplar mit dem Grund.
 * @param {string} id
 * @param {string} grund
 * @throws {Error} mit der Meldung des Servers
 */
export async function loescheExemplarMitGrund(id, grund) {
	const res = await apiFetch(`/api/buecher/exemplare/${id}`, {
		method: 'DELETE',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ grund })
	});
	if (!res.ok) throw new Error(await leseApiFehler(res, 'Fehler beim Löschen des Exemplars'));
}

/**
 * Löscht mehrere Exemplare mit demselben Grund und meldet, wie viele gelöscht sind und warum der
 * Server die übrigen ablehnt.
 * @param {string[]} ids
 * @param {string} grund
 * @returns {Promise<string[]>} die gelöschten
 */
export async function loescheExemplareMitGrund(ids, grund) {
	const ergebnisse = await Promise.allSettled(ids.map((id) => loescheExemplarMitGrund(id, grund)));
	const geloescht = ids.filter((_, i) => ergebnisse[i].status === 'fulfilled');
	const abgelehnt = ergebnisse.find((e) => e.status === 'rejected');
	if (geloescht.length > 0)
		melde(
			`${anzahlText(geloescht.length, 'Exemplar', 'Exemplare')} erfolgreich gelöscht`,
			'success'
		);
	if (abgelehnt) {
		const anzahl = `${ids.length - geloescht.length} von ${anzahlText(ids.length, 'Exemplar', 'Exemplaren')}`;
		melde(`${anzahl} nicht gelöscht: ${fehlertext(abgelehnt.reason)}`, 'error');
	}
	return geloescht;
}
