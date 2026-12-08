import { apiFetch, leseApiFehler } from '../../apiFetch.js';

/**
 * Die Klassensatz-Reservierungen als Liste — eigene Datei, weil die Ansicht an der
 * Größen-Ratsche steht (200 Zeilen) und das Laden mit den Dialogen daneben nichts zu tun
 * hat. Dieselbe Auslagerung wie schuelerSuche, klassenVorschlaege und geraeteListe.
 *
 * „Keine offenen Klassensatz-Reservierungen" heißt: niemand wartet. Nach einem
 * gescheiterten Abruf stünde derselbe Satz da, und wer auf Bücher für eine
 * Unterrichtsstunde mit Termin wartet, wartete weiter; deshalb ein eigener Fehlerzustand.
 */
export function erzeugeKlassensatzListe() {
	/** @type {any[]} */
	let liste = $state([]);
	let laedt = $state(true);
	let ladefehler = $state('');

	async function laden() {
		laedt = true;
		try {
			const res = await apiFetch('/api/reservierungen/klassensatz');
			if (!res.ok) throw new Error(await leseApiFehler(res));
			liste = (await res.json()) || [];
			ladefehler = '';
		} catch (err) {
			// Leer heißt leer — ein Ladefehler heißt Ladefehler.
			liste = [];
			ladefehler =
				err instanceof Error && err.message
					? err.message
					: 'Die Reservierungen konnten nicht geladen werden';
		} finally {
			laedt = false;
		}
	}

	return /** @satisfies {object} */ ({
		get liste() {
			return liste;
		},
		/** GET liefert die ganze Historie (erledigt + offen); die Arbeitsliste zeigt die offenen. */
		get offene() {
			return liste.filter((/** @type {any} */ r) => !r.erledigt);
		},
		get laedt() {
			return laedt;
		},
		get ladefehler() {
			return ladefehler;
		},
		laden,
		/** @param {string} id */
		entferne(id) {
			liste = liste.filter((/** @type {any} */ r) => r.id !== id);
		},
		/**
		 * Die Zeile rückt mit ihren neuen Feldern an den Anfang: „Zuletzt bereitgestellt“ nennt
		 * das zuletzt Bereitgestellte zuerst, wie der Server nach dem Neuladen.
		 * @param {string} id @param {Record<string, any>} felder
		 */
		stelleBereit(id, felder) {
			const r = liste.find((/** @type {any} */ x) => x.id === id);
			if (!r) return;
			liste = [{ ...r, ...felder }, ...liste.filter((/** @type {any} */ x) => x.id !== id)];
		}
	});
}
