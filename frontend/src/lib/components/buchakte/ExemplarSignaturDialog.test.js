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
import ExemplarSignaturDialog from './ExemplarSignaturDialog.svelte';

// Die Signatur markierter Exemplare. Was hier schiefgehen kann: eine Änderung ohne Wahl, das
// Kästchen als Wort statt als leerer Wert an den Server (leer gibt die des Titels zurück), eine
// gewählte Signatur ohne das Kürzel des Buchs und ein Scan ins offene Feld.

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPut = apiClient.put;
const aendern = (/** @type {any} */ getByRole) => getByRole('button', { name: 'Signatur ändern' });
const feld = (/** @type {any} */ getByLabelText) =>
	/** @type {HTMLInputElement} */ (getByLabelText('Signatur'));
const kaestchen = (/** @type {any} */ getByLabelText) =>
	getByLabelText('Signatur des Titels nehmen: Pa / Fri');

/** @param {any} [zusatz] */
const dialog = (zusatz = {}) =>
	render(ExemplarSignaturDialog, {
		open: true,
		exemplarIds: ['e1', 'e2'],
		titel: { signatur: 'Pa / Fri', author: 'Frisch, Max', title: 'Andorra' },
		onclose: () => {},
		onGeaendert: () => {},
		...zusatz
	});

describe('ExemplarSignaturDialog', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2 }));
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([
				{ signatur: 'KS 11', name: 'Klassensätze', titel: 4, exemplare: 120 },
				{ signatur: 'Pa', name: '', titel: 30, exemplare: 300 }
			])
		);
	});

	// Der Knopf bleibt bedienbar: Ohne Signatur und ohne Kästchen nennt der Klick das Feld und
	// schickt nichts (docs/sweeps.md, Fehler nach dem Klick am Feld).
	it('nennt ohne Signatur beim Klick das Feld, bis eine Signatur oder die des Titels gewählt ist', async () => {
		const fehler = 'Bitte eine Signatur eintragen oder die des Titels nehmen';
		const { getByRole, getByLabelText, queryByText } = dialog();
		expect(getByRole('dialog').textContent).toContain('Gilt für 2 Exemplare');
		expect(feld(getByLabelText).value).toBe('');
		expect(aendern(getByRole).disabled).toBe(false);

		await fireEvent.input(feld(getByLabelText), { target: { value: '   ' } });
		await fireEvent.click(aendern(getByRole));
		expect(queryByText(fehler)).toBeTruthy();
		expect(feld(getByLabelText).getAttribute('aria-invalid')).toBe('true');

		await fireEvent.input(feld(getByLabelText), { target: { value: 'KS 11 / Fri' } });
		expect(queryByText(fehler)).toBeNull();

		await fireEvent.input(feld(getByLabelText), { target: { value: '' } });
		await fireEvent.click(kaestchen(getByLabelText));
		expect(queryByText(fehler)).toBeNull();
		expect(feld(getByLabelText).disabled).toBe(true);
		expect(apiPut).not.toHaveBeenCalled();
	});

	it('schickt Kennungen und getrimmte Signatur und lädt danach neu', async () => {
		const onGeaendert = vi.fn();
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = dialog({ onclose, onGeaendert });
		await fireEvent.input(feld(getByLabelText), { target: { value: '  KS 11 / Fri ' } });
		await fireEvent.click(aendern(getByRole));

		expect(apiPut).toHaveBeenCalledWith('/api/exemplare/signatur', {
			exemplar_ids: ['e1', 'e2'],
			signatur: 'KS 11 / Fri'
		});
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(onGeaendert).toHaveBeenCalledTimes(1);
		expect(snackbars.addToast).toHaveBeenCalledWith('Signatur geändert: 2 Exemplare', 'success');
	});

	it('schickt „die des Titels“ als leere Signatur, auch wenn im Feld noch etwas steht', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 1 }));
		const { getByRole, getByLabelText } = dialog({ exemplarIds: ['e1'] });
		expect(getByRole('dialog').textContent).toContain('Gilt für 1 Exemplar');
		await fireEvent.input(feld(getByLabelText), { target: { value: 'KS 11 / Fri' } });
		await fireEvent.click(kaestchen(getByLabelText));
		await fireEvent.click(aendern(getByRole));

		expect(vi.mocked(apiPut).mock.calls[0][1]).toEqual({ exemplar_ids: ['e1'], signatur: '' });
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Signatur geändert: 1 Exemplar', 'success')
		);
	});

	// Wie in der Titelmaske: Gewählt wird die Regaladresse, das Kürzel des Buchs kommt dazu.
	it('schlägt die Signaturen aus dem Bestand vor und hängt das Kürzel des Buchs an', async () => {
		const { getByLabelText, getByRole, findByRole } = dialog();
		await fireEvent.click(await findByRole('button', { name: 'Vorschläge zeigen' }));
		expect(apiFetch).toHaveBeenCalledWith('/api/signaturen');
		await fireEvent.click(getByRole('option', { name: /KS 11 · Klassensätze/ }));
		expect(feld(getByLabelText).value).toBe('KS 11 / Fri');
	});

	// Der Bücherstapel: Exemplare verschiedener Titel wechseln zusammen das Regal. Gewählt und getippt
	// gilt nur die Regaladresse, das Kürzel bringt jedes Buch mit.
	it('stellt Exemplare verschiedener Titel um, jedes behält sein Kürzel', async () => {
		const stellen = [{ id: 'e1', signatur: 'KS 11 / Bei', standort: '' }];
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2, exemplare: stellen }));
		const onGeaendert = vi.fn();
		const kuerzel = { e1: 'Bei', e2: 'Mus' };
		const { getByRole, getByLabelText, getByText, findByRole } = dialog({
			titel: null,
			kuerzel,
			onGeaendert
		});
		expect(getByText('Die Buchstaben nach dem Schrägstrich behält jedes Buch')).toBeTruthy();
		expect(getByLabelText('Signatur des Titels nehmen')).toBeTruthy();
		await fireEvent.click(await findByRole('button', { name: 'Vorschläge zeigen' }));
		await fireEvent.click(getByRole('option', { name: /KS 11 · Klassensätze/ }));
		expect(feld(getByLabelText).value).toBe('KS 11');
		await fireEvent.input(feld(getByLabelText), { target: { value: ' KS 11 / Fri ' } });
		await fireEvent.click(aendern(getByRole));

		expect(apiPut).toHaveBeenCalledWith('/api/exemplare/signatur', {
			exemplar_ids: ['e1', 'e2'],
			signatur: 'KS 11',
			kuerzel
		});
		await waitFor(() => expect(onGeaendert).toHaveBeenCalledWith(['e1', 'e2'], stellen));
	});

	it('nimmt „KS 11 /“ als Regal, der Schrägstrich kommt mit dem Kürzel', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: 2, exemplare: [] }));
		const { getByRole, getByLabelText } = dialog({
			titel: null,
			kuerzel: { e1: 'Bei', e2: 'Mus' }
		});
		await fireEvent.input(feld(getByLabelText), { target: { value: 'KS 11 / ' } });
		await fireEvent.click(aendern(getByRole));
		expect(vi.mocked(apiPut).mock.calls[0][1]).toMatchObject({ signatur: 'KS 11' });
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('bleibt nach einem Fehler des Servers offen und nennt ihn im Dialog „Nicht geändert“', async () => {
		vi.mocked(apiPut).mockResolvedValue(
			antwort({ error: 'Signatur nicht geändert: zu lang' }, false, 400)
		);
		const onGeaendert = vi.fn();
		const onclose = vi.fn();
		const { getByRole, getByLabelText } = dialog({ onclose, onGeaendert });
		await fireEvent.input(feld(getByLabelText), { target: { value: 'KS 11 / Fri' } });
		await fireEvent.click(aendern(getByRole));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht geändert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Signatur nicht geändert: zu lang');
		expect(onclose).not.toHaveBeenCalled();
		expect(onGeaendert).not.toHaveBeenCalled();
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter.
	it('nimmt einen Scan ins offene Feld nicht als Signatur', async () => {
		const { getByLabelText } = dialog();
		const eingabe = feld(getByLabelText);
		const enter = tippe(eingabe, 'B-90231');

		expect(enter.defaultPrevented).toBe(true);
		await waitFor(() => expect(eingabe.value).toBe(''));
		expect(apiPut).not.toHaveBeenCalled();
	});
});
