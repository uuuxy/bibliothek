import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// Das echte Modul bleibt, weil authStore beim Laden einen Haken darin anmeldet.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

import LeserLoeschenDialog from './LeserLoeschenDialog.svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { apiFetch } from '../../apiFetch.js';

// In der Akte gilt dieselbe Regel wie in der Liste „Ehemalige“: Ein Ehemaliger mit Büchern geht nur
// mit dem eigenen Kästchen in den Papierkorb, die Bücher als Verlust; das Kästchen verlangt
// „Leser endgültig löschen“. Ein Aktiver mit Büchern lässt sich weiter nicht löschen.
const ida = {
	id: '11111111-1111-1111-1111-111111111111',
	vorname: 'Ida',
	nachname: 'Birke',
	art: 'schueler',
	ist_abgaenger: true,
	entliehene_buecher: [{}, {}]
};

/** @param {any} leser */
const zeige = (leser) =>
	render(LeserLoeschenDialog, { open: true, leser, onclose: () => {}, onsuccess: vi.fn() });

describe('LeserLoeschenDialog: Ehemalige mit Büchern', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		authStore.currentUser = {
			rolle: 'leitung',
			permissions: ['delete_students', 'manage_students_admin']
		};
	});

	it('löscht erst mit dem Häkchen und bucht die Bücher als Verlust', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ im_papierkorb: [ida.id], geblieben: [] })
			})
		);
		const screen = zeige(ida);
		expect(screen.getByText('Noch ausgeliehen: 2 Bücher')).toBeTruthy();
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'In den Papierkorb' })
		);
		expect(knopf.disabled).toBe(true);

		await fireEvent.click(
			screen.getByLabelText('Auch diesen Eintrag löschen und die 2 Bücher als Verlust ausbuchen')
		);
		await fireEvent.click(knopf);
		await waitFor(() => expect(apiFetch).toHaveBeenCalled());
		const [url, optionen] = /** @type {any} */ (vi.mocked(apiFetch).mock.calls[0]);
		expect(url).toBe('/api/schueler');
		expect(JSON.parse(optionen.body)).toEqual({ ids: [ida.id], verlust: true });
	});

	it('nennt ein Gerät ein Gerät, nicht ein Buch', () => {
		const screen = zeige({ ...ida, entliehene_buecher: [{ ist_geraet: true }] });
		expect(screen.getByText('Noch ausgeliehen: 1 Gerät')).toBeTruthy();
		expect(
			screen.getByLabelText('Auch diesen Eintrag löschen und das Gerät als Verlust ausbuchen')
		).toBeTruthy();
	});

	// Was ein Kollege nicht zurückgibt, hielte seinen Eintrag sonst für immer fest.
	it('bietet das Kästchen auch beim ehemaligen Kollegen an', () => {
		const screen = zeige({ ...ida, art: 'lehrkraft' });
		expect(screen.queryByRole('alert')).toBeNull();
		expect(
			screen.getByLabelText('Auch diesen Eintrag löschen und die 2 Bücher als Verlust ausbuchen')
		).toBeTruthy();
	});

	it('sperrt das Kästchen ohne „Leser endgültig löschen“ und nennt das Recht', () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['delete_students'] };
		const screen = zeige(ida);
		expect(/** @type {HTMLInputElement} */ (screen.getByRole('checkbox')).disabled).toBe(true);
		expect(screen.getByText('Nur mit dem Recht „Leser endgültig löschen“')).toBeTruthy();
	});

	it('lässt einen Aktiven mit Büchern weiter nicht löschen', () => {
		const screen = zeige({ ...ida, ist_abgaenger: false });
		expect(screen.getByRole('alert').textContent).toContain('Löschen nicht möglich');
		expect(screen.queryByRole('checkbox')).toBeNull();
	});

	// Eine unbezahlte Forderung hält jeden Eintrag zurück, auch den Ehemaligen mit Kästchen und den
	// Leser ohne Bücher: Der Dialog sagt es, statt einen Knopf anzubieten, den der Server abweist.
	it('nennt eine unbezahlte Forderung, bevor jemand löscht', () => {
		for (const leser of [
			{ ...ida, has_open_damages: true },
			{ ...ida, ist_abgaenger: false, entliehene_buecher: [], has_open_damages: true }
		]) {
			const screen = zeige(leser);
			expect(screen.getByRole('alert').textContent).toContain('unbezahlte Forderungen');
			expect(screen.queryByRole('checkbox')).toBeNull();
			expect(screen.queryByRole('button', { name: 'In den Papierkorb' })).toBeNull();
			screen.unmount();
		}
	});
});
