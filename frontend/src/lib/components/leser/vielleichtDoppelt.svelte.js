import { apiClient, apiFetch, leseApiFehler } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

/**
 * „Vielleicht doppelt“ in der Leserdatei: die Paare, die dieselbe Person sein könnten
 * (internal/lusd/doppelt.go), und das Nein dazu. Eigene Datei, weil Schuelerdatei an der
 * Größen-Ratsche steht; den Reiter zeigt sie nur, solange es Paare gibt (schuelerdateiReiter.js).
 *
 * Ein gescheiterter Abruf lässt den Reiter weg: Die Liste ist ein Vorschlag, und ohne sie fehlt
 * an der Theke nichts. Ein gescheitertes Nein meldet den Grund des Servers und lädt nach, damit
 * die Liste zeigt, was gilt (wie papierkorbListe.svelte.js).
 *
 * @param {() => boolean} darf ob der Bediener zusammenführen darf (merge_students); ohne das Recht
 *   fragt der Lader nicht, der Server lehnte mit 403 ab
 */
export function erzeugeVielleichtDoppelt(darf) {
	/** @type {{ a: any, b: any }[]} */
	let paare = $state.raw([]);

	async function lade() {
		if (!darf()) return;
		try {
			const res = await apiFetch('/api/schueler/vielleicht-doppelt');
			if (!res.ok) throw new Error(await leseApiFehler(res));
			const daten = await res.json();
			paare = Array.isArray(daten) ? daten : [];
		} catch (err) {
			console.error('Fehler beim Laden von „Vielleicht doppelt“:', err);
		}
	}

	/** Die beiden sind zwei Menschen: Die Karte geht, und das Paar kommt nicht wieder. @param {{ a: any, b: any }} paar */
	async function nichtDoppelt(paar) {
		try {
			const res = await apiClient.post('/api/schueler/nicht-doppelt', {
				leser_ids: [paar.a.id, paar.b.id]
			});
			if (res.ok) {
				paare = paare.filter((p) => p.a.id !== paar.a.id || p.b.id !== paar.b.id);
				return;
			}
			snackbars.addToast(await leseApiFehler(res, '„Nicht doppelt“ nicht gespeichert'), 'error');
			await lade();
		} catch (err) {
			snackbars.addToast('Netzwerkfehler: „Nicht doppelt“ nicht gespeichert', 'error');
			console.error('Fehler bei „Nicht doppelt“:', err);
		}
	}

	lade();

	return /** @satisfies {object} */ ({
		get paare() {
			return paare;
		},
		lade,
		nichtDoppelt
	});
}
