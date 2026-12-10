import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => Response.json([])),
	apiGet: vi.fn(async () => []),
	apiClient: { post: vi.fn() }
}));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// Kommt die Antwort zum ersten Leser erst, nachdem „Leser anlegen“ zu- und wieder aufging, lädt
// die Liste neu; der Dialog für den nächsten bleibt mit seinen Eingaben offen.
describe('Leserdatei: eine späte Antwort beim Anlegen', () => {
	const vorher = authStore.currentUser;
	afterEach(() => (authStore.currentUser = vorher));

	it('lädt die Liste neu und schließt den wieder geöffneten Dialog nicht', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		render(Schuelerdatei);
		const oeffnen = async () =>
			fireEvent.click(await screen.findByRole('button', { name: 'Leser anlegen' }));
		const dialog = () => screen.queryByRole('heading', { name: 'Leser anlegen' });

		await oeffnen();
		await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Lehrkraft' }));
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Anna' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Beispiel' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'anna.beispiel@schule.invalid' }
		});
		await fireEvent.click(screen.getByText('Speichern'));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(dialog()).toBeNull();
		await oeffnen();
		expect(dialog()).toBeTruthy();

		const abrufe = vi.mocked(apiFetch).mock.calls.length;
		antworte({ ok: true, json: async () => ({ status: 'success' }) });
		await waitFor(() => expect(vi.mocked(apiFetch).mock.calls.length).toBeGreaterThan(abrufe));
		expect(dialog()).toBeTruthy();
	});
});
