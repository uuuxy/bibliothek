import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { loescheVormerkung } from '../../utils/vormerkungLoeschen.js';

/** Ohne Bedienung ist danach abgemeldet: Der Katalog steht auch an Rechnern, die viele benutzen. */
export const ABMELDEN_NACH_MS = 5 * 60 * 1000;

const PFAD = '/api/public/schuelerkonto';

/**
 * Das Schülerkonto im Katalog: anmelden, die eigenen Ausleihen und Vormerkungen sehen, vormerken,
 * eine Vormerkung löschen. Das Token steht nur im Speicher dieser Seite; wer sie neu lädt oder
 * schließt, ist abgemeldet.
 *
 * @typedef {{ id: string, titel_id: string, titel: string, isbn?: string, cover_url?: string,
 *   erstellt_am: string, status: string, bereitgestellt_bis?: string }} EigeneVormerkung
 * @typedef {{ name: string, klasse: string, vormerkungen: EigeneVormerkung[],
 *   ausleihen: import('../portal/AusleihListe.svelte').Ausleihe[] }} Schuelerkonto
 * @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string }} Buch
 */
export function erzeugeEigenesKonto() {
	let token = '';
	/** @type {Schuelerkonto | null} */
	let konto = $state.raw(null);
	let laeuft = $state(false);
	let fehler = $state('');
	let merktVor = $state('');
	/** Das Buch, für das sich jemand erst anmeldet. @type {Buch | null} */
	let vorhaben = null;

	function abmelden() {
		token = '';
		konto = null;
		fehler = '';
		vorhaben = null;
	}

	/** @param {string} pfad @param {string} [method] @param {object} [daten] */
	async function rufe(pfad, method = 'GET', daten) {
		const gesendet = token;
		const res = await apiFetch(PFAD + pfad, {
			method,
			headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${gesendet}` },
			body: daten && JSON.stringify(daten)
		});
		if (res.status === 401 && token === gesendet) {
			abmelden();
			fehler = 'Du bist abgemeldet. Melde dich bitte neu an.';
		}
		return res;
	}

	/** Holt Ausleihen und Vormerkungen; eine Antwort nach dem Abmelden gilt nicht mehr. */
	async function lade() {
		const gesendet = token;
		const res = await rufe('');
		if (!res.ok) throw new Error(await leseApiFehler(res));
		const neu = await res.json();
		if (token === gesendet) konto = neu;
	}

	/** @param {string} benutzername @param {string} passwort */
	async function anmelden(benutzername, passwort) {
		laeuft = true;
		fehler = '';
		try {
			const res = await apiFetch(`${PFAD}/anmelden`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ benutzername, passwort }),
				// Wie die Anmeldung der Anwendung: Der Verzeichnisdienst darf 15 Sekunden brauchen.
				timeoutMs: 20000
			});
			if (!res.ok) throw new Error(await leseApiFehler(res));
			token = (await res.json()).token;
			await lade();
		} catch (e) {
			token = '';
			fehler = fehlertext(e);
		} finally {
			laeuft = false;
		}
		if (konto && vorhaben) await merkeVor(vorhaben);
	}

	/** Merkt das Buch vor; wer nicht angemeldet ist, meldet sich erst an. @param {Buch} buch */
	async function merkeVor(buch) {
		vorhaben = konto ? null : buch;
		if (!konto || merktVor) return;
		merktVor = buch.id;
		try {
			const res = await rufe('/vormerkungen', 'POST', { titel_id: buch.id });
			if (res.status === 401) {
				vorhaben = buch;
				return;
			}
			if (!res.ok) throw new Error(await leseApiFehler(res));
			melde('Erfolgreich vorgemerkt', 'success');
			await lade().catch(() =>
				melde('Vorgemerkt, die Liste konnte nicht neu geladen werden', 'warning')
			);
		} catch (e) {
			melde(fehlertext(e), 'error');
		} finally {
			merktVor = '';
		}
	}

	/** @param {EigeneVormerkung} v */
	async function loesche(v) {
		const gesendet = token;
		const geloescht = await loescheVormerkung(v, () => rufe(`/vormerkungen/${v.id}`, 'DELETE'));
		if (!geloescht || !konto || token !== gesendet) return;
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
		/** Die Kennung des Buchs, das gerade vorgemerkt wird. */
		get merktVor() {
			return merktVor;
		},
		anmelden,
		abmelden,
		merkeVor,
		loesche,
		/** Wer die Anmeldung wieder verlässt, will das Buch nicht mehr vormerken. */
		vergissVorhaben() {
			vorhaben = null;
		}
	});
}
