import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import TitelVerwaltung from './TitelVerwaltung.svelte';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import { holeBuecherListe } from '$lib/admin_api.js';
import { titelFuerMaske } from '$lib/buch_speichern.js';
import { appState } from '$lib/store.svelte.js';
import { leeresBuchFormular } from '$lib/components/admin/buchFormularRegeln.js';
import { authStore } from '../../../lib/stores/authStore.svelte.js';
import { uiStore } from '../../../lib/stores/uiStore.svelte.js';

vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));
vi.mock('$lib/buch_speichern.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	titelFuerMaske: vi.fn()
}));
vi.mock('../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, status: 200, json: async () => [] }))
}));

const TITEL = { id: 't1', title: 'Mathe 9', author: 'Autor', isbn: '', verfuegbar: 1, gesamt: 1 };

/** Zeigt die Seite einem Konto mit diesen Rechten. @param {string[]} permissions */
async function seiteMit(permissions) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'helfer', permissions });
	const screen = render(TitelVerwaltung);
	await screen.findByText('Mathe 9');
	return screen;
}

// Der Server nimmt Anlegen und Cover nur mit edit_books an, Zuordnen nur mit edit_class_sets, Löschen
// nur mit delete_books.
// Die Liste liest jeder mit view_books, ab Werk auch der Helfer: Ihm standen alle vier Knöpfe da,
// und jeder Klick endete mit „Keine Berechtigung für diese Aktion“.
describe('TitelVerwaltung: was jemand ohne das Recht sieht', () => {
	const vorher = authStore.currentUser;

	beforeEach(() => {
		vergissTitelListen();
		vi.mocked(holeBuecherListe).mockReset();
		vi.mocked(holeBuecherListe).mockResolvedValue([TITEL]);
		vi.mocked(titelFuerMaske).mockReset();
		vi.mocked(titelFuerMaske).mockResolvedValue(
			/** @type {any} */ ({ ...leeresBuchFormular(), id: 't1', title: 'Mathe 9' })
		);
		appState.searchQuery = '';
		appState.activeBookId = null;
		uiStore.activeTab = 'media_catalog';
	});
	afterEach(() => {
		authStore.currentUser = vorher;
		appState.activeBookId = null;
		uiStore.activeTab = 'kiosk';
	});

	// Die Knöpfe für die Liste bleiben stehen; mit einer Auswahl kommen die für die markierten Titel
	// in der Leiste unten dazu.
	it.each([
		[['view_books'], [], []],
		[['view_books', 'delete_books'], [], ['Löschen']],
		[['view_books', 'edit_class_sets'], [], ['Zum Klassensatz hinzufügen']],
		[['view_books', 'edit_books'], ['Titel anlegen', 'Cover herunterladen'], []],
		[
			['view_books', 'edit_books', 'edit_class_sets', 'delete_books'],
			['Titel anlegen', 'Cover herunterladen'],
			['Zum Klassensatz hinzufügen', 'Löschen']
		]
	])('mit %j stehen nur die Aktionen dieser Rechte da', async (rechte, liste, auswahl) => {
		const screen = await seiteMit(rechte);
		const alle = ['Titel anlegen', 'Cover herunterladen', 'Zum Klassensatz hinzufügen', 'Löschen'];
		const da = () => alle.filter((name) => screen.queryByRole('button', { name }));
		expect(da(), 'ohne Auswahl').toEqual(liste);

		const kaestchen = screen.queryByLabelText('Buch auswählen');
		const aktionen = auswahl.length > 0;
		expect(Boolean(kaestchen), 'ein Kästchen nur, wo danach etwas geschieht').toBe(aktionen);
		expect(Boolean(screen.queryByLabelText('Alle Bücher auswählen'))).toBe(aktionen);
		if (kaestchen) {
			await fireEvent.click(kaestchen);
			expect(da(), 'mit Auswahl').toEqual([...liste, ...auswahl]);
		}
	});

	it.each([
		['view_books', ['view_books']],
		['view_books und delete_books', ['view_books', 'delete_books']]
	])('mit %s öffnet ein Klick auf den Titel die Akte', async (_name, rechte) => {
		const screen = await seiteMit(rechte);

		await fireEvent.click(screen.getByRole('button', { name: 'Mathe 9' }));

		expect(titelFuerMaske, 'die Maske, deren Speichern der Server ablehnt').not.toHaveBeenCalled();
		expect([uiStore.activeTab, appState.activeBookId]).toEqual(['book_detail', 't1']);
	});

	it('mit edit_books öffnet ein Klick auf den Titel die Maske', async () => {
		const screen = await seiteMit(['view_books', 'edit_books']);

		await fireEvent.click(screen.getByRole('button', { name: 'Mathe 9' }));

		expect(await screen.findByText('Titel bearbeiten')).toBeTruthy();
		expect(uiStore.activeTab).toBe('media_catalog');
	});

	// Je Knopf der Maske ein Recht. Wer Titel bearbeitet, druckt, ordnet zu, führt zusammen und
	// löscht damit noch nicht.
	it.each([
		[null, []],
		['edit_copies', ['Etiketten drucken']],
		['edit_class_sets', ['Zum Klassensatz hinzufügen']],
		['merge_books', ['Zusammenführen']],
		['delete_books', ['Titel löschen']]
	])('in der Maske steht mit edit_books und %s nur: %j', async (recht, erwartet) => {
		const screen = await seiteMit(['view_books', 'edit_books', ...(recht ? [recht] : [])]);
		await fireEvent.click(screen.getByRole('button', { name: 'Mathe 9' }));
		await screen.findByText('Titel bearbeiten');
		const alle = [
			'Etiketten drucken',
			'Zum Klassensatz hinzufügen',
			'Zusammenführen',
			'Titel löschen'
		];
		expect(alle.filter((name) => screen.queryByRole('button', { name }))).toEqual(erwartet);
	});
});
