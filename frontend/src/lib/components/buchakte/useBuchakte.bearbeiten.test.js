import { describe, it, expect, vi } from 'vitest';
import { useBuchakte } from './useBuchakte.svelte.js';
import { apiFetch } from '../../apiFetch.js';
import { appState, beginneKatalogVorn } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

// „Titel bearbeiten“ öffnet die Maske der Titel-Verwaltung. Geht sie zu, steht wieder diese Akte da;
// dafür muss die Maske wissen, aus welcher sie kam.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

/** @param {any} body */
const ok = (body) => ({ ok: true, json: async () => body });

describe('useBuchakte.bearbeiteTitel', () => {
	it('öffnet die Maske und merkt sich die Akte', async () => {
		vi.mocked(apiFetch).mockImplementation(
			async (/** @type {any} */ url) =>
				/** @type {any} */ (
					ok(String(url).startsWith('/api/books/') ? { id: 'A', title: 'Titel A' } : [])
				)
		);
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		beginneKatalogVorn();
		uiStore.verlasseOhneRueckfrage('book_detail');
		const akte = useBuchakte();
		await akte.ladeAlles('A');

		akte.bearbeiteTitel();

		expect(appState.maskeAus).toEqual({ reiter: 'catalog', ausAkte: true, akte: 'A' });
		expect([uiStore.activeTab, appState.katalogReiter, appState.bookToEdit?.id]).toEqual([
			'media_catalog',
			'admin',
			'A'
		]);
		authStore.currentUser = null;
	});
});
