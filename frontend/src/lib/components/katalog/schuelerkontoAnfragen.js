import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { erzeugeBeispielkonto, istDemoZugang } from './beispielkonto.js';

/**
 * @typedef {{ id: string, titel: string, isbn?: string, cover_url?: string }} Buch
 * @typedef {{ id: string, titel_id: string, titel: string, isbn?: string, cover_url?: string,
 *   erstellt_am: string, status: string, bereitgestellt_bis?: string }} EigeneVormerkung
 * @typedef {import('../portal/AusleihListe.svelte').Ausleihe} Ausleihe
 * @typedef {{ name: string, klasse: string, vormerkungen: EigeneVormerkung[], ausleihen: Ausleihe[],
 *   demo?: boolean }} Schuelerkonto demo steht nur am Konto des erfundenen Kindes
 * @typedef {{ method?: string, daten?: object, buch?: Buch }} Anfrage buch ist beim Vormerken das ganze
 *   Buch: Zum Server geht nur seine Kennung, das Beispielkonto hat sonst keinen Titel
 */

const PFAD = '/api/public/schuelerkonto';

/** Weist den Demo-Zugang aus; ein Token des Servers sieht anders aus. */
const DEMO_TOKEN = 'demo';

/**
 * Die Anfragen einer geöffneten Seite an das Schülerkonto. Dem Demo-Zugang antwortet das erfundene
 * Konto, an den Server geht dann nichts; es gilt, solange die Seite steht.
 */
export function erzeugeAnfragen() {
	const beispielkonto = erzeugeBeispielkonto();

	return {
		/**
		 * Der Schüler weist sich mit seinem Token aus.
		 * @param {string} token @param {string} pfad @param {Anfrage} [anfrage]
		 */
		frage: (token, pfad, { method = 'GET', daten, buch } = {}) =>
			token === DEMO_TOKEN
				? beispielkonto.frage(pfad, method, buch)
				: apiFetch(PFAD + pfad, {
						method,
						headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
						body: daten && JSON.stringify(daten)
					}),

		/**
		 * Meldet einen Schüler an und liefert sein Token.
		 * @param {string} benutzername @param {string} passwort
		 */
		async holeToken(benutzername, passwort) {
			if (istDemoZugang(benutzername, passwort)) return DEMO_TOKEN;
			const res = await apiFetch(`${PFAD}/anmelden`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ benutzername, passwort }),
				// Wie die Anmeldung der Anwendung: Der Verzeichnisdienst darf 15 Sekunden brauchen.
				timeoutMs: 20000
			});
			if (!res.ok) throw new Error(await leseApiFehler(res));
			return (await res.json()).token;
		}
	};
}
