import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { put: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient, FRIST_MAILVERSAND_MS } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import BestellMittelDialog from './BestellMittelDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPut = apiClient.put;

// Ein unveränderter Topf ist noch keine Wahl: gesperrt. Ein fehlender Grund sperrt nicht; der
// Klick nennt ihn am Feld, führt dorthin und schickt nichts.
describe('BestellMittelDialog', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiPut).mockResolvedValue(antwort({}));
	});

	const dialog = (onclose = () => {}) =>
		render(BestellMittelDialog, {
			open: true,
			bestellungId: 'b1',
			aktuell: 'land',
			onclose,
			onAktualisieren: () => {}
		});

	it('sperrt den unveränderten Topf und nennt einen fehlenden Grund beim Klick', async () => {
		const { getByRole, getByLabelText, getByText } = dialog();
		const knopf = /** @type {HTMLButtonElement} */ (getByRole('button', { name: 'Topf ändern' }));
		expect(knopf.disabled).toBe(true);

		await fireEvent.click(getByLabelText('Spende · ohne Topf'));
		expect(knopf.disabled).toBe(false);
		const feld = getByLabelText(/Grund der Korrektur/);
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		await fireEvent.click(knopf);
		expect(getByText('Bitte den Grund der Korrektur eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(apiPut).not.toHaveBeenCalled();
	});

	it('schickt den neuen Topf mit getrimmtem Grund', async () => {
		const { getByRole, getByLabelText } = dialog();
		await fireEvent.click(getByLabelText('Spende · ohne Topf'));
		await fireEvent.input(getByLabelText(/Grund der Korrektur/), {
			target: { value: '  Spende des Fördervereins ' }
		});
		await fireEvent.click(getByRole('button', { name: 'Topf ändern' }));
		await waitFor(() =>
			expect(apiPut).toHaveBeenCalledWith(
				'/api/bestellungen/b1/mittel',
				{ mittel: 'spende', grund: 'Spende des Fördervereins' },
				{ timeoutMs: FRIST_MAILVERSAND_MS }
			)
		);
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('nennt eine Ablehnung im Dialog „Nicht geändert“ und ändert auf Wunsch noch einmal', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ error: 'Bestellung storniert' }, false, 409));
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = dialog(onclose);
		await fireEvent.click(getByLabelText('Spende · ohne Topf'));
		await fireEvent.input(getByLabelText(/Grund der Korrektur/), { target: { value: 'Spende' } });
		await fireEvent.click(getByRole('button', { name: 'Topf ändern' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht geändert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Bestellung storniert');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onclose).not.toHaveBeenCalled();

		vi.mocked(apiPut).mockResolvedValue(antwort({}));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPut).toHaveBeenCalledTimes(2);
	});
});
