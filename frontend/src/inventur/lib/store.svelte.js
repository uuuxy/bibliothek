import { snackbars } from '../../lib/stores/snackbars.svelte.js';
import { leereAuswahl } from './buecherAuswahl.svelte.js';

/** @type {{ searchQuery: string, bestandsAnsicht: 'mit' | 'ohne', selectedBook: any, activeBookId: string | null, adminAuthenticated: boolean, triggerStudentScan: string, bookToEdit: any, katalogReiter: string, titelSortierung: { spalte: string, absteigend: boolean }, systematikReiter: string, systematikSignatur: string, berichteReiter: string, statistikAuswahl: { zeitraum: string, medientyp: string, analyse: 'renner' | 'ladenhueter' } }} */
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
	// Die Spalte, nach der die Titel-Verwaltung ordnet. Hier und nicht in der Tabelle: Maske und Akte
	// bauen sie ab, und die Statistik öffnet sie mit den Ladenhütern oben.
	titelSortierung: { spalte: '', absteigend: false },
	systematikReiter: 'signaturen',
	systematikSignatur: '',
	// Der Reiter von „Berichte“ und die Auswahl der Statistik, aus demselben Grund.
	berichteReiter: 'zugangsbuch',
	statistikAuswahl: { zeitraum: 'all', medientyp: '', analyse: 'renner' }
});

/** Wer den Medienkatalog verlassen hat, beginnt dort das nächste Mal vorn. */
export function beginneKatalogVorn() {
	appState.katalogReiter = 'catalog';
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
}

/** Dasselbe für „Berichte“ mit der Statistik. */
export function beginneBerichteVorn() {
	appState.berichteReiter = 'zugangsbuch';
	appState.statistikAuswahl = { zeitraum: 'all', medientyp: '', analyse: 'renner' };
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
