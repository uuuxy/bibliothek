import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import KlassenUebersicht from './KlassenUebersicht.svelte';
import { apiClient, apiFetch } from '../../../../lib/apiFetch.js';
import { authStore } from '../../../../lib/stores/authStore.svelte.js';
import { serverAntwort } from '../../../../lib/serverAntwort.js';
import { melde } from '$lib/store.svelte.js';

vi.mock('../../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() },
	registriereSitzungAbgelaufenHandler: vi.fn()
}));
vi.mock('$lib/store.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	melde: vi.fn()
}));
vi.mock('../../../../lib/stores/bestaetigung.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	loeschenBestaetigen: vi.fn(async () => true)
}));

// Die Seite steht jedem mit view_books offen, auch den Bibliotheks-Helfern:
//
//   1. Der Menüpunkt hängt an view_books        (menue.js)
//   2. Gelesen wird über /api/class-books       (view_books, nicht edit_class_sets)
//
// Wer nicht pflegen darf, sieht deshalb keine Verwaltungsknöpfe — sie liefen ins 403.
//
// Kein E2E-Test: Im lokalen Stack trägt jede Rolle edit_class_sets, ein Benutzer ohne das
// Recht müsste erst role_permissions umschreiben — also genau die Konfiguration, die
// ein E2E-Teardown schon einmal mitgenommen hat.

const GRUPPEN = [
	{ className: '09z1', books: [{ id: 'b1', title: 'Mathe 9', subject: 'Mathe' }] },
	{ className: '09z2', books: [{ id: 'b2', title: 'Deutsch 9', subject: 'Deutsch' }] }
];

/** @param {string[]} permissions */
function alsBenutzerMit(permissions) {
	authStore.currentUser = { id: 1, rolle: 'helfer', permissions };
}

describe('KlassenUebersicht', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (async () => ({ ok: true, json: async () => GRUPPEN }))
		);
	});

	it('liest über die view_books-Route, nicht über die admin-Route', async () => {
		alsBenutzerMit(['view_books']);
		const screen = render(KlassenUebersicht);

		await screen.findByText('09z1');

		const angefragt = vi.mocked(apiFetch).mock.calls.map((c) => String(c[0]));
		expect(angefragt.some((u) => u.startsWith('/api/class-books?'))).toBe(true);
		expect(angefragt.some((u) => u.includes('/api/admin/class-books'))).toBe(false);
	});

	// Zweig und Reihenfolge laden neu, und Antworten überholen sich: Es gilt die zur Auswahl, die
	// gerade da steht.
	it('zeigt die Klassen der jüngsten Auswahl, auch wenn die ältere Antwort zuletzt kommt', async () => {
		alsBenutzerMit(['view_books']);
		/** @type {((gruppen: any[]) => void)[]} */
		const antworte = [];
		vi.mocked(apiFetch).mockImplementation(
			() =>
				/** @type {any} */ (new Promise((ja) => antworte.push((g) => ja(serverAntwort(200, g)))))
		);
		const screen = render(KlassenUebersicht);
		await fireEvent.click(screen.getByRole('combobox', { name: 'Klassen nach Zweig filtern' }));
		await fireEvent.click(await screen.findByRole('option', { name: 'Nur Oberstufe' }));
		expect(antworte).toHaveLength(2);

		antworte[1]([{ className: '11', books: [] }]);
		await screen.findByText('11');
		antworte[0](GRUPPEN);
		await new Promise((r) => setTimeout(r, 20));
		expect(screen.queryByText('09z1')).toBeNull();
		expect(screen.getByText('11')).toBeTruthy();
	});

	// Das Feld öffnet seine Liste beim Anklicken; die Klassen können dann noch unterwegs sein.
	it('sagt „Keine Klasse gefunden“ erst, wenn die Klassen da sind, und nicht nach einem Fehler', async () => {
		alsBenutzerMit(['view_books']);
		let liefere = /** @type {(antwort: any) => void} */ (() => {});
		vi.mocked(apiFetch).mockReturnValueOnce(new Promise((fertig) => (liefere = fertig)));
		const screen = render(KlassenUebersicht);
		const feld = screen.getByLabelText('Klasse suchen');

		await fireEvent.focus(feld);
		expect(screen.queryByText('Keine Klasse gefunden')).toBeNull();
		liefere({ ok: true, json: async () => GRUPPEN });
		await screen.findByRole('button', { name: 'Klasse 09z1' });
		await fireEvent.input(feld, { target: { value: '13' } });
		expect((await screen.findAllByText('Keine Klasse gefunden')).length).toBeGreaterThan(0);
		screen.unmount();

		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Netz weg'));
		const gescheitert = render(KlassenUebersicht);
		await gescheitert.findByText('Klassensätze nicht geladen');
		await fireEvent.focus(gescheitert.getByLabelText('Klasse suchen'));
		expect(gescheitert.queryByText('Keine Klasse gefunden')).toBeNull();
	});

	it('zeigt ohne edit_class_sets die Klassensätze, aber keine Verwaltungsknöpfe', async () => {
		alsBenutzerMit(['view_books', 'edit_books']);
		const screen = render(KlassenUebersicht);

		// Die Liste selbst muss da sein — sonst prüft der Test nur eine kaputte Seite.
		await screen.findByText('09z1');
		await screen.findByText('09z2');

		expect(screen.queryByRole('button', { name: /Klassensatz anlegen/ })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Bücher verwalten' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Buchliste löschen' })).toBeNull();
	});

	it('zeigt die Verwaltungsknöpfe mit edit_class_sets', async () => {
		alsBenutzerMit(['view_books', 'edit_class_sets']);
		const screen = render(KlassenUebersicht);

		await screen.findByText('09z1');

		expect(screen.getByRole('button', { name: /Klassensatz anlegen/ })).toBeTruthy();
		expect(screen.getAllByRole('button', { name: 'Bücher verwalten' })).toHaveLength(2);
		expect(screen.getAllByRole('button', { name: 'Buchliste löschen' })).toHaveLength(2);
	});

	// Nach dem Löschen steht das Ergebnis in einer Zeile, wie bei Fächern und Signaturen.
	it('meldet nach „Buchliste löschen", welche Liste gelöscht ist', async () => {
		alsBenutzerMit(['view_books', 'edit_class_sets']);
		const screen = render(KlassenUebersicht);
		await screen.findByText('09z1');
		vi.mocked(melde).mockClear();

		await fireEvent.click(screen.getAllByRole('button', { name: 'Buchliste löschen' })[0]);

		await vi.waitFor(() =>
			expect(melde).toHaveBeenCalledWith('Buchliste von 09z1 gelöscht', 'success')
		);
	});

	// „Abbrechen“ ist auch während des Speicherns frei. Die Antwort der ersten Klasse trifft dann
	// auf das Fenster der zweiten; schlösse sie es, wäre deren Auswahl weg.
	it('lässt „Bücher verwalten" der nächsten Klasse offen, wenn die Antwort der vorigen kommt', async () => {
		alsBenutzerMit(['view_books', 'edit_class_sets']);
		vi.mocked(apiFetch).mockImplementation(async (adresse) =>
			serverAntwort(200, String(adresse).startsWith('/api/class-books?') ? GRUPPEN : [])
		);
		let antworte = /** @type {(antwort: any) => void} */ (() => {});
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
		const screen = render(KlassenUebersicht);
		await screen.findByText('09z1');
		const geladen = () =>
			vi.mocked(apiFetch).mock.calls.filter((c) => String(c[0]).startsWith('/api/class-books?'));

		await fireEvent.click(screen.getAllByRole('button', { name: 'Bücher verwalten' })[0]);
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		await fireEvent.click(screen.getAllByRole('button', { name: 'Bücher verwalten' })[1]);
		expect(geladen()).toHaveLength(1);
		antworte(serverAntwort(200, {}));

		await vi.waitFor(() => expect(geladen()).toHaveLength(2));
		expect(screen.getByRole('dialog', { name: 'Klasse & Bücher zuweisen' })).toBeTruthy();
	});

	// Der Ladefehler bietet einen zweiten Versuch an, und ein gelungener Versuch räumt ihn ab.
	it('zeigt nach „Erneut versuchen" die Liste statt der Fehlermeldung', async () => {
		alsBenutzerMit(['view_books']);
		vi.mocked(apiFetch).mockImplementationOnce(
			/** @type {any} */ (async () => ({ ok: false, json: async () => ({}) }))
		);
		const screen = render(KlassenUebersicht);

		await screen.findByText('Klassensätze nicht geladen');
		expect(screen.queryByText('09z1')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		await screen.findByText('09z1');
		expect(screen.queryByText('Klassensätze nicht geladen')).toBeNull();
	});

	// Statt eines festen Satzes nennen Kasten und Meldung den Grund des Servers, etwa ein fehlendes
	// Recht.
	it('nennt beim Ladefehler den Grund, den der Server angibt', async () => {
		alsBenutzerMit(['view_books']);
		vi.mocked(apiFetch).mockResolvedValueOnce(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);
		const screen = render(KlassenUebersicht);

		await screen.findByText('Klassensätze nicht geladen');
		expect(screen.getByText('Keine Berechtigung für diese Aktion')).toBeTruthy();
	});

	it('nennt beim Löschen den Grund, den der Server angibt', async () => {
		alsBenutzerMit(['view_books', 'edit_class_sets']);
		const screen = render(KlassenUebersicht);
		await screen.findByText('09z1');
		vi.mocked(apiFetch).mockResolvedValueOnce(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);

		await fireEvent.click(screen.getAllByRole('button', { name: 'Buchliste löschen' })[0]);

		await vi.waitFor(() =>
			expect(melde).toHaveBeenCalledWith('Keine Berechtigung für diese Aktion', 'error')
		);
	});

	// Die Oberstufe trägt keinen Zweigbuchstaben; der Server wählt sie über den Wert
	// zweigOberstufe (internal/repository/klassensaetze.go).
	it('fragt mit „Nur Oberstufe" den Server nach branch=oberstufe', async () => {
		alsBenutzerMit(['view_books']);
		const screen = render(KlassenUebersicht);
		await screen.findByText('09z1');

		await fireEvent.click(screen.getByRole('combobox', { name: 'Klassen nach Zweig filtern' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Nur Oberstufe' }));

		const zuletzt = String(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]);
		expect(new URL(zuletzt, 'http://x').searchParams.get('branch')).toBe('oberstufe');
	});
});
