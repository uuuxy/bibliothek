<script>
	import { apiFetch, leseApiFehler } from '../../../../lib/apiFetch.js';
	import { bestaetigen, bestaetigungStore } from '../../../../lib/stores/bestaetigung.svelte.js';
	import { appState, melde } from '$lib/store.svelte.js';
	import { coverNeuHolen } from '../../admin_api.js';
	import {
		loescheTitelMitRueckfrage,
		meldungZumErgebnis
	} from '../../../../lib/components/buchakte/titelLoeschen.js';
	import {
		stehtInSicht,
		verringernRueckfrage,
		BestandVeraltetFehler,
		DubletteFehler
	} from '../../buch_speichern.js';
	import { frageVorhandenenOeffnen, speichereMitFrage } from '../../buch_vorhanden.js';
	import { uebernimmGespeichert } from '../../buch_felder.js';
	import { fehlertext } from '../../../../lib/utils/fehlertext.js';
	import { verkleinereBild } from '../../../../lib/utils/bildVerkleinern.js';

	let { titelListe = $bindable(), istBearbeitung = $bindable(), formular = $bindable() } = $props();

	// Bis eine Antwort da ist, kann die Maske zu und ein anderer Titel offen sein: Die Antwort
	// gilt dem Titel, aus dessen Maske sie kam, und lässt den anderen, wie er ist.

	/** Löschen aus der Maske: derselbe Dialog wie in der Buchakte (titelLoeschen.js). */
	export async function titelLoeschen() {
		const maske = formular;
		if (!maske.id) return;
		try {
			const ergebnis = await loescheTitelMitRueckfrage([maske.id], maske.title);
			if (!ergebnis) return;
			titelListe = titelListe.filter((/** @type {any} */ b) => !ergebnis.geloescht.includes(b.id));
			if (formular === maske) istBearbeitung = false;
			melde(meldungZumErgebnis(ergebnis), 'success');
		} catch (fehler) {
			melde(fehlertext(fehler), 'error');
		}
	}

	// Ein zweiter Klick in der Maske, deren Speichern läuft, schickt nichts: Seine Anfrage träfe
	// den Stand der ersten und käme als Ablehnung zurück.
	/** @type {any} */
	let speichernde = null;

	/** Speichert die Maske. Pflicht ist der Titel, das prüft der Knopf (BuchFormular). */
	export async function speichereAenderungen() {
		const maske = formular;
		const nochOffen = () => istBearbeitung && formular === maske;
		// „Speichern“ wartet auf die ISBN-Abfrage. Ging die Maske inzwischen zu (sie blendet noch aus),
		// ist verworfen; steht eine Frage davor, gilt ihre Antwort und nicht der Klick von vorhin.
		if (!istBearbeitung || bestaetigungStore.anfrage || speichernde === maske) return;
		speichernde = maske;
		try {
			const frage = verringernRueckfrage(maske);
			if (frage && !(await bestaetigen(frage))) return;

			const neu = !maske.id;
			const updated = await speichereMitFrage(maske, nochOffen);
			// Die Frage nach dem gleichnamigen Titel führte zu ihm oder blieb ohne Antwort.
			if (!updated) return;
			// Die Antwort ist der gespeicherte Titel samt Bestand; die Zeile der Liste wird sie.
			const bestand = Number(updated.stock) || 0;
			if (titelListe.some((/** @type {any} */ b) => b.id === updated.id)) {
				titelListe = titelListe.map((/** @type {any} */ b) => (b.id === updated.id ? updated : b));
			} else if (stehtInSicht(bestand, appState.bestandsAnsicht)) {
				titelListe = [updated, ...titelListe];
			}

			// Sync with appState so Omnibox/Catalog update immediately
			if (appState.selectedBook && appState.selectedBook.id === updated.id) {
				appState.selectedBook = updated;
			}

			if (nochOffen()) istBearbeitung = false;
			melde(
				neu && bestand === 0
					? 'Titel ohne Exemplar gespeichert. Er steht unter „Ohne Exemplare“.'
					: 'Buch gespeichert',
				'success'
			);
		} catch (e) {
			// Neue Maske: Statt nur abzulehnen, führt sie zum Titel, der die ISBN schon trägt.
			if (e instanceof DubletteFehler && !maske.id && nochOffen()) {
				await frageVorhandenenOeffnen(e.message, e.vorhanden);
				return;
			}
			// Ein anderer Platz hat den Bestand geändert: Das Feld zeigt den neuen Stand, die
			// übrigen Eingaben der Maske bleiben stehen.
			if (e instanceof BestandVeraltetFehler) {
				maske.stock = maske.stockGesehen = e.bestand;
			}
			melde(fehlertext(e), 'error');
		} finally {
			if (speichernde === maske) speichernde = null;
		}
	}

	// Ein Cover wird höchstens 600 × 900 Pixel groß gespeichert.
	/** @param {File} file */
	async function compressImageToWebp(file) {
		const blob = await verkleinereBild(file, { maxBreite: 600, maxHoehe: 900, guete: 0.82 });
		return new File([blob], file.name.replace(/\.[^/.]+$/, '.webp'), { type: 'image/webp' });
	}

	/**
	 * Zeigt das gespeicherte Cover in der Maske und in der Zeile seines Titels.
	 * @param {string} id
	 * @param {string} coverUrl
	 */
	function zeigeCover(id, coverUrl) {
		if (formular.id === id) uebernimmGespeichert(formular, 'coverUrl', coverUrl);
		titelListe = titelListe.map((/** @type {any} */ b) => (b.id === id ? { ...b, coverUrl } : b));
	}

	/** „Cover neu holen": nur das Bild, Titel und Autor bleiben (Server-Regel). */
	export async function holeCoverNeu() {
		const { id } = formular;
		if (!id) return;
		try {
			zeigeCover(id, await coverNeuHolen(id));
			melde('Cover neu geholt', 'success');
		} catch (err) {
			melde(fehlertext(err), 'error');
		}
	}

	/** @param {Event} e */
	export async function ladeCoverHoch(e) {
		const target = /** @type {HTMLInputElement} */ (e.target);
		let file = target.files ? target.files[0] : null;
		const { id } = formular;
		if (!file || !id) return;

		try {
			if (file.type.startsWith('image/')) {
				file = await compressImageToWebp(file);
			}
		} catch (err) {
			console.error('WebP compression failed, using original file:', err);
		}

		const fd = new FormData();
		fd.append('cover', /** @type {File} */ (file));
		try {
			const res = await apiFetch(`/api/books/${id}/cover-upload`, {
				method: 'POST',
				credentials: 'include',
				headers: {},
				body: fd
			});
			if (!res.ok) throw new Error(await leseApiFehler(res, 'Upload fehlgeschlagen'));
			zeigeCover(id, (await res.json()).coverUrl);
			melde('Cover erfolgreich hochgeladen', 'success');
		} catch (err) {
			melde(fehlertext(err), 'error');
		}
	}
</script>
