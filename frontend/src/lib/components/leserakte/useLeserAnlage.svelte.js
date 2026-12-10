import { tick } from 'svelte';
import { apiClient, leseApiFehlerMitDaten } from '../../apiFetch.js';
import { istKollegium, artMitKonto } from '../leser/leserArt.js';
import { mitVereinheitlichterNummer } from '../../utils/scanEinordnen.js';
import { anlageNutzlast } from './leserNutzlast.js';
import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';

// Die Felder, an denen die Seite einen Satz des Servers zeigt; jeder andere kommt als Dialog.
const FELDER_MIT_SATZ = [
	'vorname',
	'nachname',
	'geburtsdatum',
	'klasse',
	'barcode_id',
	'email',
	'ldap_kennung'
];

/**
 * „Leser anlegen“ auf der Seite der Akte (LeserBearbeiten ohne Leser). Was fehlt, steht nach
 * „Speichern“ an jedem Feld auf einmal, eine Ablehnung des Servers an ihrem Feld, bis sich die
 * Angabe ändert. Die Pflichten hängen an der Art wie im Server (pruefeLeserAngaben); hier
 * ersparen sie nur den Umweg über seine Antwort. Wie im Dialog läuft die Anfrage weiter, wenn die
 * Seite schließt; was danach ankommt, zeigt die Snackbar (ui/dialogAnfrage).
 * @param {{
 *   eingaben: any,
 *   getBereich: () => HTMLElement | undefined,
 *   onAngelegt: (id: string) => void,
 *   showSnackbar: (msg: string, type: 'success' | 'error') => void
 * }} teile
 */
export function useLeserAnlage({ eingaben, getBereich, onAngelegt, showSnackbar }) {
	let speichert = $state(false);
	let verlangt = $state(false);
	/** @type {{ feld: string, meldung: string, wert: unknown } | null} */
	let feldFehler = $state(null);
	const anfrage = erzeugeDialogAnfrage(() => true);

	// Was „Speichern“ jetzt schickte. Ein Satz des Servers steht, bis sich sein Feld darin ändert
	// oder nicht mehr mitgeht (eine Art ohne Zugang, ohne Klasse).
	const rumpf = () => mitVereinheitlichterNummer(anlageNutzlast(eingaben));

	/** Die fehlenden Pflichtangaben je Feld. @returns {Record<string, string>} */
	function fehlendeAngaben() {
		/** @type {Record<string, string>} */
		const fehlt = {};
		if (!eingaben.vorname.trim()) fehlt.vorname = 'Bitte einen Vornamen eintragen';
		if (!eingaben.nachname.trim()) fehlt.nachname = 'Bitte einen Nachnamen eintragen';
		if (istKollegium({ art: eingaben.art })) {
			// Aus der Schul-E-Mail entsteht das Anmeldekonto; weil sie eindeutig ist, findet die
			// spätere Selbstanmeldung über „Mein Portal“ diesen Eintrag wieder.
			if (artMitKonto(eingaben.art) && !eingaben.email.trim())
				fehlt.email =
					'Die Schul-E-Mail-Adresse fehlt. Ohne sie steht die Person doppelt in der Leserdatei, sobald sie sich über „Mein Portal“ selbst anmeldet.';
			return fehlt;
		}
		if (!eingaben.geburtsdatum.trim())
			fehlt.geburtsdatum =
				'Geburtsdatum fehlt. Ohne Geburtsdatum kann der LUSD-Import diesen Schüler später nicht wiedererkennen, er würde doppelt angelegt.';
		if (!eingaben.klasse.trim()) fehlt.klasse = 'Bitte eine Klasse wählen';
		return fehlt;
	}

	const meldungen = $derived.by(() => {
		const m = verlangt ? fehlendeAngaben() : /** @type {Record<string, string>} */ ({});
		const f = feldFehler;
		if (f && rumpf()[f.feld] === f.wert) m[f.feld] ??= f.meldung;
		return m;
	});

	async function fokusAufErstenFehler() {
		await tick();
		const erstes = getBereich()?.querySelector('[aria-invalid="true"]');
		if (erstes instanceof HTMLElement) erstes.focus();
	}

	async function legeAn() {
		if (speichert) return;
		verlangt = true;
		feldFehler = null;
		if (Object.keys(fehlendeAngaben()).length) return fokusAufErstenFehler();

		const gesendet = rumpf();
		const name = `${eingaben.vorname.trim()} ${eingaben.nachname.trim()}`;
		speichert = true;
		const lauf = anfrage.beginne();
		try {
			const res = await apiClient.post('/api/schueler', gesendet);
			if (res.ok) {
				const { id } = await res.json();
				showSnackbar(`${name} ist angelegt`, 'success');
				if (lauf.nochOffen()) onAngelegt(id);
				return;
			}
			// Der Server erklärt den Doppeleintrag; seine Meldung nennt den Fall (Name beim
			// Kollegium, Name und Geburtsdatum beim Schüler).
			const { meldung, daten } = await leseApiFehlerMitDaten(
				res,
				res.status === 409 ? 'Diese Person gibt es bereits' : 'Nicht angelegt'
			);
			const feld = FELDER_MIT_SATZ.find((f) => f === daten?.feld && f in gesendet) ?? '';
			if (!feld) return lauf.scheitert(meldung, 'Nicht angelegt', legeAn);
			lauf.fehler(meldung, () => {
				feldFehler = { feld, meldung, wert: gesendet[feld] };
				fokusAufErstenFehler();
			});
		} catch (err) {
			lauf.scheitert('Netzwerkfehler beim Anlegen', 'Nicht angelegt', legeAn);
			console.error(err);
		} finally {
			speichert = false;
		}
	}

	return /** @satisfies {object} */ ({
		get meldungen() {
			return meldungen;
		},
		get speichert() {
			return speichert;
		},
		legeAn
	});
}
