import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { put: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import ExemplarEigentumDialog from './ExemplarEigentumDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPut = apiClient.put;

// Das Eigentum markierter Exemplare (docs/OFFEN.md 4.24, Stufe 3). Zwei Fehler wären teuer:
// eine Änderung ohne Grund (sie wirkt auf Etikett, Bestandsbücher und Schadensersatz, und
// niemand wüsste später, warum) und „Vorgabe" als Wort statt als leerer Wert an den Server.

const aendern = (/** @type {any} */ getByRole) => getByRole('button', { name: 'Eigentum ändern' });
// Der rohe DOM-Text trägt zwischen zwei Ausdrücken einen Umbruch; der Browser zeigt ein Leerzeichen.
const text = (/** @type {any} */ getByRole) =>
	(getByRole('dialog').textContent || '').replace(/\s+/g, ' ');

describe('ExemplarEigentumDialog', () => {
	beforeEach(() => {
		vi.mocked(apiPut).mockReset();
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2 }));
		bestaetigungStore.antworten(null);
	});

	// Ohne Auswahl ist keine Wahl getroffen: gesperrt. Ein fehlender Grund sperrt nicht; der
	// Klick nennt ihn am Feld, führt dorthin und schickt nichts.
	it('sperrt bis zur Auswahl und nennt einen fehlenden Grund beim Klick', async () => {
		const { getByRole, getByLabelText, getByText } = render(ExemplarEigentumDialog, {
			open: true,
			exemplarIds: ['e1', 'e2'],
			onclose: () => {},
			onGeaendert: () => {}
		});
		expect(text(getByRole)).toContain('Gilt für 2 Exemplare');
		expect(aendern(getByRole).disabled).toBe(true);

		await fireEvent.click(getByLabelText('Land'));
		expect(aendern(getByRole).disabled).toBe(false);

		const feld = getByLabelText(/Grund der Änderung/);
		await fireEvent.input(feld, { target: { value: '   ' } });
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		await fireEvent.click(aendern(getByRole));
		expect(getByText('Bitte den Grund der Änderung eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(apiPut).not.toHaveBeenCalled();
	});

	it('schickt Kennungen, Eigentum und getrimmten Grund und lädt danach neu', async () => {
		const onGeaendert = vi.fn();
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = render(ExemplarEigentumDialog, {
			open: true,
			exemplarIds: ['e1', 'e2'],
			onclose,
			onGeaendert
		});
		await fireEvent.click(getByLabelText('Schulträger'));
		await fireEvent.input(getByLabelText(/Grund der Änderung/), {
			target: { value: '  aus Mitteln des Kreises  ' }
		});
		await fireEvent.click(aendern(getByRole));

		expect(apiPut).toHaveBeenCalledWith('/api/exemplare/eigentum', {
			exemplar_ids: ['e1', 'e2'],
			eigentum: 'schultraeger',
			grund: 'aus Mitteln des Kreises'
		});
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(onGeaendert.mock.calls).toEqual([[['e1', 'e2']]]);
	});

	it('schickt „Vorgabe" als leeres Eigentum', async () => {
		const { getByRole, getByLabelText } = render(ExemplarEigentumDialog, {
			open: true,
			exemplarIds: ['e1'],
			onclose: () => {},
			onGeaendert: () => {}
		});
		expect(text(getByRole)).toContain('Gilt für 1 Exemplar');
		await fireEvent.click(getByLabelText('Vorgabe'));
		await fireEvent.input(getByLabelText(/Grund der Änderung/), {
			target: { value: 'irrtümlich gesetzt' }
		});
		await fireEvent.click(aendern(getByRole));

		expect(vi.mocked(apiPut).mock.calls[0][1]).toEqual({
			exemplar_ids: ['e1'],
			eigentum: '',
			grund: 'irrtümlich gesetzt'
		});
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('nennt eine Ablehnung im Dialog „Nicht geändert“ und ändert auf Wunsch noch einmal', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ error: 'Exemplar ausgesondert' }, false, 409));
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = render(ExemplarEigentumDialog, {
			open: true,
			exemplarIds: ['e1'],
			onclose,
			onGeaendert: vi.fn()
		});
		await fireEvent.click(getByLabelText('Schulträger'));
		await fireEvent.input(getByLabelText(/Grund der Änderung/), { target: { value: 'Kreis' } });
		await fireEvent.click(aendern(getByRole));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht geändert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Exemplar ausgesondert');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onclose).not.toHaveBeenCalled();

		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 1 }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPut).toHaveBeenCalledTimes(2);
	});
});
