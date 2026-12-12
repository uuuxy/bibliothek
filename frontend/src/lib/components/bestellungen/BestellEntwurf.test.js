import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] })),
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn(async () => []),
	apiClient: { post: vi.fn(async () => ({ ok: true, json: async () => [] })) }
}));

import { apiPost } from '../../apiFetch.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import BestellEntwurf from './BestellEntwurf.svelte';

// Die Trefferliste der Suche liegt über dem Bestellbedarf und schließt erst, wenn die Suche leer ist.
describe('BestellEntwurf: ein Titel aus dem Bestellbedarf', () => {
	afterEach(() => {
		bestellStore.recommendations = [];
		bestellStore.resetSearch();
	});

	it('kommt in den Warenkorb, und die Suche ist leer', async () => {
		bestellStore.recommendations = [
			{ id: 'p8', titel: 'Physik 8', isbn: '978-8', gesamt_bestand: 1, bedarf: 2, fehlen: 1 }
		];
		render(BestellEntwurf);
		bestellStore.searchQuery = 'faust';
		bestellStore.searchResults = [{ source: 'local', titel: 'Faust' }];
		bestellStore.showDropdown = true;

		await fireEvent.click(screen.getByRole('button', { name: /^1 hinzufügen/ }));

		expect(bestellStore.searchQuery).toBe('');
		expect(bestellStore.searchResults).toEqual([]);
		expect(bestellStore.showDropdown).toBe(false);
		await waitFor(() =>
			expect(apiPost).toHaveBeenCalledWith(
				'/api/warenkorb',
				expect.objectContaining({ titel_id: 'p8', menge: 1 })
			)
		);
	});
});
