import { snackbars } from '../../lib/stores/snackbars.svelte.js';
import { leereAuswahl } from './buecherAuswahl.svelte.js';

/** @type {{ searchQuery: string, bestandsAnsicht: 'mit' | 'ohne', selectedBook: any, activeBookId: string | null, adminAuthenticated: boolean, triggerStudentScan: string, bookToEdit: any, katalogReiter: string, katalogSuche: string, katalogGezeigt: number, titelGezeigt: number, titelSortierung: { spalte: string, absteigend: boolean }, systematikReiter: string, systematikSignatur: string, systematikSuche: string, systematikStelle: { signatur: string, stand: number }, berichteReiter: string, statistikAuswahl: { zeitraum: string, medientyp: string, analyse: 'renner' | 'ladenhueter' }, rennerFilter: { suche: string, fach: string, systematik: string }, mahnlisteGezeigt: number, abgaengerFilter: { suche: string, klasse: string }, bestellReiter: string, bestellhistorie: { topf: string, geoeffnet: string | null, stand: number } }} */
export const appState = $state({
	searchQuery: '',
	// Sicht der Titelverwaltung: der Katalog ('mit') oder die Aufräumsicht ('ohne'
	// Exemplare). Das Portal kennt nur den Katalog.
	bestandsAnsicht: 'mit',
	selectedBook: null,
	activeBookId: null,
	adminAuthenticated: false,
	triggerStudentScan: '',
	bookToEdit: null,
	// Der Reiter des Medienkatalogs, der Reiter von „Systematik & Schlagworte“ und die dort gewählte
	// Signatur: Der Weg zurück aus der Buchakte führt wieder dorthin.
	katalogReiter: 'catalog',
	// Das Suchwort von „Suche & Filter“ und wie viele Kacheln und Zeilen schon geladen sind, aus demselben
	// Grund. Wo die Liste stand, hält rollstandBehalten fest.
	katalogSuche: '',
	katalogGezeigt: 50,
	titelGezeigt: 50,
	// Die Spalte, nach der die Titel-Verwaltung ordnet. Hier und nicht in der Tabelle: Maske und Akte
	// bauen sie ab, und die Statistik öffnet sie mit den Ladenhütern oben.
	titelSortierung: { spalte: '', absteigend: false },
	systematikReiter: 'signaturen',
	systematikSignatur: '',
	systematikSuche: '',
	// Wo die Bücher der Signatur standen: Sie rollen in ihrem eigenen Bereich.
	systematikStelle: { signatur: '', stand: 0 },
	// Der Reiter von „Berichte“, die Auswahl der Statistik und die Filter der beliebtesten Titel, aus
	// demselben Grund.
	berichteReiter: 'zugangsbuch',
	statistikAuswahl: { zeitraum: 'all', medientyp: '', analyse: 'renner' },
	rennerFilter: { suche: '', fach: 'alle', systematik: 'alle' },
	// Wie viele Zeilen der Mahnliste geladen sind, Suchwort und Klasse der Abgänger: Aus beiden Listen
	// geht die Leserakte auf, und zurück stehen sie, wie sie waren.
	mahnlisteGezeigt: 50,
	abgaengerFilter: { suche: '', klasse: '' },
	// Der Reiter von „Bestellungen“, in der Bestellhistorie der Topf, die offene Bestellung und wo die
	// Liste stand: Aus der Bestellung geht die Buchakte auf.
	bestellReiter: 'bestellungen',
	bestellhistorie: { topf: '', geoeffnet: null, stand: 0 }
});

/** Wer den Medienkatalog verlassen hat, beginnt dort das nächste Mal vorn. */
export function beginneKatalogVorn() {
	appState.katalogReiter = 'catalog';
	appState.katalogSuche = '';
	appState.katalogGezeigt = 50;
	appState.titelGezeigt = 50;
	appState.titelSortierung = { spalte: '', absteigend: false };
	leereAuswahl();
}

/** Suchwort, Sicht und geöffneter Titel der Titel-Verwaltung; sie bleiben bis zum Abmelden. */
export function vergissGesuchtes() {
	appState.searchQuery = '';
	appState.bestandsAnsicht = 'mit';
	appState.selectedBook = null;
	appState.activeBookId = null;
	appState.bookToEdit = null;
}

/**
 * Nach dem Löschen und Zusammenführen: Die Akte nimmt ihren Kopf vom zuletzt geöffneten Titel und
 * zeigte über „Zurück“ sonst ein Buch, das es nicht mehr gibt.
 * @param {string[]} ids
 */
export function vergissTitel(ids) {
	if (ids.includes(appState.selectedBook?.id)) appState.selectedBook = null;
}

/** Dasselbe für „Systematik & Schlagworte“. */
export function beginneSystematikVorn() {
	appState.systematikReiter = 'signaturen';
	appState.systematikSignatur = '';
	appState.systematikSuche = '';
	appState.systematikStelle = { signatur: '', stand: 0 };
}

/** Dasselbe für „Berichte“ mit der Statistik. */
export function beginneBerichteVorn() {
	appState.berichteReiter = 'zugangsbuch';
	appState.statistikAuswahl = { zeitraum: 'all', medientyp: '', analyse: 'renner' };
	beginneRennerVorn();
}

/** Dasselbe für die beliebtesten Titel; die Übersicht der Statistik behält dabei ihre Auswahl. */
export function beginneRennerVorn() {
	appState.rennerFilter = { suche: '', fach: 'alle', systematik: 'alle' };
}

/** Dasselbe für die Mahnliste; Reiter, Klasse und Suchwort hält ihr Store bis zum Abmelden. */
export function beginneMahnlisteVorn() {
	appState.mahnlisteGezeigt = 50;
}

/** Dasselbe für die Abgänger. */
export function beginneAbgaengerVorn() {
	appState.abgaengerFilter = { suche: '', klasse: '' };
}

/**
 * Dasselbe für „Bestellungen“. Auch wer dort den Reiter wechselt, findet die Bestellhistorie vorn.
 * @param {string} [reiter]
 */
export function beginneBestellungenVorn(reiter = 'bestellungen') {
	appState.bestellReiter = reiter;
	appState.bestellhistorie = { topf: '', geoeffnet: null, stand: 0 };
}

/**
 * Delegiert an das globale Toast-System der Haupt-App (SnackbarAnzeige in
 * App.svelte). Das frühere Single-Slot-toastState hatte keinen gemounteten
 * Renderer und konnte nur eine Meldung gleichzeitig halten.
 * @param {string} message
 * @param {import('../../lib/stores/snackbars.svelte.js').ToastTyp} [type='success']
 */
export function melde(message, type = 'success') {
	snackbars.addToast(message, type);
}
