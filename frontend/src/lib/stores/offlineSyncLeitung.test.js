import 'fake-indexeddb/auto';
import { it, expect, vi } from 'vitest';

/** Wer auf ein Zeichen der Live-Leitung wartet. @type {{ name: string, handler: () => void }[]} */
const zuhoerer = vi.hoisted(() => []);
vi.mock('../liveEvents.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	abonniere: (/** @type {string} */ name, /** @type {() => void} */ handler) =>
		zuhoerer.push({ name, handler })
}));
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiClient } from '../apiFetch.js';
import { enqueueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';
import { serverAntwort } from '../serverAntwort.js';

// War nur der Server weg, bleibt der Browser „online“ und meldet keine Rückkehr. Die Live-Leitung
// baut sich nach Sekunden wieder auf; bis zum nächsten Minutentakt stünde ein Buch an einer anderen
// Theke noch falsch.
it('sendet, was wartet, wenn sich die Live-Leitung wieder meldet, und schweigt nach dem Abmelden', async () => {
	vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { ergebnisse: [] }));
	const leitungSteht = () => {
		for (const { name, handler } of zuhoerer) if (name === 'connected') handler();
	};
	/** @param {number} male */
	const gesendet = async (male) => {
		await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(male));
		await vi.waitFor(() => expect(offlineSync.gleichtAb).toBe(false));
	};
	await enqueueOfflineAction({
		id: crypto.randomUUID(),
		art: 'rueckgabe',
		barcode: 'B-1',
		leser_id: null,
		gescannt_am: 1
	});
	const abmelden = offlineSync.init();
	await vi.waitFor(() => expect(offlineSync.wartendeAnzahl).toBe(1));

	leitungSteht();
	await gesendet(1);

	abmelden();
	leitungSteht();
	await new Promise((fertig) => setTimeout(fertig, 20));
	expect(apiClient.post, 'abgemeldet keine Anfrage').toHaveBeenCalledOnce();
});
