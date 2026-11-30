import { snackbars } from '../../lib/stores/snackbars.svelte.js';
import { leereAuswahl } from './buecherAuswahl.svelte.js';

/** @type {{ searchQuery: string, bestandsAnsicht: 'mit' | 'ohne', selectedBook: any, activeBookId: string | null, adminAuthenticated: boolean, triggerStudentScan: string, bookToEdit: any, katalogReiter: string, katalogSignatur: string }} */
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
	// Der Reiter des Medienkatalogs und die dort gewählte Signatur: Der Weg zurück aus der Buchakte
	// führt wieder dorthin.
	katalogReiter: 'catalog',
	katalogSignatur: ''
});

/** Wer den Medienkatalog verlassen hat, beginnt dort das nächste Mal vorn. */
export function beginneKatalogVorn() {
	appState.katalogReiter = 'catalog';
	appState.katalogSignatur = '';
	leereAuswahl();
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
