import { erzeugeLiveListe } from './liveListe.svelte.js';
import { apiFetch, leseApiFehler } from '../../apiFetch.js';

const ADRESSE = '/api/anliegen/offen';

/**
 * Die offenen Meldungen der Lehrkräfte und die gesuchten Bücher als Liste, in Abschnitten. Eigene Datei
 * aus demselben Grund wie klassensatzListe.svelte.js: Die Ansicht steht an der Größen-Ratsche (200 Zeilen).
 */
export function erzeugeAnliegenListe() {
	/** @type {ReturnType<typeof erzeugeLiveListe<any>>} */
	const offene = erzeugeLiveListe(ADRESSE, 'offeneAnliegen');
	const liste = $derived(offene.liste ?? []);
	// Ein Problem soll am selben Tag erledigt werden, ein Wunsch wartet auf die Bestellung.
	// Die Meldungen tragen keine Zwischenüberschrift: Sie stünde direkt unter der der Seite.
	const abschnitte = $derived(
		[
			{ titel: '', liste: liste.filter((a) => a.art !== 'wunsch') },
			{ titel: 'Wünsche', liste: liste.filter((a) => a.art === 'wunsch') }
		].filter((g) => g.liste.length > 0)
	);

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		get laedt() {
			return !offene.liste && !offene.ladefehler;
		},
		get ladefehler() {
			return offene.ladefehler;
		},
		get abschnitte() {
			return abschnitte;
		},
		erneut: offene.erneut,
		/**
		 * Fragt den Server, ob die Zeile noch offen ist; false heißt, ein anderer Platz hat sie erledigt. Es gilt
		 * diese eine Antwort, nicht die Liste: Die kann älter sein. Scheitert die Frage, wirft sie den Grund.
		 * @param {string} id
		 */
		async istNochOffen(id) {
			const res = await apiFetch(ADRESSE);
			if (!res.ok) throw new Error(await leseApiFehler(res));
			return (await res.json()).some((/** @type {{ id: string }} */ a) => a.id === id);
		},
		/** @param {string} id */
		entferne(id) {
			offene.behalte((a) => a.id !== id);
		}
	});
}
