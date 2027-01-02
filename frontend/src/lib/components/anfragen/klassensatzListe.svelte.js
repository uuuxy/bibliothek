import { erzeugeLiveListe } from './liveListe.svelte.js';

/** @param {any} r */
const istOffen = (r) => !r.erledigt;

/**
 * Die Klassensatz-Reservierungen als Liste. Eigene Datei, weil die Ansicht an der Größen-Ratsche steht
 * (200 Zeilen). Der Server nennt auch die bereitgestellten; zu tun und im Menü gezählt sind die offenen.
 */
export function erzeugeKlassensatzListe() {
	/** @type {ReturnType<typeof erzeugeLiveListe<any>>} */
	const alle = erzeugeLiveListe(
		'/api/reservierungen/klassensatz',
		'pendingReservierungen',
		(zeilen) => zeilen.filter(istOffen).length
	);
	const liste = $derived(alle.liste ?? []);

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		get offene() {
			return liste.filter(istOffen);
		},
		get laedt() {
			return !alle.liste && !alle.ladefehler;
		},
		get ladefehler() {
			return alle.ladefehler;
		},
		erneut: alle.erneut,
		/** @param {string} id */
		entferne(id) {
			alle.behalte((r) => r.id !== id);
		},
		/**
		 * Die Zeile rückt mit ihren neuen Feldern an den Anfang: „Zuletzt bereitgestellt“ nennt
		 * das zuletzt Bereitgestellte zuerst, wie der Server nach dem Neuladen.
		 * @param {string} id @param {Record<string, any>} felder
		 */
		stelleBereit(id, felder) {
			alle.aendere((zeilen) => {
				const r = zeilen.find((x) => x.id === id);
				return r ? [{ ...r, ...felder }, ...zeilen.filter((x) => x.id !== id)] : zeilen;
			});
		}
	});
}
