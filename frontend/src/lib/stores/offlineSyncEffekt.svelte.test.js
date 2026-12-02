import 'fake-indexeddb/auto';
import { describe, it, expect, vi } from 'vitest';
import { flushSync } from 'svelte';

const netz = vi.hoisted(() => ({ offline: false, beiRueckkehr: vi.fn() }));
vi.mock('./netzLage.svelte.js', () => ({ netzLage: netz }));
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { enqueueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';

// init() läuft im Effekt der Hintergrund-Abrufe (App.svelte). Läse es dort die Zahl der wartenden
// Vorgänge, hinge der Effekt an ihr: Jeder neue Vorgang meldete ab und wieder an und schickte die
// Warteschlange sofort, auch wenn der Server gerade nicht antwortet.
describe('offlineSync im Effekt der Anmeldung', () => {
	it('hängt nicht an der Zahl der wartenden Vorgänge', async () => {
		let laeufe = 0;
		const ende = $effect.root(() => {
			$effect(() => {
				laeufe += 1;
				return offlineSync.init();
			});
		});
		flushSync();
		expect(laeufe).toBe(1);

		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'rueckgabe',
			barcode: 'B-1',
			leser_id: null,
			gescannt_am: 1
		});
		await offlineSync.zaehleNeu();
		flushSync();
		expect(offlineSync.wartendeAnzahl).toBe(1);
		expect(laeufe, 'jeder neue Vorgang meldete sonst ab und wieder an').toBe(1);
		ende();
	});
});
