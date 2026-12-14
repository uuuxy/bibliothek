import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

const leitung = vi.hoisted(() => ({
	/** @type {Map<string, Set<() => void>>} */
	hoerer: new Map(),
	/** @param {string} name */
	sende(name) {
		for (const holeNeu of this.hoerer.get(name) ?? []) holeNeu();
	}
}));
vi.mock('../../liveEvents.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => void} */ holeNeu) => {
		if (!leitung.hoerer.has(name)) leitung.hoerer.set(name, new Set());
		leitung.hoerer.get(name)?.add(holeNeu);
		return () => leitung.hoerer.get(name)?.delete(holeNeu);
	}
}));
const server = vi.hoisted(() => ({
	/** Der Bestellbedarf, wie ihn der Server beim nächsten Abruf nennt. @type {any[]} */
	bedarf: []
}));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] })),
	apiGet: vi.fn(async (/** @type {string} */ url) =>
		url === '/api/bestellungen' ? { zeilen: server.bedarf, kinder_mit_schulbuch: 1 } : []
	),
	apiPost: vi.fn(async () => []),
	apiClient: { post: vi.fn(async () => ({ ok: true, json: async () => [] })) }
}));

import { apiPost } from '../../apiFetch.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import BestellEntwurf from './BestellEntwurf.svelte';

const physik = {
	id: 'p8',
	titel: 'Physik 8',
	isbn: '978-8',
	gesamt_bestand: 1,
	bedarf: 2,
	fehlen: 1
};
afterEach(() => {
	server.bedarf = [];
	bestellStore.recommendations = [];
	bestellStore.resetSearch();
});

// Die Trefferliste der Suche liegt über dem Bestellbedarf und schließt erst, wenn die Suche leer ist.
describe('BestellEntwurf: ein Titel aus dem Bestellbedarf', () => {
	it('kommt in den Warenkorb, und die Suche ist leer', async () => {
		server.bedarf = [physik];
		bestellStore.recommendations = [physik];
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

// Der Warenkorb ist für alle Plätze einer. Bestellt ein anderer, verlässt ihn das Buch auch hier;
// stünde der Bedarf noch auf dem Stand von vorhin, böte die Zeile es zum zweiten Mal an.
describe('BestellEntwurf: der Bestellbedarf folgt den anderen Plätzen', () => {
	const knoepfe = () => screen.queryAllByRole('button', { name: /^\d+ hinzufügen/ });

	it('was nebenan bestellt wurde, fehlt auch hier nicht mehr', async () => {
		server.bedarf = [physik];
		render(BestellEntwurf);
		await waitFor(() => expect(knoepfe()).toHaveLength(1));

		server.bedarf = [];
		leitung.sende('bestellstand');

		await waitFor(() => expect(knoepfe()).toHaveLength(0));
		expect(screen.getByText('Kein Schulbuch fehlt')).toBeTruthy();
	});

	it('beim Öffnen kommt er frisch, auch wenn von vorhin noch einer dasteht', async () => {
		bestellStore.recommendations = [physik];
		render(BestellEntwurf);
		expect(knoepfe()).toHaveLength(1);
		await waitFor(() => expect(knoepfe()).toHaveLength(0));
	});

	it('ein Signal klappt die aufgeklappte Liste nicht wieder ein', async () => {
		server.bedarf = Array.from({ length: 130 }, (_, i) => ({ ...physik, id: `p${i}` }));
		render(BestellEntwurf);
		await waitFor(() => expect(knoepfe()).toHaveLength(60));
		await fireEvent.click(screen.getByRole('button', { name: 'Weitere 70 anzeigen' }));
		expect(knoepfe()).toHaveLength(120);

		server.bedarf = server.bedarf.slice(1);
		leitung.sende('bestellstand');

		await waitFor(() => expect(screen.getByText(/^· 129 Titel/)).toBeTruthy());
		expect(knoepfe()).toHaveLength(120);
	});
});
