import { apiFetch, leseApiFehler } from '../../apiFetch.js';

/**
 * Die offenen Meldungen der Lehrkräfte als Liste, in Abschnitten. Eigene Datei aus demselben Grund wie
 * klassensatzListe.svelte.js: Die Ansicht steht an der Größen-Ratsche (200 Zeilen), und das
 * Laden hat mit dem Abhaken und dem Druck nichts zu tun. Leer heißt leer — ein Ladefehler
 * heißt Ladefehler.
 */
export function erzeugeAnliegenListe() {
	/** @type {any[]} */
	let liste = $state([]);
	let laedt = $state(true);
	let ladefehler = $state('');
	// Ein Problem soll am selben Tag erledigt werden, ein Wunsch wartet auf die Bestellung.
	// Die Meldungen tragen keine Zwischenüberschrift: Sie stünde direkt unter der der Seite.
	const abschnitte = $derived(
		[
			{ titel: '', liste: liste.filter((a) => a.art !== 'wunsch') },
			{ titel: 'Wünsche', liste: liste.filter((a) => a.art === 'wunsch') }
		].filter((g) => g.liste.length > 0)
	);

	async function laden() {
		laedt = true;
		try {
			const res = await apiFetch('/api/anliegen/offen');
			if (res.ok) {
				liste = (await res.json()) || [];
				ladefehler = '';
			} else {
				liste = [];
				ladefehler = await leseApiFehler(res);
			}
		} catch {
			liste = [];
			ladefehler = 'Die Meldungen konnten nicht geladen werden: Server nicht erreichbar';
		} finally {
			laedt = false;
		}
	}

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		get laedt() {
			return laedt;
		},
		get ladefehler() {
			return ladefehler;
		},
		get abschnitte() {
			return abschnitte;
		},
		laden,
		/** @param {string} id */
		entferne(id) {
			liste = liste.filter((/** @type {any} */ a) => a.id !== id);
		}
	});
}
