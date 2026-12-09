import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { useLeserakte } from './useLeserakte.svelte.js';
import SchadenMeldenDialog from './SchadenMeldenDialog.svelte';

// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
// appear in a basic dialog when the confirming action fails.“ Die Meldung nennt ihren Grund dem
// Dialog, der Dialog sagt ihn in „Nicht gemeldet“ und bleibt mit den Eingaben stehen.
const buch = { id: 'e1', ausleihe_id: 'a1', titel: 'Momo', barcode_id: 'B-1', ohneForderung: true };

beforeEach(() => {
	vi.clearAllMocks();
	bestaetigungStore.antworten(null);
});

describe('Schaden melden scheitert', () => {
	it('liefert den Grund des Servers, ohne Snackbar, und der Dialog bleibt offen', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			serverAntwort(409, { error: 'Ausleihe ist schon beendet' })
		);
		const st = useLeserakte();
		st.oeffneSchaden(buch);
		expect(await st.meldeSchaden('A', 'nass', 0, 'beschaedigt')).toBe('Ausleihe ist schon beendet');
		expect(st.schadenOffen).toBe(true);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('nennt ohne Netz den Netzwerkfehler', async () => {
		vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));
		const st = useLeserakte();
		st.oeffneSchaden(buch);
		expect(await st.meldeSchaden('A', 'nass', 0, 'beschaedigt')).toBe(
			'Netzwerkfehler beim Melden des Schadens'
		);
	});

	it('nennt den Grund im Dialog „Nicht gemeldet“ und meldet auf Wunsch noch einmal', async () => {
		const onSubmit = vi.fn(async () => 'Ausleihe ist schon beendet');
		const screen = render(SchadenMeldenDialog, { ausleihe: buch, onCancel: vi.fn(), onSubmit });
		await fireEvent.click(screen.getByText('Melden'));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gemeldet'));
		expect(bestaetigungStore.anfrage?.text).toBe('Ausleihe ist schon beendet');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');

		onSubmit.mockResolvedValue('');
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(2));
		expect(onSubmit).toHaveBeenLastCalledWith('Verloren', 0, 'nicht_zurueckgegeben');
	});
});
