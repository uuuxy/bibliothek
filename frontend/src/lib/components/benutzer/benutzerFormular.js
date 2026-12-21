/**
 * Formular der Benutzerverwaltung: leeres Formular, Übernahme eines Kontos, Nutzlast an den
 * Server. Eigene Datei, weil Konten.svelte an der Größen-Ratsche steht und die Abbildung
 * ohne Browser testbar sein soll.
 *
 * Kein Feld „Personenart" mehr (Migration 125): Wer jemand ist, steht an seiner Leserzeile;
 * das Konto sagt nur noch, was er darf. Die Ausweisnummer bleibt hier — sie wird in die
 * Leserzeile geschrieben, bis die Leserdatei sie übernimmt.
 *
 * Kein Passwortfeld: Das Passwort prüft der Mailserver der Schule (IMAP) oder der
 * Verzeichnisdienst (LDAP), es gibt keine lokale Passwortspalte. Welcher, sagt
 * `anmeldeverfahren`; ein LDAP-Konto trägt dazu seine `ldap_kennung`.
 */

import { nurGeaendertes } from '../../utils/geaendert.js';
import { mitVereinheitlichterNummer } from '../../utils/scanEinordnen.js';
import { ROLLEN_AUSWAHL, istAdmin } from './benutzerRollen.js';

// Dazu, welcher Server das Passwort prüft. Die LDAP-Kennung öffnet das Konto wie die E-Mail;
// ohne sie findet der Verzeichnisdienst den Eintrag nicht.
const ANMELDEVERFAHREN = [
	{ value: 'imap', label: 'Mailserver der Schule (IMAP)' },
	{ value: 'ldap', label: 'Verzeichnisdienst (LDAP)' }
];
/** Die beiden Auswahlfelder des Formulars; `id` ist ihr Schlüssel im Formular. */
export const AUSWAHLEN = [
	{ id: 'rolle', label: 'Benutzer-Rolle', options: ROLLEN_AUSWAHL },
	{ id: 'anmeldeverfahren', label: 'Anmeldung über', options: ANMELDEVERFAHREN }
];

/**
 * Die Einträge eines Auswahlfelds für diesen Bearbeiter. Die Rolle Administrator vergibt nur ein
 * Administrator (internal/api/benutzer/admin_schutz.go); sonst steht sie abgeschaltet da, nicht
 * entfernt (M3 Menus: „it should appear disabled rather than be removed“).
 * @param {(typeof AUSWAHLEN)[number]} auswahl
 * @param {any} bearbeiter das angemeldete Konto
 */
export function angeboten(auswahl, bearbeiter) {
	if (auswahl.id !== 'rolle' || istAdmin(bearbeiter)) return auswahl.options;
	return auswahl.options.map((o) =>
		o.value === 'admin' ? { ...o, disabled: true, zusatz: 'vergibt nur ein Administrator' } : o
	);
}

/**
 * „Zuständig für“: aus welchen Bereichen ein Konto Klassensatz-Reservierungen und Meldungen
 * sieht, in der Reihenfolge des Servers (repository.Bereiche). Ab Werk alle.
 */
export const BEREICHE = [
	{ wert: 'buecherei', name: 'Bibliotheksbücher' },
	{ wert: 'lernmittel', name: 'Lernmittel bis Jahrgang 10' },
	{ wert: 'oberstufe', name: 'Lernmittel der Oberstufe' }
];
const ALLE_BEREICHE = BEREICHE.map((b) => b.wert);

export function leeresBenutzerFormular() {
	return {
		id: '',
		barcode_id: '',
		vorname: '',
		nachname: '',
		email: '',
		rolle: 'mitarbeiter',
		aktiv: true,
		anmeldeverfahren: 'imap',
		ldap_kennung: '',
		zustaendig: [...ALLE_BEREICHE]
	};
}

/**
 * Die Maske eines vorhandenen Kontos. `geladen` hält den Stand vom Öffnen fest; daran erkennt
 * das Speichern, was geändert wurde.
 * @param {any} user
 */
export function benutzerFormularAus(user) {
	const felder = {
		barcode_id: user.barcode_id || '',
		vorname: user.vorname,
		nachname: user.nachname,
		email: user.email,
		rolle: user.rolle,
		aktiv: user.aktiv,
		anmeldeverfahren: user.anmeldeverfahren || 'imap',
		ldap_kennung: user.ldap_kennung || '',
		zustaendig: [...(user.zustaendig ?? ALLE_BEREICHE)]
	};
	return { id: user.id, ...felder, geladen: { ...felder } };
}

/**
 * Was an den Server geht: beim neuen Konto alle Felder, beim vorhandenen nur die seit dem
 * Öffnen geänderten. Der Server schreibt nur, was der Rumpf nennt; was ein anderer Platz
 * inzwischen an den übrigen Feldern gespeichert hat, bleibt stehen.
 * @param {any} form
 * @returns {Record<string, any>}
 * @throws {Error} wenn einem vorhandenen Konto der Stand vom Öffnen fehlt
 */
export function benutzerNutzlast(form) {
	/** @type {Record<string, any>} */
	const felder = {
		barcode_id: form.barcode_id,
		vorname: form.vorname,
		nachname: form.nachname,
		email: form.email,
		rolle: form.rolle,
		aktiv: form.aktiv,
		anmeldeverfahren: form.anmeldeverfahren,
		// Ein IMAP-Konto hat keine Kennung; ein Rest aus dem Feld ginge sonst mit.
		ldap_kennung: form.anmeldeverfahren === 'ldap' ? form.ldap_kennung : '',
		zustaendig: form.zustaendig
	};
	if (!form.id) return mitVereinheitlichterNummer(felder);
	if (!form.geladen) {
		throw new Error(
			'Der Stand vom Öffnen des Kontos fehlt. Nichts gespeichert: bitte das Konto neu öffnen.'
		);
	}
	// Erst vergleichen, dann vereinheitlichen: Eine unberührte Nummer geht so nicht mit.
	const geaendert = nurGeaendertes(form.geladen, felder);
	// Verfahren und Kennung gehen zusammen: Eine Kennung allein lehnt der Server ab, denn ob das
	// Konto LDAP ist, wüsste er sonst nicht.
	if ('anmeldeverfahren' in geaendert || 'ldap_kennung' in geaendert) {
		geaendert.anmeldeverfahren = felder.anmeldeverfahren;
		geaendert.ldap_kennung = felder.ldap_kennung;
	}
	return mitVereinheitlichterNummer(geaendert);
}
