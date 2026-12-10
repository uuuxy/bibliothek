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
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// „Leser anlegen“ öffnet die Seite „Stammdaten bearbeiten“ leer, statt eines Fensters über der
// Liste (M3 Dialogs: „Use dialogs for prompts that block an app’s normal operation“; Anlegen ist
// keine Rückfrage). Nach dem Speichern steht die Akte des neuen Lesers da.
describe('Leserdatei: Leser anlegen', () => {
	const vorher = authStore.currentUser;
	afterEach(() => {
		authStore.currentUser = vorher;
		for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
		bestaetigungStore.antworten(null);
		vi.clearAllMocks();
	});

	/** Öffnet die Seite und füllt eine Lehrkraft aus. */
	async function lehrkraftEintragen() {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(Schuelerdatei);
		await fireEvent.click(await screen.findByRole('button', { name: 'Leser anlegen' }));
		await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Lehrkraft' }));
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Anna' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Beispiel' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail *'), {
			target: { value: 'anna.beispiel@schule.invalid' }
		});
	}
	const liste = () => screen.queryByRole('searchbox', { name: 'Leser suchen' });
	const aktenAbruf = () =>
		vi.mocked(apiFetch).mock.calls.some(([pfad]) => pfad === '/api/schueler/neu-1');

	it('zeigt die Seite statt der Liste, und „Zurück“ führt ohne Eingabe zur Liste', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		render(Schuelerdatei);
		await fireEvent.click(await screen.findByRole('button', { name: 'Leser anlegen' }));
		expect(screen.getByRole('heading', { name: 'Schüler anlegen' })).toBeTruthy();
		expect(liste()).toBeNull();
		expect(screen.queryByRole('dialog')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(liste()).toBeTruthy();
	});

	it('öffnet nach dem Speichern die Akte des neuen Lesers', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			/** @type {any} */ ({ ok: true, json: async () => ({ status: 'success', id: 'neu-1' }) })
		);
		await lehrkraftEintragen();
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		await waitFor(() => expect(aktenAbruf()).toBe(true));
		expect(screen.queryByRole('heading', { name: 'Lehrkraft anlegen' })).toBeNull();
	});

	// Wer vor der Antwort zur Liste zurückgeht, bleibt dort; dass der Leser trotzdem entstand,
	// sagt die Snackbar (ui/dialogAnfrage).
	it('bleibt nach einer späten Antwort bei der Liste und meldet den neuen Leser', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		await lehrkraftEintragen();
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(liste()).toBeTruthy());

		antworte({ ok: true, json: async () => ({ status: 'success', id: 'neu-1' }) });
		await waitFor(() =>
			expect(snackbars.toasts.map((t) => t.message)).toContain('Anna Beispiel ist angelegt')
		);
		expect(aktenAbruf()).toBe(false);
		expect(liste()).toBeTruthy();
	});
});
