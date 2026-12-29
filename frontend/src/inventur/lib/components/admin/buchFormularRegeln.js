import { anzahlText } from '../../../../lib/utils/format.js';

/**
 * Der Wert für „bis", wenn sich „von" ändert: „bis" geht mit, solange es leer ist oder dieselbe
 * Zahl zeigt wie „von" vor der Änderung. Die meisten Schulbücher gelten für ein Jahr; wer 7
 * tippt, hat 7 bis 7. Ein eigener Wert in „bis" bleibt stehen.
 * @param {number|string|null|undefined} vonVorher
 * @param {number|string|null|undefined} vonNeu
 * @param {number|string|null|undefined} bis
 * @returns {number|string|null|undefined}
 */
export function bisNachVon(vonVorher, vonNeu, bis) {
	const leer = bis === null || bis === undefined || bis === '';
	return leer || String(bis) === String(vonVorher ?? '') ? vonNeu : bis;
}

/**
 * Der Hinweis unter dem Kästchen „Mehrjahresband": Die Zahl, bis zu der
 * das Buch beim Kind bleibt, ist „bis" aus der Spanne — eine zweite gibt es nicht. Dieselbe
 * Regel wie am Server (internal/repository/titel_spanne.go): nur mit einer Spanne über mehr als einen
 * Jahrgang.
 * @param {boolean} an
 * @param {number|string} von
 * @param {number|string} bis
 * @returns {string}
 */
export function mehrjahresbandHinweis(an, von, bis) {
	const v = Number(von);
	const b = Number(bis);
	const spanneOk = Number.isInteger(v) && Number.isInteger(b) && v >= 1 && b <= 13 && b > v;
	if (!an) {
		return 'Ohne Haken: Das Buch kommt wie jedes Schulbuch am Rückgabetermin der Klasse zurück. Mit Haken: Es bleibt über die Spanne beim Kind.';
	}
	if (!spanneOk) {
		return 'Braucht eine Spanne über mehr als einen Jahrgang: „bis“ muss über „von“ liegen, sonst lässt sich der Titel nicht speichern';
	}
	return `Bleibt beim Kind bis zum Ende von Jahrgang ${b}. Ein Kind der ${v} gibt es nach ${anzahlText(b - v + 1, 'Schuljahr', 'Schuljahren')} zurück; die Frist ist der Stichtag dieses Schuljahres.`;
}

/**
 * Die Signatur steht auf dem Rückenetikett; bei der Neuanlage eines Bibliotheksbuchs ist sie
 * Pflicht. Lernmittel tragen kein Etikett, und ein vorhandener Titel bleibt speicherbar, damit
 * sich leer übernommene Titel pflegen lassen. Das Feld (SignaturFeld) und der Knopf
 * „Speichern" (BuchFormular) lesen dieselbe Regel.
 * @param {{ id?: string|null, istLernmittel?: boolean }} formular
 * @returns {boolean}
 */
export function signaturPflicht(formular) {
	return !formular.id && !formular.istLernmittel;
}

/**
 * @param {{ id?: string|null, istLernmittel?: boolean, signatur?: string|null }} formular
 * @returns {boolean} die Pflicht-Signatur ist leer
 */
export function signaturFehlt(formular) {
	return signaturPflicht(formular) && !(formular.signatur ?? '').trim();
}

/**
 * Pflicht sind der Titel und am neuen Bibliotheksbuch die Signatur, die ISBN nicht: Zeitschriften,
 * Spiele und alte Bücher tragen keine.
 * @param {{ id?: string|null, title?: string|null, istLernmittel?: boolean, signatur?: string|null }} formular
 * @returns {string|null} die id des ersten leeren Pflichtfelds, null, wenn keins fehlt
 */
export function leeresPflichtfeld(formular) {
	if (!(formular.title ?? '').trim()) return 'buch-titel';
	return signaturFehlt(formular) ? 'buch-signatur' : null;
}

/**
 * Setzt die Art des Buchs. Ein Mehrjahresband gibt es nur am Lernmittel: Sein Kästchen steht nur
 * dort, und der Server weist es am Bibliotheksbuch ab.
 * @param {any} formular
 * @param {boolean|null} istLernmittel null: noch nicht gewählt (leeresBuchFormular)
 */
export function setzeArt(formular, istLernmittel) {
	formular.istLernmittel = istLernmittel;
	if (!istLernmittel) formular.mehrjahresband = false;
}

/**
 * Der Hinweis unter „Aktueller Bestand". Neuer Titel: Ohne Exemplar zeigt ihn kein Katalog
 * (repository.sqlTitelHatExemplar), nur die Sicht „Ohne Exemplare" der Titelliste.
 * Vorhandener Titel: Ein leeres Feld ändert nichts (bestandsAngabe in buch_speichern.js).
 * @param {string|null|undefined} id
 * @param {number|string|null|undefined} bestand
 * @returns {string}
 */
export function bestandHinweis(id, bestand) {
	const leer = bestand === null || bestand === undefined || bestand === '';
	if (id) return leer ? 'Ohne Zahl bleibt der Bestand, wie er ist' : '';
	if (Number(bestand) > 0) return '';
	return 'Ohne Exemplar steht der Titel in keinem Katalog, nur in der Titelliste unter „Ohne Exemplare“';
}

/**
 * leeresBuchFormular: die eine Vorlage für ein neues Buch. Anfangszustand und „Titel anlegen"
 * lesen sie beide, ein neues Feld steht damit an einer Stelle. Einen Jahrgang trägt sie
 * nicht: Ohne Eintrag ist er unbekannt.
 * @returns {{ id: null, isbn: string, title: string, author: string, subject: string, istLernmittel: boolean|null, track: string, mehrjahresband: boolean, stock: number, standort: string, hinweis: string, coverUrl: string, lastCounted: string, medientyp: string, reihe: string, sprache: string, auflage: string, schlagworte: string[], listenpreis: number|null }}
 */
export function leeresBuchFormular() {
	return {
		id: null,
		isbn: '',
		title: '',
		author: '',
		subject: '',
		// null, nicht false: Niemand hat gewählt. Die Maske zeigt „Bibliothek" und speichert es so,
		// aber die ISBN-Abfrage darf noch „Lernmittel" vorwählen (isbnAngaben.js).
		istLernmittel: null,
		track: '',
		mehrjahresband: false,
		// Wie bei der bisherigen Bibliothekssoftware kommt mit dem Titel das erste Exemplar: Ohne Exemplar stünde das
		// neue Buch in keinem Katalog. Wer nur den Titel will, trägt 0 ein.
		stock: 1,
		// Leer: Die neuen Exemplare stehen an ihrem Platz nach der Signatur.
		standort: '',
		hinweis: '',
		coverUrl: '',
		lastCounted: '',
		medientyp: 'Buch',
		reihe: '',
		sprache: '',
		auflage: '',
		// Schlagworte (Migration 138): Ein neuer Titel beginnt ohne. Eine leere Liste ist
		// hier richtig — beim Anlegen gibt es nichts, was sie überschreiben könnte.
		schlagworte: [],
		// null, NICHT 0: Ein leeres Feld heißt „nicht erfasst" — dann rechnet der
		// Schadensersatz mit dem Einkaufspreis und sagt das. Eine 0 hieße „kostet heute
		// nichts" und ergäbe einen Ersatzbetrag von 0,00 € (Migration 127).
		listenpreis: null
	};
}
