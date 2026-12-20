import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiClient: { put: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import BestellPreisDialog from './BestellPreisDialog.svelte';

const position = { id: 'pos-1', titel_name: 'Mathe 7', menge: 2, einzelpreis: 9.5 };
const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPut = apiClient.put;

// Der Preis laut Rechnung: Das Feld steht auf dem gespeicherten Preis, ein neuer Preis geht an die
// Position dieser Bestellung, und ohne Änderung bleibt der Knopf gesperrt.
describe('BestellPreisDialog', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiPut).mockResolvedValue(antwort({ einzelpreis: 12.4, von: 9.5 }));
	});

	it('schickt den neuen Preis an die Position und lädt danach neu', async () => {
		const onAktualisieren = vi.fn();
		const onclose = vi.fn();
		const screen = render(BestellPreisDialog, {
			props: { bestellungId: 'best-1', position, onclose, onAktualisieren }
		});

		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Ladenpreis*'));
		expect(feld.value).toBe('9,50');
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Preis ändern' })
		);
		// Ein unveränderter Preis ist noch keine Wahl: gesperrt (M3 Dialogs).
		expect(knopf.disabled).toBe(true);
		expect(
			screen.getByText(
				'Gilt für 2 Exemplare von „Mathe 7“ aus dieser Bestellung und wird der Listenpreis des Buchs'
			)
		).toBeTruthy();
		// Ohne Satz (Bestellung von vor dem Nachlass) gibt es nichts abzuziehen.
		expect(screen.queryByText(/Nachlass:/)).toBeNull();

		await fireEvent.input(feld, { target: { value: '12.4' } });
		expect(knopf.disabled).toBe(false);
		await fireEvent.click(knopf);

		await waitFor(() =>
			expect(apiPut).toHaveBeenCalledWith('/api/bestellungen/best-1/positionen/pos-1/einzelpreis', {
				einzelpreis: 12.4
			})
		);
		await waitFor(() => expect(onclose).toHaveBeenCalled());
		expect(onAktualisieren).toHaveBeenCalled();
	});

	// Getippt wird der Ladenpreis; darunter steht, was die Schule je Exemplar zahlt, gerundet wie
	// im Server (testdata/nachlass.json).
	it('nennt unter dem Ladenpreis den Preis nach dem Nachlass der Bestellung', async () => {
		const screen = render(BestellPreisDialog, {
			props: {
				bestellungId: 'best-1',
				position,
				nachlass: 12,
				onclose: vi.fn(),
				onAktualisieren: vi.fn()
			}
		});
		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Ladenpreis*'));
		await fireEvent.input(feld, { target: { value: '24.95' } });

		expect(screen.getByText('Nach 12 % Nachlass: 21,96 € je Exemplar')).toBeTruthy();
	});

	// Eine Bestellung aus der Übernahme ohne Nachlass trägt, was die Schule je Exemplar zahlte: Das
	// Feld heißt danach, und der Listenpreis des Buchs bleibt (repository.AenderePositionspreis).
	it('nennt bei Preisen wie bezahlt den Preis je Exemplar und lässt den Listenpreis', async () => {
		const screen = render(BestellPreisDialog, {
			props: {
				bestellungId: 'best-1',
				position,
				preiseWieBezahlt: true,
				onclose: vi.fn(),
				onAktualisieren: vi.fn()
			}
		});
		expect(await screen.findByLabelText('Preis je Exemplar*')).toBeTruthy();
		expect(screen.queryByLabelText('Ladenpreis*')).toBeNull();
		expect(
			screen.getByText(
				'Gilt für 2 Exemplare von „Mathe 7“ aus dieser Bestellung, nach Nachlass; der Listenpreis des Buchs bleibt'
			)
		).toBeTruthy();
	});

	// Ein leerer, falscher, negativer oder zu großer Preis sperrt den Knopf nicht: Der Klick nennt
	// am Feld den Grund und speichert nichts, statt 0 € zu schreiben.
	it('nennt bei leerem, falschem, negativem oder zu großem Preis das Feld und speichert nicht', async () => {
		const screen = render(BestellPreisDialog, {
			props: { bestellungId: 'best-1', position, onclose: vi.fn(), onAktualisieren: vi.fn() }
		});
		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Ladenpreis*'));
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Preis ändern' })
		);
		await fireEvent.input(feld, { target: { value: '' } });
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		for (const getippt of ['', 'zwölf', '-3', '100000']) {
			await fireEvent.input(feld, { target: { value: getippt } });
			expect(knopf.disabled, getippt).toBe(false);
			await fireEvent.click(knopf);
			expect(screen.getByText('Bitte einen Preis von 0 bis 99.999,99 € eintragen')).toBeTruthy();
			expect(feld.getAttribute('aria-invalid')).toBe('true');
			await waitFor(() => expect(document.activeElement).toBe(feld));
		}
		expect(apiPut).not.toHaveBeenCalled();
		await fireEvent.input(feld, { target: { value: '99999,99' } });
		await fireEvent.click(knopf);
		expect(apiPut, 'der höchste Preis geht durch').toHaveBeenCalledOnce();
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('nennt eine Ablehnung im Dialog „Nicht geändert“ und ändert auf Wunsch noch einmal', async () => {
		vi.mocked(apiPut).mockResolvedValue(
			antwort({ error: 'Bestellung ist abgeschlossen' }, false, 409)
		);
		const onclose = vi.fn();
		const screen = render(BestellPreisDialog, {
			props: { bestellungId: 'best-1', position, onclose, onAktualisieren: vi.fn() }
		});
		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Ladenpreis*'));
		await fireEvent.input(feld, { target: { value: '12.4' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Preis ändern' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht geändert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Bestellung ist abgeschlossen');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onclose).not.toHaveBeenCalled();

		vi.mocked(apiPut).mockResolvedValue(antwort({ einzelpreis: 12.4, von: 9.5 }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPut).toHaveBeenCalledTimes(2);
	});
});
