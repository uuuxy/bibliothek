// Ein Scan auf der Seite „Anfragen“ zählt wie an der Ausleihe ohne offene Akte: Wer dort liest, welches Buch
// zurückzulegen ist, scannt es, ohne die Seite zu wechseln. Eine Akte, die an der Ausleihe noch offen steht,
// bekommt es nicht (ohneAkte.js).

import { appState } from '../../../inventur/lib/store.svelte.js';
import { abholfachStore, erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { istAnderesKonto } from '../../stores/thekeLeeren.js';
import { gescannteNummer } from '../../utils/altsoftwareEtikett.js';
import { spieleErfolgston } from '../../utils/audio.js';
import { hinweisAmBuch } from '../../utils/ausgabeHinweise.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { meldungAusTeilen } from '../../utils/format.js';
import { rueckgabeSatz, rueckkehrTeile } from '../../utils/rueckgabeSaetze.js';
import { normalisiereScan } from '../../utils/scanEinordnen.js';
import { erzeugeScanReihe } from '../../utils/scanReihe.svelte.js';
import { lehneScanAb } from '../../utils/scanSchutz.js';
import { satzZurUnbekanntenNummer } from '../../utils/unbekannteNummer.js';
import { bucheOhneAkte } from './ohneAkte.js';

/** Im Aufbau der Seite aufrufen: Ihre Scans gehören dem Konto, das dann angemeldet ist. */
export function erzeugeAnfragenScan() {
	const konto = authStore.currentUser;
	const nenneAbholfach = erzeugeAbholfachHinweis();
	const reihe = erzeugeScanReihe(buche);
	/** Nummern ohne Antwort: Liest der Scanner zweimal, nennte das Fenster dasselbe Buch doppelt. */
	const unterwegs = new Set();

	/** @param {string} nummer */
	async function buche(nummer) {
		const nichtGebucht = `„${gescannteNummer(nummer)}“ ist nicht gebucht`;
		try {
			const erg = await bucheOhneAkte(nummer, `${nichtGebucht}: Server antwortet nicht`);
			// Eine späte Antwort nennte nach dem Abmelden neben der Anmeldemaske einen Namen.
			if (istAnderesKonto(konto, authStore.currentUser)) return;
			if ('fehler' in erg) lehneScanAb(erg.fehler);
			else zeige(erg.antwort, erg.abholfach, nummer);
		} catch (e) {
			lehneScanAb(`${nichtGebucht}: ${fehlertext(e)}`);
		} finally {
			unterwegs.delete(nummer);
		}
	}

	/** @param {any} antwort @param {import('../../stores/abholfach.svelte.js').ImAbholfach[]} abholfach @param {string} nummer */
	function zeige(antwort, abholfach, nummer) {
		const { type, book, geraet, student } = antwort;
		if (type === 'search_results') return lehneScanAb(satzZurUnbekanntenNummer(nummer));
		// Die Akte zu einem Ausweis und die Zubehörliste eines Geräts gibt es nur an der Ausleihe: Sie
		// bekommt den Scan (App.svelte wechselt dorthin).
		if (type === 'student' || type === 'geraet_check') {
			// Auch dort ohne Akte: Das Gerät ginge sonst an den Leser, der noch offen steht. Seine nicht
			// gebuchten Nummern gehen mit, wie bei „Akte schließen“.
			if (type === 'geraet_check') {
				omniboxStore.rueckmeldung.vergissNichtGebucht();
				omniboxStore.aktiverLeser = null;
				omniboxStore.offlineAusweis = '';
			}
			appState.triggerStudentScan = nummer;
			return;
		}
		spieleErfolgston();
		void nenneAbholfach(abholfach);
		const [text, typ] = meldungAusTeilen([
			{
				text: type === 'rueckgabe' ? rueckgabeSatz(book?.titel ?? geraet?.modellname, student) : '',
				typ: 'success'
			},
			...rueckkehrTeile(antwort),
			...hinweisAmBuch(antwort).map((h) => ({
				text: h.text,
				typ: /** @type {const} */ ('warning')
			}))
		]);
		if (text) snackbars.addToast(text, typ);
	}

	return /** @satisfies {object} */ ({
		/** @param {string} eingabe wie gescannt */
		scanne(eingabe) {
			const nummer = normalisiereScan(eingabe);
			if (unterwegs.has(nummer)) return;
			unterwegs.add(nummer);
			void reihe.reiheEin(nummer);
		},
		/** Der Scan traf ein offenes Fenster. Der Scanner piept trotzdem, und das Buch fehlte unbemerkt. */
		scanInsFenster() {
			const grund = 'Das Buch ist nicht gebucht: Erst das Fenster schließen, dann scannen';
			// „Ins Abholfach legen“ gibt den Fehlerton selbst, mehr nicht (ui/AbholfachDialog). Hinter
			// einer Rückfrage wartet es noch und bleibt still.
			if (abholfachStore.offen && !bestaetigungStore.anfrage) snackbars.addToast(grund, 'error');
			else lehneScanAb(grund);
		}
	});
}
