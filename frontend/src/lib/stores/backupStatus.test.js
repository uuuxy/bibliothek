import { describe, it, expect, vi, afterEach } from 'vitest';
import { apiFetch } from '../apiFetch.js';
import { serverAntwort } from '../serverAntwort.js';
import { backupStatus } from './backupStatus.svelte.js';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

/** @param {'ok'|'warning'|'critical'|'aus'|'ignoriert'} status @returns {any} */
const stand = (status) => ({ last_backup_at: null, encryption_key_set: true, status });

// Der Alert über dem Inhalt erscheint genau bei Handlungsbedarf: bei Warnung und kritischem
// Stand, nicht bei „ok“, nicht bei abgeschalteter eigener Sicherung, nicht bei einem ignorierten
// Mangel und nicht vor der Antwort.
describe('backupStatus.needsAction', () => {
	afterEach(() => {
		backupStatus.data = null;
	});

	it('meldet Warnung und kritischen Stand', () => {
		for (const status of /** @type {const} */ (['warning', 'critical'])) {
			backupStatus.data = stand(status);
			expect(backupStatus.needsAction, status).toBe(true);
		}
	});

	it('schweigt bei ok, abgeschalteter Sicherung, ignoriertem Mangel und ohne Antwort', () => {
		for (const status of /** @type {const} */ (['ok', 'aus', 'ignoriert'])) {
			backupStatus.data = stand(status);
			expect(backupStatus.needsAction, status).toBe(false);
		}
		backupStatus.data = null;
		expect(backupStatus.needsAction).toBe(false);
	});
});

// Ignoriert und gleich zurückgeholt: Kommt die erste Antwort nach der zweiten, schwiege der Hinweis
// über jeder Seite, obwohl der Mangel wieder zählt.
describe('backupStatus.aktualisiere', () => {
	it('behält den jüngsten Abruf, wenn der davor später antwortet', async () => {
		/** @type {((r: any) => void)[]} */
		const antworte = [];
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => antworte.push(fertig)));
		const abrufe = [backupStatus.aktualisiere(), backupStatus.aktualisiere()];
		antworte[1](serverAntwort(200, stand('critical')));
		await abrufe[1];
		antworte[0](serverAntwort(200, stand('ignoriert')));
		await abrufe[0];
		expect(backupStatus.data?.status).toBe('critical');
		backupStatus.data = null;
	});
});
