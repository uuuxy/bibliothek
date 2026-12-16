import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { beginneKatalogVorn } from '$lib/store.svelte.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';

// Die Frage nach einem Exemplar geht an den Server; ohne eigene Antwort trägt keine Nummer eines.
vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({ treffer: null }) }))
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const BUCH = { id: 'b1', title: 'Green Line 3', isbn: '978-3-06-013076-4', author: 'Cornelsen' };

// Scheitert das Laden des Katalogs, sagt die Seite es mit dem Grund des Servers. Ohne Liste
// antwortete sonst jede Suche „Keine Titel gefunden", als hätte die Schule das Buch nicht.
describe('Medienkatalog: der Katalog lädt nicht', () => {
	beforeEach(() => {
		vergissTitelListen();
		beginneKatalogVorn();
		vi.mocked(holeBuecherListe).mockReset();
	});

	it('nennt den Grund statt „Keine Titel gefunden"', async () => {
		vi.mocked(holeBuecherListe).mockRejectedValueOnce(
			new Error('Ein interner Serverfehler ist aufgetreten')
		);
		render(Katalogseite);
		const feld = await screen.findByLabelText(/Suchen nach Titel/);

		await fireEvent.input(feld, { target: { value: 'Green Line' } });

		expect(await screen.findByText('Katalog nicht geladen')).toBeTruthy();
		expect(screen.getByText('Ein interner Serverfehler ist aufgetreten')).toBeTruthy();
		expect(screen.queryByText('Keine Titel gefunden')).toBeNull();
	});

	// Wer gleich nach dem Öffnen tippt oder scannt, ist schneller als die Liste.
	it('sagt „Keine Titel gefunden“ erst, wenn der Katalog da ist', async () => {
		let liefere = /** @type {(liste: any[]) => void} */ (() => {});
		vi.mocked(holeBuecherListe).mockReturnValueOnce(new Promise((fertig) => (liefere = fertig)));
		render(Katalogseite);

		await fireEvent.input(await screen.findByLabelText(/Suchen nach Titel/), {
			target: { value: 'Raumschiff' }
		});
		expect(screen.queryByText('Keine Titel gefunden')).toBeNull();

		liefere([BUCH]);
		expect(await screen.findByText('Keine Titel gefunden')).toBeTruthy();
	});

	it('lädt auf „Erneut versuchen" und zeigt dann den Katalog', async () => {
		vi.mocked(holeBuecherListe)
			.mockRejectedValueOnce(new Error('Ein interner Serverfehler ist aufgetreten'))
			.mockResolvedValueOnce([BUCH]);
		render(Katalogseite);
		await screen.findByText('Katalog nicht geladen');

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		expect(await screen.findByRole('heading', { level: 2, name: 'Green Line 3' })).toBeTruthy();
		expect(screen.queryByText('Katalog nicht geladen')).toBeNull();
	});
});
