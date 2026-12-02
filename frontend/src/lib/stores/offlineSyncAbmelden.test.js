import 'fake-indexeddb/auto';
import { describe, it, expect, vi } from 'vitest';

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

import { apiClient } from '../apiFetch.js';
import { enqueueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';
import { serverAntwort } from '../serverAntwort.js';

// Ohne Anmeldung ruhen Uhr und Rückkehr des Netzes: Ohne Sitzung käme nur 401, und das Band nennte
// dem nächsten Konto „diese Anmeldung darf an der Theke nicht buchen“. Mit der nächsten Anmeldung
// gilt die Ablehnung nicht mehr, und was wartet, geht gleich hinaus.
describe('offlineSync zwischen zwei Anmeldungen', () => {
	it('fragt abgemeldet nicht an und sendet mit der nächsten Anmeldung', async () => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		try {
			await enqueueOfflineAction({
				id: crypto.randomUUID(),
				art: 'rueckgabe',
				barcode: 'B-1',
				leser_id: null,
				gescannt_am: 1
			});
			const abmelden = offlineSync.init();
			await vi.waitFor(() => expect(offlineSync.wartendeAnzahl).toBe(1));

			// Die Sitzung des ersten Kontos ist abgelaufen: Seine letzte Runde bekommt 401.
			vi.mocked(apiClient.post).mockResolvedValue(
				serverAntwort(401, { error: 'Nicht angemeldet' })
			);
			vi.advanceTimersByTime(60000);
			await vi.waitFor(() => expect(offlineSync.abgelehnt?.status).toBe(401));
			abmelden();

			vi.advanceTimersByTime(60000);
			netz.beiRueckkehr.mock.calls[0][0]();
			await new Promise((fertig) => setTimeout(fertig, 20));
			expect(apiClient.post, 'abgemeldet keine Anfrage').toHaveBeenCalledTimes(1);

			vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { ergebnisse: [] }));
			offlineSync.init();
			expect(offlineSync.abgelehnt, 'die Ablehnung galt dem vorigen Konto').toBeNull();
			await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(2));
		} finally {
			vi.useRealTimers();
		}
	});
});
