import 'fake-indexeddb/auto';
import { it, expect, vi } from 'vitest';

vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { enqueueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';

// Auf der Anmeldeseite und bei einem Konto ohne Theken-Recht läuft nur beobachte(), nie init(). Was
// wartet, liegt auch dann nur auf diesem Rechner, und sichern kann es jeder.
it('warnt vor dem Schließen, sobald das Fenster zählt, was wartet', async () => {
	await enqueueOfflineAction({
		id: crypto.randomUUID(),
		art: 'rueckgabe',
		barcode: 'B-1',
		leser_id: null,
		gescannt_am: 1
	});
	offlineSync.beobachte();
	await vi.waitFor(() => expect(offlineSync.wartendeAnzahl).toBe(1));

	const ereignis = new Event('beforeunload', { cancelable: true });
	window.dispatchEvent(ereignis);
	expect(ereignis.defaultPrevented).toBe(true);
});
