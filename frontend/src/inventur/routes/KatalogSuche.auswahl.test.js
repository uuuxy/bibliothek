import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import { tick } from 'svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import { appState, beginneKatalogVorn } from '$lib/store.svelte.js';

vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({ treffer: null }) }))
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const BUCH = { id: 'b1', title: 'Green Line 3', isbn: '978-3-06-013076-4', author: 'Cornelsen' };

// Solange ein Titel offen ist, steht er in appState.selectedBook. Darauf baut das Speichern in der
// Maske, das die offene Ansicht mit dem gespeicherten Stand nachzieht (AdminBuchAktionen).
describe('Medienkatalog: der offene Titel', () => {
	beforeEach(() => {
		vergissTitelListen();
		beginneKatalogVorn();
		vi.mocked(holeBuecherListe).mockReset();
		vi.mocked(holeBuecherListe).mockResolvedValue([BUCH]);
		appState.selectedBook = null;
	});

	it('bleibt im gemeinsamen Zustand, solange er offen ist', async () => {
		render(Katalogseite);
		await screen.findByLabelText(/Suchen nach Titel/);

		appState.selectedBook = BUCH;
		await tick();
		await tick();

		expect(appState.selectedBook).toEqual(BUCH);
	});
});
