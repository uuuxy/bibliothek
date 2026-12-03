import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiPost: vi.fn(async () => ({
		exists: false,
		titel_id: 't-9',
		titel: 'Dunkelnacht',
		autor: 'Boie, Kirsten',
		isbn: '9783751200530',
		ist_lernmittel: false,
		schlagwort_vorschlaege: ['Krieg'],
		schlagwort_vorschlaege_neu: ['Judo']
	})),
	apiPut: vi.fn(async () => ({})),
	apiFetch: vi.fn(async (/** @type {string} */ url) =>
		url === '/api/buecher/titel/t-9/schlagworte'
			? { ok: true, json: async () => ({ id: 't-9', schlagworte: [] }) }
			: { ok: true, json: async () => [] }
	),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: {
		searchResults: [
			{ source: 'dnb', isbn: '9783751200530', titel: 'Dunkelnacht', autor: 'Boie, Kirsten' },
			{ source: 'dnb', isbn: '9783140000005', titel: 'Ohne Autor aus der DNB' },
			{ source: 'local', isbn: '9783661720018', titel: 'Kolleg Politik und Wirtschaft' }
		],
		showDropdown: true,
		searchLoading: false,
		searchQuery: '',
		suppliers: [],
		selectedSupplierId: '',
		handleSearchInput: vi.fn(),
		resetSearch: vi.fn(),
		addToCart: vi.fn(),
		preiseErfassen: true
	}
}));

import { apiPost } from '../../apiFetch.js';
import BestellSuche from './BestellSuche.svelte';
import { authStore } from '../../stores/authStore.svelte.js';

// Ein DNB-Treffer wird über POST /api/buecher/aus-isbn angelegt, und das Fenster öffnet sich
// mit dem, was die Tür zurückgibt. Seit dem 23.09.2026 gehört der Schlagwort-Vorschlag dazu
// (docs/OFFEN.md 4.20) — fällt er bei der Übergabe ans Fenster weg, ist der ganze Vorschlag
// unsichtbar, ohne dass irgendetwas scheitert.
describe('BestellSuche: ein DNB-Treffer bringt seinen Schlagwort-Vorschlag ins Fenster', () => {
	// Das Feld steht nur mit dem Recht des Katalogs da (TrefferPruefung.svelte).
	beforeEach(() => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['create_orders', 'view_books']
		});
	});
	afterEach(() => (authStore.currentUser = null));
	it('zeigt den Vorschlag der Tür im Fenster zum Übernehmen', async () => {
		const screen = render(BestellSuche);
		await fireEvent.click(screen.getByRole('button', { name: /Dunkelnacht/ }));

		expect(apiPost).toHaveBeenCalledWith('/api/buecher/aus-isbn', { isbn: '9783751200530' });
		const angebot = await screen.findByRole('button', { name: '„Krieg“ übernehmen' });
		await vi.waitFor(() => expect(/** @type {HTMLButtonElement} */ (angebot).disabled).toBe(false));
		// Die Normdatei-Wörter, die die Liste noch nicht kennt, in eigener Zeile.
		const neu = screen.getByRole('group', { name: 'Neue Schlagworte aus der DNB' });
		expect(neu.textContent).toContain('Judo');
	});
});

// Unter dem Titel stehen Autor und ISBN; fehlt der Autor, steht kein Trennpunkt vor der ISBN.
describe('BestellSuche: Autor und ISBN', () => {
	it('setzt ohne Autor keinen Trennpunkt, im Bestand wie aus der DNB', () => {
		const screen = render(BestellSuche);
		expect(screen.getByText('9783661720018')).toBeTruthy();
		expect(screen.getByText('9783140000005')).toBeTruthy();
	});
});
