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
import { snackbars } from '../../stores/snackbars.svelte.js';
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

	const dialog = (onclose = () => {}, mehr = {}) =>
		render(BestellMittelDialog, {
			open: true,
			bestellungId: 'b1',
			aktuell: 'land',
			onclose,
			onAktualisieren: () => {},
			...mehr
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
				{ mittel: 'spende', grund: 'Spende des Fördervereins', haendler_informieren: false },
				{ timeoutMs: FRIST_MAILVERSAND_MS }
			)
		);
	});

	// Mit dem Topf wechseln Satz, Summe und Kundennummer; der Dialog nennt den Satz je Topf. Den
	// Händler zu informieren bietet er nur an, wenn die Bestellmail hinausging.
	it('nennt den Satz je Topf und bietet die Mail nur bei einer Bestellung per Mail an', () => {
		const ohne = dialog();
		expect(ohne.queryByLabelText(/Händler per Mail informieren/)).toBeNull();
		expect(ohne.getByText(/Summe und Nachlass der Bestellung bleiben/)).toBeTruthy();
		ohne.unmount();

		const mit = dialog(() => {}, {
			nachlassJeTopf: { land: 12, schultraeger: 10, spende: 10 },
			perMailHinaus: true
		});
		expect(
			mit.getByText(/Nachlass, Summe und Kundennummer der Bestellung ändern sich mit/)
		).toBeTruthy();
		expect(mit.getByText('· Schulträger · 10 % Nachlass')).toBeTruthy();
		const haken = /** @type {HTMLInputElement} */ (
			mit.getByLabelText(/Händler per Mail informieren/)
		);
		expect(haken.checked, 'vorbelegt aus').toBe(false);
	});

	it('meldet, wenn die Mail an den Händler nicht hinausging', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: true, haendler_informiert: false }));
		const { getByRole, getByLabelText } = dialog(() => {}, { perMailHinaus: true });
		await fireEvent.click(getByLabelText('Spende · ohne Topf'));
		await fireEvent.input(getByLabelText(/Grund der Korrektur/), {
			target: { value: 'Förderverein' }
		});
		await fireEvent.click(getByLabelText(/Händler per Mail informieren/));
		await fireEvent.click(getByRole('button', { name: 'Topf ändern' }));
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Topf geändert: Spende · ohne Topf. Die Mail an den Händler ging nicht hinaus.',
				'warning'
			)
		);
		expect(vi.mocked(apiPut).mock.calls[0][1]).toMatchObject({ haendler_informieren: true });
	});

	// Ohne Haken geht keine Mail hinaus, auch wenn die Bestellung per Mail beim Händler ist.
	it('schickt ohne Haken keine Mail an den Händler', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ geaendert: true, haendler_informiert: false }));
		const { getByRole, getByLabelText } = dialog(() => {}, { perMailHinaus: true });
		await fireEvent.click(getByLabelText('Spende · ohne Topf'));
		await fireEvent.input(getByLabelText(/Grund der Korrektur/), {
			target: { value: 'Förderverein' }
		});
		await fireEvent.click(getByRole('button', { name: 'Topf ändern' }));
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Topf geändert: Spende · ohne Topf',
				'success'
			)
		);
		expect(vi.mocked(apiPut).mock.calls[0][1]).toMatchObject({ haendler_informieren: false });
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
