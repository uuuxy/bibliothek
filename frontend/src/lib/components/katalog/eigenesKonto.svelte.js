import { SvelteSet } from 'svelte/reactivity';
import { leseApiFehler } from '../../apiFetch.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { verlaengereAusleihe } from '../../utils/ausleiheVerlaengern.js';
import { loescheVormerkung } from '../../utils/vormerkungLoeschen.js';
import { frageSchuelerkonto, holeToken } from './schuelerkontoAnfragen.js';

/** Ohne Bedienung ist danach abgemeldet: Der Katalog steht auch an Rechnern, die viele benutzen. */
export const ABMELDEN_NACH_MS = 5 * 60 * 1000;

/**
 * Das Schülerkonto im Katalog: anmelden, die eigenen Ausleihen und Vormerkungen sehen, verlängern,
 * vormerken, eine Vormerkung löschen. Das Token steht nur im Speicher dieser Seite; wer sie neu lädt
 * oder schließt, ist abgemeldet.
 *
 * @typedef {{ id: string, titel_id: string, titel: string, isbn?: string, cover_url?: string,
 *   erstellt_am: string, status: string, bereitgestellt_bis?: string }} EigeneVormerkung
 * @typedef {import('../portal/AusleihListe.svelte').Ausleihe} Ausleihe
 * @typedef {{ name: string, klasse: string, vormerkungen: EigeneVormerkung[], ausleihen: Ausleihe[] }} Schuelerkonto
 * @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string }} Buch
 */
export function erzeugeEigenesKonto() {
	let token = '';
	/** @type {Schuelerkonto | null} */
	let konto = $state.raw(null);
	let laeuft = $state(false);
	let fehler = $state('');
	/** Die Bücher, die gerade vorgemerkt werden: je Buch, denn der Klick auf das nächste gilt schon. */
	const merktVor = new SvelteSet();
	/** Ob „Deine Ausleihen“ offen ist, angemeldet oder nicht. */
	let offen = $state(false);
	/** Das Buch, für das sich jemand erst anmeldet. @type {Buch | null} */
	let vorhaben = $state.raw(null);
	/** Zählt jede Anmeldung und jedes Verlassen: Eine Antwort von davor gilt dem Nächsten nicht. */
	let besuch = 0;
	/** Zählt die Abrufe des Kontos: Es gilt der jüngste, auch wenn der davor später antwortet. */
	let abruf = 0;

	function abmelden() {
		token = '';
		konto = null;
		fehler = '';
		vorhaben = null;
		merktVor.clear();
		// Eine offene Rückfrage („Vormerkung löschen?“) stünde sonst vor dem Nächsten.
		bestaetigungStore.antworten(false);
	}

	/** Auch die offene Anmeldung geht zu: Was dort steht, gilt dem Nächsten am Rechner nicht. */
	function beende() {
		besuch++;
		abmelden();
		offen = false;
		laeuft = false;
		// „Vorgemerkt für …“ nennt den Namen.
		for (const { id } of snackbars.toasts) snackbars.removeToast(id);
	}

	/** @param {string} pfad @param {{ method?: string, daten?: object }} [anfrage] */
	async function rufe(pfad, anfrage) {
		const gesendet = token;
		const res = await frageSchuelerkonto(gesendet, pfad, anfrage);
		if (res.status === 401 && token === gesendet) {
			abmelden();
			fehler = 'Du bist abgemeldet. Melde dich bitte neu an.';
		}
		return res;
	}

	/** Holt Ausleihen und Vormerkungen; eine Antwort nach dem Abmelden gilt nicht mehr. */
	async function lade() {
		const gesendet = token;
		const meiner = ++abruf;
		const res = await rufe('');
		if (!res.ok) throw new Error(await leseApiFehler(res));
		const neu = await res.json();
		if (token === gesendet && meiner === abruf) konto = neu;
	}

	/** @param {string} benutzername @param {string} passwort */
	async function anmelden(benutzername, passwort) {
		const meiner = ++besuch;
		laeuft = true;
		fehler = '';
		try {
			const neues = await holeToken(benutzername, passwort);
			if (meiner !== besuch) return;
			token = neues;
			await lade();
			if (meiner !== besuch) return;
		} catch (e) {
			if (meiner !== besuch) return;
			token = '';
			fehler = fehlertext(e);
		} finally {
			if (meiner === besuch) laeuft = false;
		}
		if (konto && vorhaben) await merkeVor(vorhaben);
	}

	/** @param {Buch} buch */
	function verlangeAnmeldung(buch) {
		vorhaben = buch;
		offen = true;
	}

	/** Merkt das Buch vor; wer nicht angemeldet ist, meldet sich erst an. @param {Buch} buch */
	async function merkeVor(buch) {
		if (!konto) return verlangeAnmeldung(buch);
		vorhaben = null;
		if (merktVor.has(buch.id)) return;
		merktVor.add(buch.id);
		const meiner = besuch;
		const gegangen = () => meiner !== besuch;
		const { name } = konto;
		try {
			const res = await rufe('/vormerkungen', { method: 'POST', daten: { titel_id: buch.id } });
			const grund = res.ok ? '' : await leseApiFehler(res);
			if (gegangen()) return;
			if (res.status === 401) {
				// Abgelaufen, nicht abgemeldet: Nach der neuen Anmeldung geht es mit dem Buch weiter.
				if (fehler) verlangeAnmeldung(buch);
				return;
			}
			if (!res.ok) throw new Error(grund);
			// Mit Namen: Am Rechner für alle steht vielleicht noch das Kind davor angemeldet.
			melde(`Vorgemerkt für ${name}`, 'success');
			if (konto) {
				await lade().catch(() => {
					if (gegangen()) return;
					melde('Vorgemerkt, die Liste konnte nicht neu geladen werden', 'warning');
				});
			}
		} catch (e) {
			if (!gegangen()) melde(fehlertext(e), 'error');
		} finally {
			if (!gegangen()) merktVor.delete(buch.id);
		}
	}

	/** Verlängert eine Ausleihe; ihre Zeile bleibt am Platz. @param {Ausleihe} a */
	async function verlaengere({ ausleihe_id: id, rueckgabe_frist = '' }) {
		const gesendet = token;
		const neu = await verlaengereAusleihe(id, rueckgabe_frist, (daten) =>
			rufe(`/ausleihen/${id}/verlaengern`, { method: 'POST', daten })
		);
		if (!neu || !konto || token !== gesendet) return;
		// Abgelehnt: Seit dem Laden hat sich etwas geändert, etwa wartet jetzt jemand auf das Buch.
		if (!neu.ausleihe_id) return lade().catch(() => {});
		konto = { ...konto, ausleihen: konto.ausleihen.map((a) => (a.ausleihe_id === id ? neu : a)) };
	}

	/** @param {EigeneVormerkung} v */
	async function loesche(v) {
		const gesendet = token;
		const sende = () => rufe(`/vormerkungen/${v.id}`, { method: 'DELETE' });
		if (!(await loescheVormerkung(v, sende)) || !konto || token !== gesendet) return;
		konto = { ...konto, vormerkungen: konto.vormerkungen.filter((x) => x.id !== v.id) };
	}

	return /** @satisfies {object} */ ({
		/** Angemeldet ist, wer hier steht. */
		get konto() {
			return konto;
		},
		get laeuft() {
			return laeuft;
		},
		get fehler() {
			return fehler;
		},
		/** Die Kennungen der Bücher, die gerade vorgemerkt werden. */
		get merktVor() {
			return merktVor;
		},
		/** Das Buch, das nach der Anmeldung vorgemerkt wird. */
		get vorhaben() {
			return vorhaben;
		},
		get offen() {
			return offen;
		},
		/** Wer die Anmeldung verlässt, bricht sie ab: Ihre späte Antwort gälte dem Nächsten. @param {boolean} ja */
		zeige(ja) {
			if (laeuft && !ja) return beende();
			offen = ja;
			vorhaben = null;
			fehler = '';
		},
		anmelden,
		abmelden,
		beende,
		merkeVor,
		verlaengere,
		loesche
	});
}
