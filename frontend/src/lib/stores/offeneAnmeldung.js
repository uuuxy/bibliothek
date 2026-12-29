// Die Sperre nach Inaktivität auf den öffentlichen Seiten (Katalog, Monitor, Bestellseite).
//
// Im selben Browser kann eine Anmeldung des Personals offen sein, etwa wenn jemand am Rechner für alle
// kurz gearbeitet hat und in den Katalog zurückgekehrt ist. Die öffentliche Seite zeigt davon nichts,
// und wer dort sucht, hält die Sperre nicht auf (App.svelte). Die Frist läuft hier trotzdem weiter, denn
// das Fenster mit der Uhr der Anwendung (leerlaufSperre.svelte.js) gibt es nicht mehr: Sonst öffnete
// „Zurück“ sie bis zu zehn Stunden lang ohne Passwort.

import { apiFetch } from '../apiFetch.js';
import { leseAktivitaet, meldeSperre } from './fensterSignale.js';
import { sperreBisZumServer } from './sperreAmServer.js';

const ABSTAND_MS = 60_000;

/** Sieht jede Minute nach, ob die offene Anmeldung zu sperren ist, solange die Seite steht. */
export async function bewacheOffeneAnmeldung() {
	/** Die Bedienung, nach der nichts mehr offen ist; erst mit der nächsten gibt es wieder etwas zu tun. */
	let erledigt = 0;
	for (;;) {
		const zuletzt = leseAktivitaet();
		if (zuletzt !== erledigt && (await sperreWennFaellig())) erledigt = zuletzt;
		await new Promise((weiter) => setTimeout(weiter, ABSTAND_MS));
	}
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
		const faellig = () => Date.now() - leseAktivitaet() >= minuten * 60_000;
		const ergebnis = await sperreBisZumServer(faellig);
		if (ergebnis === 'gesperrt') meldeSperre(true);
		return ergebnis !== 'unerreicht';
	} catch {
		return false;
	}
}
