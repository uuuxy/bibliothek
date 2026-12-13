// Die Nutzlast der Leser-Maske: was „Speichern“ an den Server schickt, beim Ändern einer Akte
// (PATCH, nur das Geänderte) und beim Anlegen eines Lesers (POST).
import { istKollegium, artMitKonto, artMitLDAPKennung } from '../leser/leserArt.js';

/**
 * Klasse, Abgangsjahr, LUSD-ID, Anschrift und Eltern-E-Mail gehören dem Schüler, die Schul-Adresse dem
 * Kollegium: Die Felder der anderen Seite gehen nicht mit; auch ein leeres käme als 400 zurück.
 * @param {any} daten Werte der Maske
 * @param {any} leser der geladene Leser
 * @param {boolean} hatKonto
 * @returns {Record<string, unknown>}
 */
function schulfelder(daten, leser, hatKonto) {
	const ausweis = { barcode_id: daten.barcode_id };
	if (istKollegium({ art: daten.art })) {
		// Ohne Zugang zur Art und ohne Konto fehlt das Feld: Eine davor getippte Adresse geht
		// nicht mit, ebenso eine LDAP-Kennung, wo die Art keine bekommt.
		/** @type {Record<string, unknown>} */
		const felder = { ...ausweis, email: artMitKonto(daten.art) || hatKonto ? daten.email : '' };
		// Die LDAP-Kennung geht nur beim Anlegen mit (ohne geladenen Leser); in der Akte ist sie
		// Anzeige, geändert wird sie in der Benutzerverwaltung.
		if (!leser) felder.ldap_kennung = artMitLDAPKennung(daten.art) ? daten.ldap_kennung : '';
		return felder;
	}
	// Das Abgangsjahr geht nicht mit, wenn die Klasse wechselt und niemand es angefasst
	// hat: Dann leitet der Server es aus der neuen Klasse ab (repository.AbgaengerJahr).
	const geladenesJahr = leser?.abgaenger_jahr ? String(leser.abgaenger_jahr) : '';
	const jahrAngefasst = daten.abgaenger_jahr !== geladenesJahr;
	const klasseGeaendert = daten.klasse !== (leser?.klasse || '');

	/** @type {Record<string, unknown>} */
	const felder = { ...ausweis, lusd_id: daten.lusd_id, klasse: daten.klasse };
	for (const feld of ['strasse', 'hausnummer', 'plz', 'ort', 'eltern_email'])
		felder[feld] = daten[feld];
	if (!(klasseGeaendert && !jahrAngefasst)) {
		felder.abgaenger_jahr = daten.abgaenger_jahr ? Number.parseInt(daten.abgaenger_jahr, 10) : null;
	}
	return felder;
}

/**
 * Die Maske in der Form, in der sie an den Server geht. Geräumte Felder sind leere Strings:
 * JSON-null hieße dort „nicht mitgeschickt", und Löschen wäre nicht möglich. Nur das
 * Geburtsdatum eines Schülers geht leer als null hinaus: Es ist der Schlüssel des LUSD-Abgleichs,
 * und der Server lässt es sich nicht leeren; das eines Kollegen lässt sich löschen.
 * @param {any} daten
 * @param {any} leser
 * @param {boolean} hatKonto
 * @returns {Record<string, unknown>}
 */
export function nutzlast(daten, leser, hatKonto) {
	return {
		vorname: daten.vorname,
		nachname: daten.nachname,
		art: daten.art,
		geburtsdatum: daten.geburtsdatum || (istKollegium({ art: daten.art }) ? '' : null),
		telefon: daten.telefon,
		bemerkung: daten.bemerkung,
		...schulfelder(daten, leser, hatKonto)
	};
}

// Felder, die erst nach dem Anlegen gehen (das Abgangsjahr leitet der Server aus der Klasse ab, die
// LUSD-ID ist nachtragbar), und Felder, die leer bleiben dürfen und dann nicht mitgehen.
const NACH_DEM_ANLEGEN = new Set(['lusd_id', 'abgaenger_jahr']);
const LEER_WEGLASSEN = new Set([
	'strasse',
	'hausnummer',
	'plz',
	'ort',
	'eltern_email',
	'telefon',
	'bemerkung',
	'ldap_kennung'
]);

/**
 * Die Maske eines neuen Lesers in der Form der Anlage (POST /api/schueler): dieselbe Nutzlast
 * wie beim Speichern der Akte, damit für die Felder der anderen Seite dieselbe Regel gilt. Ohne
 * LUSD-ID und Abgangsjahr; ein leeres Kontaktfeld geht nicht mit.
 * @param {any} daten
 * @returns {Record<string, unknown>}
 */
export function anlageNutzlast(daten) {
	return Object.fromEntries(
		Object.entries(nutzlast(daten, null, false)).filter(
			([feld, wert]) => !NACH_DEM_ANLEGEN.has(feld) && !(LEER_WEGLASSEN.has(feld) && wert === '')
		)
	);
}
