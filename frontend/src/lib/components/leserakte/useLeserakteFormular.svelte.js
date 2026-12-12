import { apiClient, leseApiFehler } from '../../apiFetch.js';
import { nutzlast } from './leserNutzlast.js';
import { fehlertext } from '../../utils/fehlertext.js';
import { nurGeaendertes } from '../../utils/geaendert.js';
import { mitVereinheitlichterNummer } from '../../utils/scanEinordnen.js';

// Die leere Maske: Anfang eines neuen Lesers und Maßstab, ob an ihm schon etwas eingetragen ist.
const LEER = Object.freeze({
	vorname: '',
	nachname: '',
	art: 'schueler',
	geburtsdatum: '',
	lusd_id: '',
	klasse: '',
	barcode_id: '',
	abgaenger_jahr: '',
	strasse: '',
	hausnummer: '',
	plz: '',
	ort: '',
	eltern_email: '',
	telefon: '',
	bemerkung: '',
	// Die Schul-Adresse (benutzer.email): Sie steht am Konto, und die Akte zeigt sie, weil die
	// Anmeldung die Person an ihr erkennt (wo ein Zugang zur Art gehört).
	email: '',
	// Die LDAP-Kennung am Konto: beim Anlegen eingebbar, in der Akte Anzeige.
	ldap_kennung: ''
});

/**
 * Custom hook to manage the state and submission of the student edit form.
 *
 * `getStudent` ist bewusst ein GETTER und kein Wert. Vorher stand hier
 * `{ student, … }`: Das Destrukturieren nimmt einen Schnappschuss des Props, und der
 * Hook arbeitete danach dauerhaft mit dem Schüler, der beim Aufbau der Komponente
 * gerade aktuell war. Zwei Folgen, beide still:
 *
 *   1. `uebernimmLeser()` füllte das Formular erneut mit den ALTEN Daten, wenn der Aufrufer
 *      dieselbe Komponente mit einem anderen Schüler weiterverwendete.
 *   2. `save()` schickte das PATCH an `/api/schueler/<alte-id>` — die Eingaben landeten
 *      am falschen Datensatz, mit Erfolgsmeldung.
 *
 * Der Svelte-Compiler warnte darauf hin ("This reference only captures the initial
 * value of `student`"). Über einen Getter liest der Hook bei jedem Zugriff den
 * aktuellen Wert, und ein `$effect`, der `uebernimmLeser()` aufruft, verfolgt das Prop
 * dadurch auch richtig.
 *
 * @param {Object} props
 * @param {() => any} props.getStudent - Liefert den aktuell bearbeiteten Schüler
 * @param {(id: string) => void} props.onSave - Nach dem Speichern, mit der Kennung des Lesers
 * @param {(msg: string, type: 'success' | 'error') => void} props.showSnackbar - Callback to show notifications
 * @returns {{ eingaben: any, speichert: boolean, kontoVorhanden: boolean, uebernimmLeser: () => void, speichere: () => Promise<void>, hatUngespeichertes: () => boolean }}
 */
export function useLeserakteFormular({ getStudent, onSave, showSnackbar }) {
	let speichert = $state(false);

	let eingaben = $state({ ...LEER });

	// Ob zu dieser Leserzeile bereits ein Konto besteht. Es ist nicht dasselbe wie „das
	// Feld ist ausgefüllt": Nachgetragen wird nur in eine LEERE Adresse, danach ist das
	// Feld eine Anzeige (geändert wird in der Benutzerverwaltung, internal/api/leser/leser_schul_email.go).
	let kontoVorhanden = $state(false);

	// Die Nutzlast, wie die Maske sie direkt nach dem Füllen schickte. Das Speichern schickt
	// nur, was davon abweicht.
	/** @type {Record<string, unknown>} */
	let geladen = {};

	/**
	 * Syncs the form data with the provided student object.
	 * Call this in an $effect when the student prop changes.
	 */
	function uebernimmLeser() {
		const leser = getStudent();
		if (!leser) {
			// Ein neuer Leser: Ungespeichert ist, was von der leeren Maske abweicht.
			geladen = nutzlast(LEER, null, false);
			return;
		}
		// Erst ein schlichtes Objekt: Der Aufrufer ruft uebernimmLeser in einem $effect, und wer dort
		// eingaben läse, füllte die Maske bei jedem Tastendruck neu.
		const werte = {
			vorname: leser.vorname || '',
			nachname: leser.nachname || '',
			// Eine Zeile ohne Art ist ein Schüler, wie in der Spalte und in leserArtText().
			art: leser.art || 'schueler',
			geburtsdatum: leser.geburtsdatum ? leser.geburtsdatum.slice(0, 10) : '',
			lusd_id: leser.lusd_id || '',
			klasse: leser.klasse || '',
			barcode_id: leser.barcode_id || '',
			// Die Abfrage liefert für eine leere Spalte die 0, und "0" wäre ein wahrer String.
			abgaenger_jahr: leser.abgaenger_jahr ? String(leser.abgaenger_jahr) : '',
			strasse: leser.strasse || '',
			hausnummer: leser.hausnummer || '',
			plz: leser.plz || '',
			ort: leser.ort || '',
			eltern_email: leser.eltern_email || '',
			telefon: leser.telefon || '',
			bemerkung: leser.bemerkung || '',
			email: leser.email || '',
			ldap_kennung: leser.ldap_kennung || ''
		};
		Object.assign(eingaben, werte);
		kontoVorhanden = !!leser.email;
		geladen = nutzlast(werte, leser, !!leser.email);
	}

	// Was „Speichern" schicken würde. Die Rückfrage vor dem Verwerfen fragt dasselbe.
	const geaendert = () => nurGeaendertes(geladen, nutzlast(eingaben, getStudent(), kontoVorhanden));

	/**
	 * Speichert die Felder, die seit dem Laden der Akte geändert wurden. Der Server schreibt
	 * jedes Feld, das der Rumpf nennt: Mit allen Feldern schriebe die Maske zurück, was ein
	 * anderer Platz, der LUSD-Import oder die Versetzung inzwischen geändert hat.
	 */
	async function speichere() {
		const leser = getStudent();
		if (!leser?.id) {
			showSnackbar('Kein Schüler ausgewählt', 'error');
			return;
		}
		const payload = mitVereinheitlichterNummer(geaendert());
		// Ohne Änderung gibt es nichts zu schicken; der Server wiese den leeren Rumpf ab.
		if (Object.keys(payload).length === 0) {
			showSnackbar('Änderungen gespeichert', 'success');
			onSave(leser.id);
			return;
		}
		speichert = true;
		try {
			const res = await apiClient.patch(`/api/schueler/${leser.id}`, payload);
			if (!res.ok) throw new Error(await leseApiFehler(res, 'Speichern fehlgeschlagen'));
			showSnackbar('Änderungen gespeichert', 'success');
			onSave(leser.id);
		} catch (e) {
			showSnackbar(fehlertext(e), 'error');
		} finally {
			speichert = false;
		}
	}

	return /** @satisfies {object} */ ({
		get eingaben() {
			return eingaben;
		},
		get kontoVorhanden() {
			return kontoVorhanden;
		},
		get speichert() {
			return speichert;
		},
		uebernimmLeser,
		speichere,
		hatUngespeichertes: () => Object.keys(geaendert()).length > 0
	});
}
