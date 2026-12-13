import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => ({ zeilen: [] })),
	apiClient: { post: vi.fn(), put: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiGet, apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import SchlagwortPflegeDialog from './SchlagwortPflegeDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPost = apiClient.post;
const apiPut = apiClient.put;

// Jede Art des Dialogs geht an ihre Tür: Umbenennen ändert das Wort, ein Verweis legt eine neue
// Schreibweise an. Vertauscht, legte ein Umbenennen still einen Verweis an.
/** @param {'umbenennen' | 'verweis' | 'zusammenfuehren'} art */
const dialog = (art) =>
	render(SchlagwortPflegeDialog, {
		auftrag: { art, zeile: { id: 's1', wort: 'Alt', titel: 3, verweise: [] } },
		onclose: () => {},
		onfertig: async () => {}
	});

describe('SchlagwortPflegeDialog', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiPost).mockResolvedValue(antwort({}));
		vi.mocked(apiPut).mockResolvedValue(antwort({ wort: 'Neu' }));
	});

	// Eine unveränderte Schreibweise ist noch keine Wahl: gesperrt. Ein leeres Feld oder ein
	// Ziel, das es nicht gibt, nennt beim Klick das Feld und geht an keine Tür.
	it('sperrt eine unveränderte Schreibweise und nennt ein leeres Feld beim Klick', async () => {
		const { getByLabelText, getByRole, getByText } = dialog('umbenennen');
		const feld = /** @type {HTMLInputElement} */ (getByLabelText('Neue Schreibweise*'));
		const knopf = /** @type {HTMLButtonElement} */ (getByRole('button', { name: 'Umbenennen' }));
		expect(feld.value).toBe('Alt');
		expect(knopf.disabled).toBe(true);
		await fireEvent.input(feld, { target: { value: ' ' } });
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		expect(knopf.disabled).toBe(false);
		await fireEvent.click(knopf);
		expect(getByText('Bitte die neue Schreibweise eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		expect(apiPut).not.toHaveBeenCalled();
	});

	it('nennt beim Zusammenführen ein Ziel, das es nicht gibt', async () => {
		const { getByLabelText, getByRole, getByText } = dialog('zusammenfuehren');
		await fireEvent.input(getByLabelText('Mit Schlagwort*'), { target: { value: 'Gibtsnicht' } });
		const knopf = /** @type {HTMLButtonElement} */ (
			getByRole('button', { name: 'Zusammenführen' })
		);
		await waitFor(() => expect(knopf.disabled).toBe(false));
		await fireEvent.click(knopf);
		expect(
			getByText('Kein Schlagwort mit dieser Schreibweise, bitte eines aus der Liste wählen')
		).toBeTruthy();
		expect(apiPost).not.toHaveBeenCalled();
	});

	// Das Ziel steht erst mit der Antwort der Suche fest. Ein Klick davor fand keins, meldete
	// fälschlich „Kein Schlagwort …“ und schickte nichts; jetzt wartet der gesperrte Knopf.
	it('sperrt beim Zusammenführen, bis die Suche das Ziel kennt', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce({
			zeilen: [{ id: 's2', wort: 'Kriminalroman', titel: 4, verweise: [] }]
		});
		const { getByLabelText, getByRole, queryByText } = dialog('zusammenfuehren');
		await fireEvent.input(getByLabelText('Mit Schlagwort*'), {
			target: { value: 'Kriminalroman' }
		});
		const knopf = /** @type {HTMLButtonElement} */ (
			getByRole('button', { name: 'Zusammenführen' })
		);
		expect(knopf.disabled).toBe(true);
		await fireEvent.click(knopf);
		expect(queryByText(/Kein Schlagwort mit dieser Schreibweise/)).toBeNull();
		await waitFor(() => expect(knopf.disabled).toBe(false));
		await fireEvent.click(knopf);
		await waitFor(() =>
			expect(apiPost).toHaveBeenCalledWith('/api/schlagworte/s1/zusammenfuehren', {
				ziel_id: 's2',
				alte_als_verweis: true
			})
		);
	});

	// Die Liste bietet einen Verweis nicht an; wer ihn tippt, erfährt es am Feld und nicht erst vom Server.
	it('nimmt einen Verweis nicht als Ziel', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce({
			zeilen: [{ id: 's2', wort: 'Fantasie', titel: 0, verweise: [], verweis_auf_id: 's3' }]
		});
		const { getByLabelText, getByRole, getByText } = dialog('zusammenfuehren');
		await fireEvent.input(getByLabelText('Mit Schlagwort*'), { target: { value: 'Fantasie' } });
		const knopf = /** @type {HTMLButtonElement} */ (
			getByRole('button', { name: 'Zusammenführen' })
		);
		await waitFor(() => expect(knopf.disabled).toBe(false));
		await fireEvent.click(knopf);
		expect(
			getByText('Kein Schlagwort mit dieser Schreibweise, bitte eines aus der Liste wählen')
		).toBeTruthy();
		expect(apiPost).not.toHaveBeenCalled();
	});

	it('nimmt das Wort nicht selbst als Ziel', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce({
			zeilen: [{ id: 's1', wort: 'Alt', titel: 3, verweise: [] }]
		});
		const { getByLabelText, getByRole, getByText } = dialog('zusammenfuehren');
		await fireEvent.input(getByLabelText('Mit Schlagwort*'), { target: { value: 'Alt' } });
		const knopf = /** @type {HTMLButtonElement} */ (
			getByRole('button', { name: 'Zusammenführen' })
		);
		await waitFor(() => expect(knopf.disabled).toBe(false));
		await fireEvent.click(knopf);
		expect(
			getByText('Kein Schlagwort mit dieser Schreibweise, bitte eines aus der Liste wählen')
		).toBeTruthy();
		expect(apiPost).not.toHaveBeenCalled();
	});

	// Dieselbe Komponente bedient das nächste Wort: Was die Suche zum vorigen fand, noch sucht oder später
	// findet, gilt dafür nicht.
	describe('beim nächsten Wort', () => {
		/** @param {any} screen */
		async function naechstesWort(screen) {
			await screen.rerender({ auftrag: null });
			await screen.rerender({
				auftrag: {
					art: 'zusammenfuehren',
					zeile: { id: 's9', wort: 'Neu', titel: 1, verweise: [] }
				}
			});
		}
		/** @param {any} screen */
		const feld = (screen) =>
			/** @type {HTMLInputElement} */ (screen.getByLabelText('Mit Schlagwort*'));
		/** @param {any} screen */
		const knopf = (screen) =>
			/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Zusammenführen' }));
		const krimi = { zeilen: [{ id: 's2', wort: 'Krimi', titel: 4, verweise: [] }] };

		it('gelten die Treffer des vorigen nicht', async () => {
			vi.mocked(apiGet).mockResolvedValueOnce(krimi);
			const screen = dialog('zusammenfuehren');
			await fireEvent.input(feld(screen), { target: { value: 'Krimi' } });
			await waitFor(() => expect(knopf(screen).disabled).toBe(false));

			await naechstesWort(screen);
			await fireEvent.focus(feld(screen));
			await fireEvent.keyDown(feld(screen), { key: 'ArrowDown' });
			expect(screen.queryByRole('option', { name: /Krimi/ })).toBeNull();
		});

		it('sperrt die Suche zum vorigen den Knopf nicht, und ihre Antwort kommt nicht mehr an', async () => {
			/** @type {(v: any) => void} */
			let antworte = () => {};
			vi.mocked(apiGet).mockImplementationOnce(
				() => /** @type {any} */ (new Promise((ja) => (antworte = ja)))
			);
			const screen = dialog('zusammenfuehren');
			await fireEvent.input(feld(screen), { target: { value: 'Krimi' } });
			await waitFor(() => expect(apiGet).toHaveBeenCalled());
			expect(knopf(screen).disabled).toBe(true);

			await naechstesWort(screen);
			expect(knopf(screen).disabled).toBe(false);
			antworte(krimi);
			await new Promise((r) => setTimeout(r, 0));
			await fireEvent.focus(feld(screen));
			await fireEvent.keyDown(feld(screen), { key: 'ArrowDown' });
			expect(screen.queryByRole('option', { name: /Krimi/ })).toBeNull();
		});

		it('fragt der Server nicht mehr nach dem, was im vorigen getippt war', async () => {
			vi.useFakeTimers();
			try {
				const screen = dialog('zusammenfuehren');
				await fireEvent.input(feld(screen), { target: { value: 'Krimi' } });
				await naechstesWort(screen);
				await vi.advanceTimersByTimeAsync(1000);
				expect(apiGet).not.toHaveBeenCalled();
			} finally {
				vi.useRealTimers();
			}
		});
	});

	it('benennt über die Tür des Worts um', async () => {
		const { getByLabelText, getByRole } = dialog('umbenennen');
		await fireEvent.input(getByLabelText('Neue Schreibweise*'), { target: { value: 'Neu' } });
		await fireEvent.click(getByRole('button', { name: 'Umbenennen' }));

		await waitFor(() =>
			expect(apiPut).toHaveBeenCalledWith(
				'/api/schlagworte/s1/wort',
				expect.objectContaining({ wort: 'Neu' })
			)
		);
		expect(apiPost).not.toHaveBeenCalled();
	});

	it('legt einen Verweis über die Tür der Verweise an', async () => {
		const { getByLabelText, getByRole } = dialog('verweis');
		await fireEvent.input(getByLabelText('Schreibweise*'), { target: { value: 'Ald' } });
		await fireEvent.click(getByRole('button', { name: 'Verweis anlegen' }));

		await waitFor(() =>
			expect(apiPost).toHaveBeenCalledWith('/api/schlagworte/verweise', {
				wort: 'Ald',
				ziel_id: 's1'
			})
		);
		expect(apiPut).not.toHaveBeenCalled();
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('nennt eine Ablehnung im Dialog „Nicht umbenannt“ und benennt auf Wunsch noch einmal um', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ error: 'Das Wort gibt es schon' }, false, 409));
		const onclose = vi.fn();
		const { getByLabelText, getByRole } = render(SchlagwortPflegeDialog, {
			auftrag: { art: 'umbenennen', zeile: { id: 's1', wort: 'Alt', titel: 3, verweise: [] } },
			onclose,
			onfertig: async () => {}
		});
		await fireEvent.input(getByLabelText('Neue Schreibweise*'), { target: { value: 'Neu' } });
		await fireEvent.click(getByRole('button', { name: 'Umbenennen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht umbenannt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Das Wort gibt es schon');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onclose).not.toHaveBeenCalled();

		vi.mocked(apiPut).mockResolvedValue(antwort({ wort: 'Neu' }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPut).toHaveBeenCalledTimes(2);
	});

	// Mit „Abbrechen“ ist der Auftrag weg, und mit ihm Ziel und Eingabe. Der Server hat trotzdem
	// gespeichert: Die Meldung nennt, was geschah, und die Liste lädt neu.
	describe('die Antwort nach „Abbrechen“', () => {
		/** @param {any} auftrag @param {string} feld @param {string} eingabe @param {string} aktion */
		async function speichereUndBrichAb(auftrag, feld, eingabe, aktion) {
			/** @type {(v: any) => void} */
			let antworte = () => {};
			vi.mocked(apiPost).mockImplementationOnce(
				() => /** @type {any} */ (new Promise((ja) => (antworte = ja)))
			);
			const onfertig = vi.fn(async () => {});
			const screen = render(SchlagwortPflegeDialog, { auftrag, onclose: () => {}, onfertig });
			await fireEvent.input(screen.getByLabelText(feld), { target: { value: eingabe } });
			const knopf = /** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: aktion }));
			await waitFor(() => expect(knopf.disabled).toBe(false));
			await fireEvent.click(knopf);
			await waitFor(() => expect(apiPost).toHaveBeenCalledTimes(1));
			await screen.rerender({ auftrag: null });
			antworte(antwort({ titel: 4 }));
			await waitFor(() => expect(snackbars.addToast).toHaveBeenCalled());
			return onfertig;
		}

		it('nennt beim Zusammenführen das Ziel und lädt die Liste neu', async () => {
			vi.mocked(apiGet).mockResolvedValueOnce({
				zeilen: [{ id: 's2', wort: 'Krimi', titel: 4, verweise: [] }]
			});
			const zeile = { id: 's1', wort: 'Alt', titel: 3, verweise: [] };
			const onfertig = await speichereUndBrichAb(
				{ art: 'zusammenfuehren', zeile },
				'Mit Schlagwort*',
				'Krimi',
				'Zusammenführen'
			);
			expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
				['Zusammengeführt: 4 Titel tragen jetzt „Krimi“', 'success']
			]);
			expect(onfertig).toHaveBeenCalledTimes(1);
		});

		it('nennt beim Verweis die Schreibweise', async () => {
			const zeile = { id: 's1', wort: 'Alt', titel: 3, verweise: [] };
			await speichereUndBrichAb(
				{ art: 'verweis', zeile },
				'Schreibweise*',
				'Ald',
				'Verweis anlegen'
			);
			expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
				['„Ald“ verweist jetzt auf „Alt“', 'success']
			]);
		});
	});

	it('nennt ohne Netz den Netzwerkfehler im Dialog „Nicht angelegt“', async () => {
		vi.mocked(apiPost).mockRejectedValue(new TypeError('Failed to fetch'));
		const { getByLabelText, getByRole } = dialog('verweis');
		await fireEvent.input(getByLabelText('Schreibweise*'), { target: { value: 'Ald' } });
		await fireEvent.click(getByRole('button', { name: 'Verweis anlegen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht angelegt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Netzwerkfehler beim Speichern');
	});
});
