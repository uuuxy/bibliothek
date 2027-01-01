import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, waitFor } from '@testing-library/svelte';
import LieferantenKategorie from './LieferantenKategorie.svelte';
import { apiGet } from '../../../apiFetch.js';
import { authStore } from '../../../stores/authStore.svelte.js';
import { bestellStore } from '../../../stores/bestellStore.svelte.js';

vi.mock('../../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn()
}));

const SATZ = /braucht zusätzlich das Recht „Bestellungen anzeigen“/;

/** @param {string[]} rechte */
function melde(rechte) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
}

beforeEach(() => {
	vi.mocked(apiGet).mockReset();
	vi.mocked(apiGet).mockResolvedValue([]);
});

afterEach(cleanup);

// Die Kategorie öffnet mit manage_suppliers, die Liste steht hinter view_orders: Ohne das Recht kam
// bei jedem Öffnen eine Ablehnung, und die Seite zeigte „Lieferanten nicht geladen".
describe('LieferantenKategorie nach Rechten', () => {
	it('fragt ohne view_orders nichts ab und nennt das fehlende Recht', () => {
		melde(['manage_suppliers']);
		const screen = render(LieferantenKategorie);

		expect(screen.getByText(SATZ)).toBeTruthy();
		expect(apiGet).not.toHaveBeenCalled();
	});

	it('lädt mit view_orders die Liste', async () => {
		melde(['manage_suppliers', 'view_orders']);
		const screen = render(LieferantenKategorie);

		expect(screen.queryByText(SATZ)).toBeNull();
		await waitFor(() => expect(apiGet).toHaveBeenCalledWith('/api/lieferanten'));
	});

	it('sagt erst mit der Antwort, dass es keine Lieferanten gibt', async () => {
		melde(['manage_suppliers', 'view_orders']);
		bestellStore.nichtGeladen = {};
		/** @type {(liste: any[]) => void} */
		let antworte = () => {};
		vi.mocked(apiGet).mockReturnValue(new Promise((fertig) => (antworte = fertig)));
		const screen = render(LieferantenKategorie);
		expect(screen.getByRole('progressbar', { name: 'Lieferanten laden' })).toBeTruthy();
		expect(screen.queryByText('Keine Lieferanten angelegt')).toBeNull();

		antworte([]);
		await waitFor(() => expect(screen.getByText('Keine Lieferanten angelegt')).toBeTruthy());
		expect(screen.queryByRole('progressbar')).toBeNull();
	});
});
