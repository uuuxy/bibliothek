import { snackbars } from '../../lib/stores/snackbars.svelte.js';
import { leereAuswahl } from './buecherAuswahl.svelte.js';
import { uiStore } from '../../lib/stores/uiStore.svelte.js';

/** @type {{ searchQuery: string, bestandsAnsicht: 'mit' | 'ohne', selectedBook: any, activeBookId: string | null, adminAuthenticated: boolean, triggerStudentScan: string, bookToEdit: any, katalogReiter: string, katalogSuche: string, katalogGezeigt: number, titelGezeigt: number, titelSortierung: { spalte: string, absteigend: boolean }, systematikReiter: string, systematikSignatur: string, systematikSuche: string, systematikStelle: { signatur: string, stand: number }, systematikSortierung: { spalte: string, absteigend: boolean }, berichteReiter: string, statistikAuswahl: { zeitraum: string, medientyp: string, analyse: 'renner' | 'ladenhueter' | 'faecher' }, rennerFilter: { suche: string, fach: string, systematik: string }, fachSeite: { fach: string | null, gezeigt: number }, mahnlisteGezeigt: number, abgaengerFilter: { suche: string, klasse: string }, anfragenReiter: string, bestellReiter: string, bestellhistorie: { topf: string, geoeffnet: string | null, stand: number, sortierung: { spalte: string, absteigend: boolean } }, maskeAus: { reiter: string, ausAkte: boolean, akte: string | null } | null }} */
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
	// Wo die Bücher der Signatur standen und wonach sie geordnet waren: Sie rollen in ihrem eigenen
	// Bereich, und aus der Buchakte zurück steht die Liste wieder so da.
	systematikStelle: { signatur: '', stand: 0 },
	systematikSortierung: { spalte: 'signatur', absteigend: false },
	// Der Reiter von „Berichte“, die Auswahl der Statistik und die Filter der beliebtesten Titel, aus
	// demselben Grund.
	berichteReiter: 'zugangsbuch',
	statistikAuswahl: { zeitraum: 'all', medientyp: '', analyse: 'renner' },
	rennerFilter: { suche: '', fach: 'alle', systematik: 'alle' },
	// Mit fach zeigt dieselbe Seite die Titel eines Fachs ("" = ohne Fach), davon zuerst 50.
	fachSeite: { fach: null, gezeigt: 50 },
	// Wie viele Zeilen der Mahnliste geladen sind, Suchwort und Klasse der Abgänger: Aus beiden Listen
	// geht die Leserakte auf, und zurück stehen sie, wie sie waren.
	mahnlisteGezeigt: 50,
	abgaengerFilter: { suche: '', klasse: '' },
	// Der Reiter von „Anfragen“: Aus einer Meldung gehen Buch- und Leserakte auf.
	anfragenReiter: 'vormerkungen',
	// Der Reiter von „Bestellungen“, in der Bestellhistorie der Topf, die offene Bestellung, wo die
	// Liste stand und wonach sie geordnet war: Aus der Bestellung geht die Buchakte auf.
	bestellReiter: 'bestellungen',
	bestellhistorie: {
		topf: '',
		geoeffnet: null,
		stand: 0,
		sortierung: { spalte: 'datum', absteigend: true }
	},
	// Woher die Maske der Titel-Verwaltung aufging: der Reiter des Katalogs und ob aus der Buchakte,
	// mit deren Titel, solange es ihn gibt. Geht die Maske zu, steht das wieder da
	// (kehreZurueckAusMaske).
	maskeAus: null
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

/**
 * Suchwort, Sicht und geöffneter Titel der Titel-Verwaltung; sie bleiben bis zum Abmelden. Holte die
 * Theke einen Ausweis aus der Buchakte nicht ab, öffnete er sonst beim nächsten Konto seine Akte.
 */
export function vergissGesuchtes() {
	appState.triggerStudentScan = '';
	appState.searchQuery = '';
	appState.bestandsAnsicht = 'mit';
	appState.selectedBook = null;
	appState.activeBookId = null;
	appState.bookToEdit = null;
	appState.maskeAus = null;
}

/**
 * Nach dem Löschen und Zusammenführen: Die Akte nimmt ihren Kopf vom zuletzt geöffneten Titel und
 * zeigte über „Zurück“ sonst ein Buch, das es nicht mehr gibt; die Maske führte in seine Akte.
 * @param {string[]} ids
 */
export function vergissTitel(ids) {
	if (ids.includes(appState.selectedBook?.id)) appState.selectedBook = null;
	if (appState.maskeAus?.akte && ids.includes(appState.maskeAus.akte))
		appState.maskeAus.akte = null;
}

/**
 * Öffnet einen Titel in der Maske der Titel-Verwaltung und merkt sich, woher sie aufgeht.
 * @param {any} buch
 * @param {string | null} [akte] der Titel der Buchakte, aus der sie aufgeht
 */
export function oeffneMaske(buch, akte = null) {
	appState.maskeAus = { reiter: appState.katalogReiter, ausAkte: akte !== null, akte };
	appState.bookToEdit = buch;
	appState.katalogReiter = 'admin';
}

/**
 * Ob die Maske über der Buchakte liegt, aus der sie aufging: Für Router und Hauptbereich ist die Akte
 * dann noch offen.
 */
export const akteUnterMaske = () =>
	uiStore.activeTab === 'media_catalog' && Boolean(appState.maskeAus?.ausAkte);

/**
 * Die Maske ist zu: Es steht wieder da, woher sie aufging. Gibt es den Titel der Akte nicht mehr,
 * führt der Weg dorthin, wohin ihr Pfeil führte, wie nach „Titel löschen“ in der Akte.
 */
export function kehreZurueckAusMaske() {
	const aus = appState.maskeAus;
	if (!aus) return;
	appState.maskeAus = null;
	appState.katalogReiter = aus.reiter;
	if (!aus.ausAkte) return;
	if (!aus.akte) {
		verlasseBuchakte();
		return;
	}
	appState.activeBookId = aus.akte;
	uiStore.activeTab = 'book_detail';
}

/** Der Pfeil der Buchakte: zurück auf die Seite, aus der sie aufging (uiStore.buchakteAus). */
export function verlasseBuchakte() {
	uiStore.activeTab = uiStore.buchakteAus;
	appState.activeBookId = null;
}

/** Dasselbe für „Systematik & Schlagworte“. */
export function beginneSystematikVorn() {
	appState.systematikReiter = 'signaturen';
	appState.systematikSignatur = '';
	appState.systematikSuche = '';
	appState.systematikStelle = { signatur: '', stand: 0 };
	appState.systematikSortierung = { spalte: 'signatur', absteigend: false };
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
	appState.fachSeite = { fach: null, gezeigt: 50 };
}

/** Dasselbe für die Mahnliste; Reiter, Klasse und Suchwort hält ihr Store bis zum Abmelden. */
export function beginneMahnlisteVorn() {
	appState.mahnlisteGezeigt = 50;
}

/** Dasselbe für die Abgänger. */
export function beginneAbgaengerVorn() {
	appState.abgaengerFilter = { suche: '', klasse: '' };
}

/** Dasselbe für „Anfragen“. */
export function beginneAnfragenVorn() {
	appState.anfragenReiter = 'vormerkungen';
}

/**
 * Dasselbe für „Bestellungen“. Auch wer dort den Reiter wechselt, findet die Bestellhistorie vorn.
 * @param {string} [reiter]
 */
export function beginneBestellungenVorn(reiter = 'bestellungen') {
	appState.bestellReiter = reiter;
	appState.bestellhistorie = {
		topf: '',
		geoeffnet: null,
		stand: 0,
		sortierung: { spalte: 'datum', absteigend: true }
	};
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
