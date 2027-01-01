import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { normalisiereScan } from '../../utils/scanEinordnen.js';
import { erzeugeSucheBeimTippen } from '../../utils/sucheBeimTippen.svelte.js';

/**
 * Die Kandidatensuche des Zusammenführen-Dialogs.
 *
 * @param {() => string} profilId — ID des Datensatzes, aus dessen Akte gesucht wird; er
 *   selbst ist kein Kandidat (der Server schließt ihn aus).
 */
export const erzeugeKandidatenSuche = (profilId) =>
	erzeugeSucheBeimTippen(async (q) => {
		const res = await apiFetch(
			`/api/schueler/${profilId()}/zusammenfuehren-kandidaten?q=${encodeURIComponent(q)}`
		);
		if (!res.ok) return { treffer: [], fehler: await leseApiFehler(res) };
		return { treffer: (await res.json()) ?? [], fehler: '' };
	}, normalisiereScan);
