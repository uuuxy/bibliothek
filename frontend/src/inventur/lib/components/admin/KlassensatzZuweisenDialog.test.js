import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiClient } from '../../../../lib/apiFetch.js';
import { bestaetigungStore } from '../../../../lib/stores/bestaetigung.svelte.js';
import { snackbars } from '../../../../lib/stores/snackbars.svelte.js';
import KlassensatzZuweisenDialog from './KlassensatzZuweisenDialog.svelte';

// „Zum Klassensatz hinzufügen“: Eine fehlende Klasse steht am Auswahlfeld, ein Scheitern beim
// Zuweisen in einem eigenen Dialog darüber.

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});

beforeEach(() => {
	bestaetigungStore.antworten(null);
	vi.mocked(apiClient.post).mockReset();
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockImplementation(async (adresse) =>
		adresse === '/api/klassen' ? antwort(['07A']) : antwort([{ className: '07A' }])
	);
});

function dialog() {
	const onAssigned = vi.fn();
	const screen = render(KlassensatzZuweisenDialog, {
		titelIds: ['t1'],
		onClose: vi.fn(),
		onAssigned
	});
	return { screen, onAssigned };
}

describe('KlassensatzZuweisenDialog', () => {
	// M3, Dialogs: „Errors about the dialog fields should always appear inline where they occur.“
	it('sagt am Auswahlfeld, dass die Klasse fehlt, und schickt nichts', async () => {
		const { screen } = dialog();
		await fireEvent.click(screen.getByRole('button', { name: 'Zuweisen' }));

		const feld = screen.getByRole('combobox', { name: 'Klasse' });
		expect(screen.getByRole('alert').textContent).toBe('Bitte eine Klasse wählen');
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(apiClient.post).not.toHaveBeenCalled();

		await fireEvent.click(feld);
		await fireEvent.click(await screen.findByRole('option', { name: '07A' }));
		expect(screen.queryByRole('alert')).toBeNull();
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('nennt eine Ablehnung des Servers im Dialog „Nicht zugewiesen“ und weist auf Wunsch noch einmal zu', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(antwort({ error: 'Klasse gesperrt' }, false, 409));
		const { screen, onAssigned } = dialog();
		await fireEvent.click(screen.getByRole('combobox', { name: 'Klasse' }));
		await fireEvent.click(await screen.findByRole('option', { name: '07A' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Zuweisen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht zugewiesen'));
		expect(bestaetigungStore.anfrage?.text).toBe('Klasse gesperrt');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(screen.queryByRole('alert')).toBeNull();

		vi.mocked(apiClient.post).mockResolvedValue(antwort({}));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onAssigned).toHaveBeenCalledTimes(1));
		expect(apiClient.post).toHaveBeenCalledTimes(2);
	});

	// Eine späte Antwort trifft nur den Dialog, aus dem sie kam (ui/dialogAnfrage.svelte.js): Ein
	// inzwischen neu geöffneter bleibt offen.
	it('schließt nach einer Antwort, die erst nach dem Schließen kommt, keinen anderen Dialog', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValue(new Promise((fertig) => (antworte = fertig)));
		const { screen, onAssigned } = dialog();
		await fireEvent.click(screen.getByRole('combobox', { name: 'Klasse' }));
		await fireEvent.click(await screen.findByRole('option', { name: '07A' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Zuweisen' }));
		await waitFor(() => expect(apiClient.post).toHaveBeenCalled());

		screen.unmount();
		antworte(antwort({}));
		await new Promise((weiter) => setTimeout(weiter, 0));
		expect(onAssigned).not.toHaveBeenCalled();
		// Zugewiesen ist trotzdem: Ohne den Satz hielte man es nach „Abbrechen“ für nicht geschehen.
		expect(snackbars.toasts.map((t) => t.message)).toContain('1 Buch der Klasse 07A zugewiesen');
	});
});
