import { describe, it, expect, vi, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';
import BackupStatusBadge from './BackupStatusBadge.svelte';
import { backupStatus } from '../../stores/backupStatus.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(() => new Promise(() => {}))
}));

afterEach(() => {
	backupStatus.data = null;
});

/** @param {'ok'|'critical'|'ignoriert'} status @returns {any} */
const stand = (status) => ({ last_backup_at: null, encryption_key_set: false, status });

// Die Zeile bestätigt mit einem Haken, dass die Sicherung läuft. Ein ignorierter Mangel ist keiner,
// der behoben ist: Mit Haken davor stünde dort „Backup-Verschlüsselungs-Key fehlt“ in Grün.
describe('BackupStatusBadge bei einem ignorierten Mangel', () => {
	it('zeigt weder Haken noch Punkt', () => {
		backupStatus.data = stand('ignoriert');
		expect(render(BackupStatusBadge).container.textContent?.trim()).toBe('');
		expect(render(BackupStatusBadge, { collapsed: true }).container.textContent?.trim()).toBe('');
	});

	it('Gegenprobe: ein Mangel, den niemand ignoriert, steht eingeklappt als Punkt da', () => {
		backupStatus.data = stand('critical');
		expect(render(BackupStatusBadge, { collapsed: true }).container.textContent).toContain(
			'Backup-Verschlüsselungs-Key fehlt'
		);
	});
});
