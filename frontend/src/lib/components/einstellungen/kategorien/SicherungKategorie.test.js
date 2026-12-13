import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import SicherungKategorie from './SicherungKategorie.svelte';
import { speichereKategorie } from '../einstellungenSpeichern.js';
import { authStore } from '../../../stores/authStore.svelte.js';
import { backupStatus } from '../../../stores/backupStatus.svelte.js';

// Der Schalter der eigenen Nachtsicherung: Vorgabe aus, gespeichert wird „sicherung_an“ mit dem
// Stand beim Öffnen wie in jeder Kategorie (einstellungenSpeichern.js).
vi.mock('../einstellungenSpeichern.js', async (original) => ({
	.../** @type {any} */ (await original()),
	speichereKategorie: vi.fn()
}));

describe('SicherungKategorie', () => {
	beforeEach(() => {
		vi.mocked(speichereKategorie).mockReset();
	});

	it('steht ohne gespeicherte Einstellung auf aus und speichert das Einschalten', async () => {
		const { getByRole } = render(SicherungKategorie, { daten: {} });
		const schalter = getByRole('switch', { name: 'Nächtliche Sicherung umschalten' });
		expect(schalter.getAttribute('aria-checked')).toBe('false');

		await fireEvent.click(schalter);
		await fireEvent.click(getByRole('button', { name: 'Sicherung speichern' }));

		expect(speichereKategorie).toHaveBeenCalledWith(
			expect.objectContaining({ geladen: { sicherung_an: false }, felder: { sicherung_an: true } })
		);
	});

	it('zeigt eine eingeschaltete Sicherung als an', () => {
		const { getByRole } = render(SicherungKategorie, { daten: { sicherung_an: true } });
		expect(
			getByRole('switch', { name: 'Nächtliche Sicherung umschalten' }).getAttribute('aria-checked')
		).toBe('true');
	});

	// Den Stand der Sicherung liest nur, wer den Systemzustand ansehen darf: Ohne das Recht käme
	// nach jedem Speichern eine Ablehnung.
	it.each([
		[['manage_settings'], 0],
		[['manage_settings', 'view_system_status'], 1]
	])('holt nach dem Speichern mit %j den Stand %i-mal', async (permissions, mal) => {
		const vorher = authStore.currentUser;
		const hole = vi.spyOn(backupStatus, 'aktualisiere').mockResolvedValue(undefined);
		vi.mocked(speichereKategorie).mockImplementation(async ({ onSaved }) => {
			await onSaved?.();
			return true;
		});
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		try {
			const { getByRole } = render(SicherungKategorie, { daten: {} });
			await fireEvent.click(getByRole('switch', { name: 'Nächtliche Sicherung umschalten' }));
			await fireEvent.click(getByRole('button', { name: 'Sicherung speichern' }));
			await vi.waitFor(() => expect(speichereKategorie).toHaveBeenCalledOnce());
			expect(hole).toHaveBeenCalledTimes(mal);
		} finally {
			authStore.currentUser = vorher;
			hole.mockRestore();
		}
	});
});
