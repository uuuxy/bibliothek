import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { put: vi.fn() },
	apiFetch: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import ExemplarStandortDialog from './ExemplarStandortDialog.svelte';

// Der Standort markierter Exemplare. Was hier schiefgehen kann: eine
// Änderung ohne Wahl (ein leeres Feld löschte den Standort aller markierten Exemplare),
// „entfernen" als Wort statt als leerer Wert an den Server, und ein Scan ins offene Feld,
// der zum Standort würde.

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPut = apiClient.put;
const aendern = (/** @type {any} */ getByRole) => getByRole('button', { name: 'Standort ändern' });
const feld = (/** @type {any} */ getByLabelText) =>
	/** @type {HTMLInputElement} */ (getByLabelText('Standort'));

/** @param {any} [zusatz] */
const dialog = (zusatz = {}) =>
	render(ExemplarStandortDialog, {
		open: true,
		exemplarIds: ['e1', 'e2'],
		onclose: () => {},
		onGeaendert: () => {},
		...zusatz
	});

describe('ExemplarStandortDialog', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2 }));
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{ standort: 'Lehrerschrank', anzahl: 3 },
					{ standort: 'Bibliothek, Regal 3B', anzahl: 1 }
				]
			})
		);
	});

	// Der Knopf bleibt bedienbar: Ohne Standort und ohne „Standort entfernen" nennt der Klick das
	// Feld und schickt nichts.
	it('nennt ohne Standort beim Klick das Feld, bis ein Standort oder „Standort entfernen" gewählt ist', async () => {
		const fehler = 'Bitte einen Standort eintragen oder „Standort entfernen“ wählen';
		const { getByRole, getByLabelText, queryByText } = dialog();
		expect(getByRole('dialog').textContent).toContain('Gilt für 2 Exemplare');
		expect(feld(getByLabelText).value).toBe('');
		expect(aendern(getByRole).disabled).toBe(false);
		expect(queryByText(fehler)).toBeNull();

		await fireEvent.input(feld(getByLabelText), { target: { value: '   ' } });
		await fireEvent.click(aendern(getByRole));
		expect(queryByText(fehler)).toBeTruthy();
		expect(feld(getByLabelText).getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld(getByLabelText)));

		await fireEvent.input(feld(getByLabelText), { target: { value: 'Lehrerschrank' } });
		expect(queryByText(fehler)).toBeNull();

		await fireEvent.input(feld(getByLabelText), { target: { value: '' } });
		expect(queryByText(fehler)).toBeTruthy();

		await fireEvent.click(getByLabelText('Standort entfernen'));
		expect(queryByText(fehler)).toBeNull();
		expect(feld(getByLabelText).disabled).toBe(true);
		expect(apiPut).not.toHaveBeenCalled();
	});

	it('schickt Kennungen und getrimmten Standort und lädt danach neu', async () => {
		const stellen = [{ id: 'e1', signatur: 'Tie / Bei', standort: 'Bibliothek, Regal 3B' }];
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2, exemplare: stellen }));
		const onGeaendert = vi.fn();
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = dialog({ onclose, onGeaendert });
		await fireEvent.input(feld(getByLabelText), { target: { value: '  Bibliothek, Regal 3B ' } });
		await fireEvent.click(aendern(getByRole));

		expect(apiPut).toHaveBeenCalledWith('/api/exemplare/standort', {
			exemplar_ids: ['e1', 'e2'],
			standort: 'Bibliothek, Regal 3B'
		});
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		// Der Bücherstapel zeigt damit die neuen Werte, ohne die Bücher noch einmal zu holen.
		expect(onGeaendert.mock.calls).toEqual([[['e1', 'e2'], stellen]]);
		expect(snackbars.addToast).toHaveBeenCalledWith('Standort geändert: 2 Exemplare', 'success');
	});

	it('schickt „entfernen" als leeren Standort, auch wenn im Feld noch etwas steht', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 1 }));
		const { getByRole, getByLabelText } = dialog({ exemplarIds: ['e1'] });
		expect(getByRole('dialog').textContent).toContain('Gilt für 1 Exemplar');
		await fireEvent.input(feld(getByLabelText), { target: { value: 'Keller' } });
		await fireEvent.click(getByLabelText('Standort entfernen'));
		await fireEvent.click(aendern(getByRole));

		expect(vi.mocked(apiPut).mock.calls[0][1]).toEqual({ exemplar_ids: ['e1'], standort: '' });
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Standort entfernt: 1 Exemplar', 'success')
		);
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('bleibt nach einem Fehler des Servers offen und nennt ihn im Dialog „Nicht geändert“', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ error: 'Exemplar nicht gefunden' }, false, 404));
		const onGeaendert = vi.fn();
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = dialog({ onclose, onGeaendert });
		await fireEvent.input(feld(getByLabelText), { target: { value: 'Keller' } });
		await fireEvent.click(aendern(getByRole));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht geändert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Exemplar nicht gefunden');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(aendern(getByRole).disabled).toBe(false);
		expect(onclose).not.toHaveBeenCalled();
		expect(onGeaendert).not.toHaveBeenCalled();
		expect(snackbars.addToast).not.toHaveBeenCalled();

		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2 }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPut).toHaveBeenCalledTimes(2);
	});

	it('schlägt die Standorte aus dem Bestand vor, den häufigsten zuerst', async () => {
		const { getByLabelText, getByRole, getAllByRole, findByRole } = dialog();
		await fireEvent.click(await findByRole('button', { name: 'Vorschläge zeigen' }));
		expect(apiFetch).toHaveBeenCalledWith('/api/exemplare/standorte');
		expect(feld(getByLabelText).getAttribute('aria-controls')).toBe(getByRole('listbox').id);
		expect(getAllByRole('option').map((o) => o.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'Lehrerschrank 3 Exemplare',
			'Bibliothek, Regal 3B 1 Exemplar'
		]);
	});

	it('schließt mit Escape zuerst nur die Vorschläge und erst danach den Dialog', async () => {
		const onclose = vi.fn();
		const { getByLabelText, findByRole, queryByRole } = dialog({ onclose });
		await fireEvent.click(await findByRole('button', { name: 'Vorschläge zeigen' }));

		await fireEvent.keyDown(feld(getByLabelText), { key: 'Escape' });
		expect(queryByRole('listbox')).toBeNull();
		expect(onclose, 'ein Escape schlösse sonst Liste und Dialog zugleich').not.toHaveBeenCalled();

		await fireEvent.keyDown(feld(getByLabelText), { key: 'Escape' });
		expect(onclose).toHaveBeenCalledTimes(1);
	});

	// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter; im Dialog bestätigte
	// das Enter die Änderung (ui/EingabeDialog).
	it('nimmt einen Scan ins offene Feld nicht als Standort', async () => {
		const { getByLabelText } = dialog();
		const eingabe = feld(getByLabelText);
		const enter = tippe(eingabe, 'B-90231');

		expect(enter.defaultPrevented).toBe(true);
		await waitFor(() => expect(eingabe.value).toBe(''));
		// Das Enter des Scans schickt nichts ab und nennt auch keinen Fehler am Feld.
		expect(eingabe.getAttribute('aria-invalid')).toBeNull();
		expect(apiPut).not.toHaveBeenCalled();
	});
});
