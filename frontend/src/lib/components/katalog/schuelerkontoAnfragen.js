import { apiFetch, leseApiFehler } from '../../apiFetch.js';

const PFAD = '/api/public/schuelerkonto';

/**
 * Eine Anfrage an das Schülerkonto; der Schüler weist sich mit seinem Token aus.
 * @param {string} token @param {string} pfad @param {{ method?: string, daten?: object }} [anfrage]
 */
export const frageSchuelerkonto = (token, pfad, { method = 'GET', daten } = {}) =>
	apiFetch(PFAD + pfad, {
		method,
		headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
		body: daten && JSON.stringify(daten)
	});

/** Meldet einen Schüler an und liefert sein Token. @param {string} benutzername @param {string} passwort */
export async function holeToken(benutzername, passwort) {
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
