import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiGet, apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import BescheidDialog from './BescheidDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPost = apiClient.post;
import { snackbars } from '../../stores/snackbars.svelte.js';
import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
import { authStore } from '../../stores/authStore.svelte.js';

// Kommt der Vorschlag nicht, sagte der Dialog „Für dieses Kind gibt es weder ein überfälliges
// Buch noch eine offene Forderung": eine Entwarnung, während nur der Abruf scheiterte. Den Grund
// zeigte apiGet als Meldung, die nach Sekunden verschwindet.
describe('BescheidDialog: der Vorschlag kommt nicht', () => {
	it('nennt den Grund statt der Entwarnung und lädt auf Wunsch neu', async () => {
		vi.mocked(apiGet).mockRejectedValue(new Error('Die Datenbank antwortet nicht'));
		const screen = render(BescheidDialog, {
			schuelerId: 's1',
			onclose: vi.fn(),
			onErstellt: vi.fn()
		});

		await screen.findByText('Bücher und Forderungen nicht geladen');
		expect(screen.getByText('Die Datenbank antwortet nicht')).toBeTruthy();
		expect(screen.queryByText(/weder ein überfälliges Buch/)).toBeNull();

		vi.mocked(apiGet).mockResolvedValue({ fehlende_angaben: [], positionen: [], ausleihen: [] });
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await screen.findByText(/weder ein überfälliges Buch/);
		expect(vi.mocked(apiGet)).toHaveBeenCalledTimes(2);
	});
});

// Verweigerte der Browser den Tab, geschah auf „Brief öffnen" nichts, und niemand erfuhr, warum.
describe('BescheidDialog: Brief öffnen', () => {
	it('meldet, wenn der Browser den Tab verweigert', async () => {
		vi.mocked(apiGet).mockResolvedValue({
			frist_bis: '2026-12-01',
			fehlende_angaben: [],
			positionen: [
				{ schadensfall_id: 'f1', art: 'beschaedigt', titel: 'Mathe 7', betrag: 12, topf: 'land' }
			],
			ausleihen: []
		});
		vi.mocked(apiPost).mockResolvedValue(
			antwort({ id: 'b1', referenznummer: '4711 2026 1234 0001' })
		);
		const meldung = vi.spyOn(snackbars, 'addToast');
		const screen = render(BescheidDialog, {
			schuelerId: 's1',
			onclose: vi.fn(),
			onErstellt: vi.fn()
		});

		await screen.findByText('Mathe 7');
		await fireEvent.click(screen.getByRole('button', { name: 'Bescheid erstellen' }));
		await vi.waitFor(() =>
			expect(meldung).toHaveBeenCalledWith(
				expect.stringContaining('erstellt'),
				'success',
				expect.anything()
			)
		);
		const aktion = /** @type {any} */ (meldung.mock.calls.find(([, art]) => art === 'success'))[2];

		vi.stubGlobal(
			'open',
			vi.fn(() => null)
		);
		aktion.onClick();
		expect(meldung).toHaveBeenLastCalledWith(PDF_BLOCKIERT, 'warning');
		vi.unstubAllGlobals();
	});
});

// Ein leeres Betragsfeld zählte als 0 €. Jetzt ist das Feld eines gewählten Buchs ohne Betrag
// als Fehler markiert (M3: Fehlerfarbe, Symbol, Fehlertext statt Hilfetext), und „Bescheid
// erstellen" bleibt gesperrt.
describe('BescheidDialog: Betrag', () => {
	it('markiert ein gewähltes Buch ohne Betrag und erstellt keinen Brief', async () => {
		vi.mocked(apiGet).mockResolvedValue({
			frist_bis: '2026-12-01',
			fehlende_angaben: [],
			positionen: [],
			ausleihen: [
				{
					ausleihe_id: 'a1',
					titel: 'Physik 8',
					betrag: 24.9,
					topf: 'land',
					faellig_seit: '2026-08-15'
				}
			]
		});
		const screen = render(BescheidDialog, {
			schuelerId: 's1',
			onclose: vi.fn(),
			onErstellt: vi.fn()
		});
		const feld = /** @type {HTMLInputElement} */ (
			await screen.findByLabelText('Betrag für Physik 8')
		);
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Bescheid erstellen' })
		);
		expect(feld.getAttribute('aria-invalid')).toBeNull();
		expect(knopf.disabled).toBe(false);

		// Der Knopf bleibt bedienbar: Der Klick führt zum Feld, das den Grund nennt, und erstellt
		// keinen Bescheid.
		await fireEvent.input(feld, { target: { value: '' } });
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByText('Betrag eintragen')).toBeTruthy();
		expect(knopf.disabled).toBe(false);
		await fireEvent.click(knopf);
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(apiPost).not.toHaveBeenCalled();

		await fireEvent.input(feld, { target: { value: '7.5' } });
		expect(feld.getAttribute('aria-invalid')).toBeNull();
		expect(screen.queryByText('Betrag eintragen')).toBeNull();

		// Ohne Frist nennt der Klick die Frist; ohne gewähltes Buch ist der Knopf gesperrt.
		const frist = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Zahlungsfrist/));
		await fireEvent.input(frist, { target: { value: '' } });
		await fireEvent.blur(frist);
		await fireEvent.click(knopf);
		expect(screen.getByText('Bitte die Zahlungsfrist eintragen')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(frist));
		expect(apiPost).not.toHaveBeenCalled();

		await fireEvent.click(screen.getByLabelText('Physik 8 in den Bescheid aufnehmen'));
		expect(knopf.disabled).toBe(true);
	});
});

// Fehlen Angaben, zeigt der Satz auf die Kategorie „Schadensersatz“. Wer sie nicht öffnen darf,
// liest das Recht, das sie öffnet, statt eines Wegs, den sein Menü nicht hat.
describe('BescheidDialog: fehlende Angaben', () => {
	const vorher = authStore.currentUser;
	afterEach(() => {
		authStore.currentUser = vorher;
	});

	it.each([
		[['manage_claims'], 'Eintragen braucht das Recht „Schule und Ausleihregeln einstellen“'],
		[
			['manage_claims', 'manage_school_settings'],
			'Einzutragen in den Einstellungen unter „Schadensersatz“'
		]
	])('mit %j steht da: %s', async (permissions, satz) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		vi.mocked(apiGet).mockResolvedValue({
			fehlende_angaben: ['Anschrift der Schule'],
			positionen: [],
			ausleihen: []
		});
		const screen = render(BescheidDialog, {
			schuelerId: 's1',
			onclose: vi.fn(),
			onErstellt: vi.fn()
		});
		await screen.findByText('Es fehlen Angaben für den Bescheid');
		expect(screen.getByText(satz)).toBeTruthy();
	});
});

// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
// appear in a basic dialog when the confirming action fails.“
describe('BescheidDialog: Erstellen scheitert', () => {
	it('nennt die Ablehnung im Dialog „Nicht erstellt“ und erstellt auf Wunsch noch einmal', async () => {
		bestaetigungStore.antworten(null);
		vi.mocked(apiGet).mockResolvedValue({
			frist_bis: '2026-12-01',
			fehlende_angaben: [],
			positionen: [
				{ schadensfall_id: 'f1', art: 'beschaedigt', titel: 'Mathe 7', betrag: 12, topf: 'land' }
			],
			ausleihen: []
		});
		vi.mocked(apiPost).mockReset();
		vi.mocked(apiPost).mockResolvedValue(
			antwort({ error: 'Forderung schon beschieden' }, false, 409)
		);
		const onclose = vi.fn();
		const screen = render(BescheidDialog, { schuelerId: 's1', onclose, onErstellt: vi.fn() });

		await screen.findByText('Mathe 7');
		await fireEvent.click(screen.getByRole('button', { name: 'Bescheid erstellen' }));
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht erstellt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Forderung schon beschieden');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onclose).not.toHaveBeenCalled();

		vi.mocked(apiPost).mockResolvedValue(antwort({ id: 'b1', referenznummer: '1' }));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
		expect(apiPost).toHaveBeenCalledTimes(2);
	});
});
