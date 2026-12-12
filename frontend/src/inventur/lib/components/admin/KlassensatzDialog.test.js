import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../../../lib/apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(async () => ({ ok: true, status: 200, json: async () => [] })),
	apiClient: { post: vi.fn() }
}));

import { apiClient } from '../../../../lib/apiFetch.js';
import { bestaetigungStore } from '../../../../lib/stores/bestaetigung.svelte.js';
import { snackbars } from '../../../../lib/stores/snackbars.svelte.js';
import KlassensatzDialog from './KlassensatzDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});

// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
// appear in a basic dialog when the confirming action fails.“
describe('Klassensatz: Scheitern beim Speichern', () => {
	beforeEach(() => bestaetigungStore.antworten(null));

	it('nennt eine Ablehnung im Dialog „Nicht gespeichert“ und speichert auf Wunsch noch einmal', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(antwort({ error: 'Klasse unbekannt' }, false, 400));
		const onClose = vi.fn();
		const onSaved = vi.fn();
		const screen = render(KlassensatzDialog, {
			props: {
				vorhandeneGruppen: [],
				initialGroup: { className: '5c', books: [{ id: 9 }] },
				onClose,
				onSaved
			}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gespeichert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Klasse unbekannt');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onClose).not.toHaveBeenCalled();

		vi.mocked(apiClient.post).mockResolvedValue(antwort({}));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
		expect(onSaved).toHaveBeenCalledTimes(1);
		expect(apiClient.post).toHaveBeenCalledTimes(2);
	});

	// Der offene Dialog zeigt den Erfolg, indem er schließt. Nach „Abbrechen“ sagt es die Snackbar,
	// sonst hielte man die Buchliste für unverändert.
	it('meldet den Erfolg, wenn die Antwort erst nach dem Schließen kommt', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValue(new Promise((fertig) => (antworte = fertig)));
		const onClose = vi.fn();
		const onSaved = vi.fn();
		const screen = render(KlassensatzDialog, {
			props: {
				vorhandeneGruppen: [],
				initialGroup: { className: '5c', books: [{ id: 9 }] },
				onClose,
				onSaved
			}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		screen.unmount();
		antworte(antwort({}));

		await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
		expect(onClose).not.toHaveBeenCalled();
		expect(snackbars.toasts.map((t) => t.message)).toContain('Buchliste von 5c gespeichert');
	});
});

// Ein Titel des Klassensatzes ohne Exemplar im Bestand fehlt in der Titelliste. Gezählt und
// gespeichert wird er trotzdem; früher stand oben „Auswahl 5“ und darunter „noch leer“.
describe('Klassensatz: Titel ohne Exemplar', () => {
	it('zeigt ihn in der Auswahl, und er lässt sich entfernen', async () => {
		const screen = render(KlassensatzDialog, {
			props: {
				vorhandeneGruppen: [],
				initialGroup: {
					className: '05F3',
					books: [{ id: 't-ohne', title: 'Deutschbuch 5', isbn: '', coverUrl: '' }]
				}
			}
		});
		await waitFor(() => expect(screen.getByText('Deutschbuch 5')).toBeTruthy());
		expect(screen.queryByText('Deine Auswahl ist noch leer')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Buch entfernen' }));
		await waitFor(() => expect(screen.getByText('Deine Auswahl ist noch leer')).toBeTruthy());
	});
});
