import { apiFetch, leseApiFehlerMitDaten } from '../../apiFetch.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { benutzerNutzlast } from './benutzerFormular.js';

/**
 * Schickt das Formular eines Kontos an den Server. Lehnt er eine Angabe ab, nennt er ihr Feld
 * (apierrors.AntworteFeldFehler), und die Meldung gehört an dieses Feld. Alles andere, auch ein
 * fehlendes Netz, ist allgemein: `feld` ist dann leer.
 * @param {any} formular
 * @param {boolean} istAenderung
 * @returns {Promise<{ ok: true } | { ok: false, feld: string, meldung: string }>}
 */
export async function sendeKonto(formular, istAenderung) {
	try {
		const res = await apiFetch(istAenderung ? `/api/benutzer/${formular.id}` : '/api/benutzer', {
			method: istAenderung ? 'PUT' : 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(benutzerNutzlast(formular))
		});
		if (res.ok) return { ok: true };
		const { meldung, daten } = await leseApiFehlerMitDaten(res);
		return { ok: false, feld: typeof daten?.feld === 'string' ? daten.feld : '', meldung };
	} catch (err) {
		return { ok: false, feld: '', meldung: fehlertext(err) };
	}
}

/**
 * Die Meldung nach dem Speichern. Ein Formular mit Kennung war ein bestehendes Konto
 * (benutzerNutzlast).
 * @param {any} gesendet
 */
export function meldungNachSpeichern(gesendet) {
	return gesendet.id ? 'Benutzer erfolgreich aktualisiert' : 'Benutzer erfolgreich angelegt';
}

/**
 * Der Satz zu einer Antwort, deren Formular schon zu ist oder ein anderes Konto zeigt: Er nennt
 * das Konto, um das es geht.
 * @param {any} gesendet
 * @param {string} meldung
 */
export function meldungZumKonto(gesendet, meldung) {
	const name = `${gesendet.vorname ?? ''} ${gesendet.nachname ?? ''}`.trim();
	return name ? `${name}: ${meldung}` : meldung;
}
