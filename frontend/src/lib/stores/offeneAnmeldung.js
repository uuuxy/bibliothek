// Die Sperre nach Inaktivität auf den öffentlichen Seiten (Katalog, Monitor, Bestellseite).
//
// Im selben Browser kann eine Anmeldung des Personals offen sein, etwa wenn jemand am Rechner für alle
// kurz gearbeitet hat und in den Katalog zurückgekehrt ist. Die öffentliche Seite zeigt davon nichts,
// und wer dort sucht, hält die Sperre nicht auf (App.svelte). Die Frist läuft hier trotzdem weiter, denn
// das Fenster mit der Uhr der Anwendung (leerlaufSperre.svelte.js) gibt es nicht mehr: Sonst führte der
// Server die Anmeldung bis zu zehn Stunden lang als offen.

import { apiFetch } from '../apiFetch.js';
import { fristVorbei, leseAktivitaet, meldeSperre } from './fensterSignale.js';
import { sperreBisZumServer } from './sperreAmServer.js';

const ABSTAND_MS = 60_000;

/** Sieht jede Minute nach, ob die offene Anmeldung zu sperren ist, solange die Seite steht. */
export function bewacheOffeneAnmeldung() {
	/** Die Bedienung, nach der nichts mehr offen ist; erst mit der nächsten gibt es wieder etwas zu tun. */
	let erledigt = 0;

	async function siehNach() {
		const zuletzt = leseAktivitaet();
		if (zuletzt !== erledigt && (await sperreWennFaellig())) erledigt = zuletzt;
		// Kein setInterval: Die Minute zählt ab der Antwort, zwei Anläufe überholen sich nicht.
		setTimeout(siehNach, ABSTAND_MS);
	}
	siehNach();
}

/** @returns {Promise<boolean>} ob nichts mehr offen ist, was sich sperren ließe */
async function sperreWennFaellig() {
	try {
		const res = await apiFetch('/api/einstellungen/sitzung');
		// Niemand ist angemeldet, oder der Server hat schon gesperrt.
		if (res.status === 401 || res.status === 423) return true;
		if (!res.ok) return false;
		const { sperre_minuten: minuten } = await res.json();
		if (!minuten) return true;
		// Vor jedem Anlauf neu gelesen: In einem anderen Fenster kann eben jemand weitergearbeitet haben.
		const ergebnis = await sperreBisZumServer(() => fristVorbei(minuten));
		if (ergebnis === 'gesperrt') meldeSperre(true);
		return ergebnis !== 'unerreicht';
	} catch {
		return false;
	}
}
