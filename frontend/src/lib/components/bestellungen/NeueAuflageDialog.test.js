import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiClient: { post: vi.fn(), put: vi.fn() },
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => `Fehler ${res.status}`)
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import NeueAuflageDialog from './NeueAuflageDialog.svelte';

// „Neue Auflage bestellen": Die ISBN holt den Titel über
// POST /api/buecher/aus-isbn, der Dialog zeigt ihn als Vorschlag, und erst die Bestätigung
// fasst zusammen (POST …/neue-auflage) und reicht ihn an den Warenkorb weiter. Ein eben aus
// der DNB angelegter Titel ist noch kein Lernmittel — vorher wird er eins, sonst wiese der
// Server das Zusammenfassen ab.

const zeile = { id: 'alt', titel: 'Lambacher Schweizer 7', auflagen: undefined, fehlen: 4 };
const antwort = (/** @type {any} */ body, ok = true, status = 200) => ({
	ok,
	status,
	json: async () => body
});
const neu = {
	titel_id: 'neu',
	titel: 'Lambacher Schweizer 7 (Neubearbeitung)',
	isbn: '9783120000026',
	verlag: 'Klett',
	ist_lernmittel: false
};

async function bisZumVorschlag(/** @type {any} */ gefunden = neu) {
	vi.mocked(apiClient.post).mockResolvedValueOnce(/** @type {any} */ (antwort(gefunden)));
	const onbestellt = vi.fn();
	const onschliessen = vi.fn();
	const screen = render(NeueAuflageDialog, { zeile, onschliessen, onbestellt });
	await fireEvent.input(screen.getByLabelText('ISBN der neuen Auflage'), {
		target: { value: '9783120000026' }
	});
	await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
	await screen.findByText(gefunden.titel);
	return { screen, onbestellt, onschliessen };
}

beforeEach(() => {
	bestaetigungStore.antworten(null);
	vi.mocked(apiClient.post).mockReset();
	vi.mocked(apiClient.put).mockReset();
});

describe('NeueAuflageDialog', () => {
	it('sperrt „Suchen" ohne ISBN, „Abbrechen" nie', () => {
		const screen = render(NeueAuflageDialog, { zeile, onschliessen: vi.fn(), onbestellt: vi.fn() });
		expect(screen.getByRole('button', { name: 'Suchen' }).hasAttribute('disabled')).toBe(true);
		expect(screen.getByRole('button', { name: 'Abbrechen' }).hasAttribute('disabled')).toBe(false);
	});

	it('macht den Titel zum Lernmittel, fasst zusammen und reicht die neue Auflage weiter', async () => {
		const { screen, onbestellt, onschliessen } = await bisZumVorschlag();
		expect(apiClient.post).toHaveBeenCalledWith('/api/buecher/aus-isbn', { isbn: '9783120000026' });
		expect(screen.getByText(/als Lernmittel geführt/)).toBeTruthy();

		vi.mocked(apiClient.put).mockResolvedValueOnce(/** @type {any} */ (antwort({})));
		vi.mocked(apiClient.post).mockResolvedValueOnce(/** @type {any} */ (antwort({ auflagen: [] })));
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen und bestellen' }));
		await vi.waitFor(() => expect(onbestellt).toHaveBeenCalled());

		expect(apiClient.put).toHaveBeenCalledWith('/api/buecher/titel/neu/lernmittel', {
			ist_lernmittel: true
		});
		expect(apiClient.post).toHaveBeenLastCalledWith('/api/buecher/titel/alt/neue-auflage', {
			titel_id: 'neu'
		});
		expect(onbestellt.mock.calls[0][0]).toMatchObject({ id: 'neu', ist_lernmittel: true });
		expect(onbestellt.mock.calls[0][1]).toBe(4);
		expect(onschliessen).toHaveBeenCalledTimes(1);
	});

	// Nach dem Klick auf „Suchen“ steht der Fokus nicht mehr im Feld.
	it.each([
		['im Feld', 'textbox'],
		['auf einem Knopf', 'button']
	])(
		'sucht nach dem falschen Buch das nächste, das jemand scannt: Fokus %s',
		async (_wo, rolle) => {
			const { screen } = await bisZumVorschlag();
			vi.mocked(apiClient.post).mockResolvedValueOnce(
				/** @type {any} */ (antwort({ ...neu, titel: 'Das richtige Buch' }))
			);
			const feld = /** @type {HTMLInputElement} */ (
				screen.getByLabelText('ISBN der neuen Auflage')
			);
			tippe(
				rolle === 'button' ? screen.getByRole('button', { name: 'Abbrechen' }) : feld,
				'9783120000033'
			);
			await vi.waitFor(() => expect(feld.value).toBe('9783120000033'));
			expect(apiClient.post).toHaveBeenLastCalledWith('/api/buecher/aus-isbn', {
				isbn: '9783120000033'
			});
			expect(await screen.findByText('Das richtige Buch')).toBeTruthy();
		}
	);

	// „Zuordnen und bestellen“ gilt der Nummer im Feld, nicht der zuletzt gesuchten.
	it.each(['', '9783120000033'])(
		'verwirft den Vorschlag, sobald „%s“ im Feld steht',
		async (/** @type {string} */ nummer) => {
			const { screen } = await bisZumVorschlag();
			await fireEvent.input(screen.getByLabelText('ISBN der neuen Auflage'), {
				target: { value: nummer }
			});
			expect(screen.queryByText(neu.titel)).toBeNull();
			expect(screen.queryByRole('button', { name: 'Zuordnen und bestellen' })).toBeNull();
			expect(screen.getByRole('button', { name: 'Suchen' })).toBeTruthy();
		}
	);

	it('nimmt die Antwort nicht an, wenn inzwischen eine andere ISBN im Feld steht', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		const screen = render(NeueAuflageDialog, { zeile, onschliessen: vi.fn(), onbestellt: vi.fn() });
		const feld = screen.getByLabelText('ISBN der neuen Auflage');
		await fireEvent.input(feld, { target: { value: '9783120000026' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await fireEvent.input(feld, { target: { value: '9783120000033' } });
		antworte(antwort(neu));
		await vi.waitFor(() =>
			expect(screen.getByRole('button', { name: 'Suchen' }).hasAttribute('disabled')).toBe(false)
		);
		expect(screen.queryByText(neu.titel)).toBeNull();
	});

	// Die Anfrage läuft weiter, wenn der Dialog schließt (ui/dialogAnfrage). Ihre Antwort gilt der
	// Zeile und dem Titel vom Klick: Die Auflage kommt mit deren Menge in den Warenkorb.
	it('legt die Auflage in den Warenkorb, wenn der Dialog vor der Antwort zuging', async () => {
		const { screen, onbestellt, onschliessen } = await bisZumVorschlag({
			...neu,
			ist_lernmittel: true
		});
		vi.mocked(snackbars.addToast).mockClear();
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen und bestellen' }));
		await screen.rerender({ zeile: null });
		antworte(antwort({ auflagen: [] }));
		await vi.waitFor(() => expect(onbestellt).toHaveBeenCalled());

		expect(onbestellt.mock.calls[0][0]).toMatchObject({ id: 'neu', ist_lernmittel: true });
		expect(onbestellt.mock.calls[0][1]).toBe(4);
		expect(onschliessen).not.toHaveBeenCalled();
		expect(snackbars.addToast).toHaveBeenCalledTimes(1);
		expect(vi.mocked(snackbars.addToast).mock.calls[0][1]).toBe('success');
	});

	// Nach „Abbrechen“ steht schon der Dialog der nächsten Zeile offen; die späte Antwort der
	// vorigen gibt seinen Knopf nicht frei, solange seine eigene Suche läuft.
	it('lässt den Knopf der nächsten Zeile gesperrt, wenn die Antwort der vorigen spät kommt', async () => {
		const { screen, onbestellt } = await bisZumVorschlag({ ...neu, ist_lernmittel: true });
		/** @type {(antwort: any) => void} */
		let antworteA = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworteA = r)));
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen und bestellen' }));
		await screen.rerender({ zeile: null });
		await screen.rerender({ zeile: { ...zeile, id: 'b', titel: 'Fokus Deutsch 8' } });
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise(() => {}));
		await fireEvent.input(screen.getByLabelText('ISBN der neuen Auflage'), {
			target: { value: '9783120000033' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		expect(screen.getByRole('button', { name: 'Wird gesucht …' }).hasAttribute('disabled')).toBe(
			true
		);

		antworteA(antwort({ auflagen: [] }));
		await vi.waitFor(() => expect(onbestellt).toHaveBeenCalled());
		expect(screen.getByRole('button', { name: 'Wird gesucht …' }).hasAttribute('disabled')).toBe(
			true
		);
	});

	// Die Suche der vorigen Zeile schlägt in der nächsten keinen Titel vor.
	it('zeigt die späte Antwort einer Suche nicht im Dialog der nächsten Zeile', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		const screen = render(NeueAuflageDialog, { zeile, onschliessen: vi.fn(), onbestellt: vi.fn() });
		await fireEvent.input(screen.getByLabelText('ISBN der neuen Auflage'), {
			target: { value: '9783120000026' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await screen.rerender({ zeile: null });
		await screen.rerender({ zeile: { ...zeile, id: 'b', titel: 'Fokus Deutsch 8' } });
		antworte(antwort(neu));
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByText(neu.titel)).toBeNull();
		expect(screen.getByRole('button', { name: 'Suchen' })).toBeTruthy();
	});

	it('schlägt die Auflage aus der Zeile nicht als neue vor', async () => {
		const { screen } = await bisZumVorschlag({ ...neu, titel_id: 'alt', ist_lernmittel: true });
		expect(screen.getByText(/gehört schon zu diesem Buch/)).toBeTruthy();
		expect(
			screen.getByRole('button', { name: 'Zuordnen und bestellen' }).hasAttribute('disabled')
		).toBe(true);
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('meldet eine Abweisung beim Zuordnen im Dialog „Nicht zugeordnet“, legt nichts in den Warenkorb und ordnet auf Wunsch noch einmal zu', async () => {
		const { screen, onbestellt } = await bisZumVorschlag({ ...neu, ist_lernmittel: true });
		vi.mocked(apiClient.post).mockResolvedValueOnce(
			/** @type {any} */ (antwort({ error: 'nein' }, false, 400))
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen und bestellen' }));
		await vi.waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht zugeordnet'));
		expect(bestaetigungStore.anfrage?.text).toBe('Fehler 400');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(screen.queryByRole('alert')).toBeNull();
		expect(apiClient.put).not.toHaveBeenCalled();
		expect(onbestellt).not.toHaveBeenCalled();

		// return lauf.scheitert(…) wartet nicht auf die Antwort: Das finally gibt die Sperre gleich
		// frei, und „Erneut versuchen“ ordnet wirklich noch einmal zu.
		vi.mocked(apiClient.post).mockResolvedValueOnce(/** @type {any} */ (antwort({})));
		bestaetigungStore.antworten(true);
		await vi.waitFor(() => expect(onbestellt).toHaveBeenCalledTimes(1));
		const zuordnungen = vi
			.mocked(apiClient.post)
			.mock.calls.filter(([pfad]) => String(pfad).endsWith('/neue-auflage'));
		expect(zuordnungen).toHaveLength(2);
	});

	// Nach einer Zeitüberschreitung hat die Anfrage den Server erreicht und vielleicht einen Titel
	// angelegt oder zugeordnet. Der Satz „hat den Server nicht erreicht" stimmte dann nicht; die
	// Meldung nennt den Fehler, und ein zweiter Versuch legt nichts doppelt an.
	it('sagt nach einem Netzfehler nicht, die ISBN-Abfrage habe den Server nicht erreicht', async () => {
		vi.mocked(apiClient.post).mockRejectedValueOnce(
			new Error('Der Server hat nicht rechtzeitig geantwortet')
		);
		const screen = render(NeueAuflageDialog, { zeile, onschliessen: vi.fn(), onbestellt: vi.fn() });
		await fireEvent.input(screen.getByLabelText('ISBN der neuen Auflage'), {
			target: { value: '9783120000026' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Suchen' }));
		await vi.waitFor(() =>
			expect(screen.getByRole('alert').textContent).toContain(
				'Der Server hat nicht rechtzeitig geantwortet'
			)
		);
		expect(screen.getByRole('alert').textContent).not.toContain('nicht erreicht');
		expect(screen.getByRole('alert').closest('form'), 'unter dem Feld der ISBN').not.toBeNull();
	});

	it('sagt nach einem Netzfehler beim Zuordnen nicht, es habe den Server nicht erreicht', async () => {
		const { screen, onbestellt } = await bisZumVorschlag({ ...neu, ist_lernmittel: true });
		vi.mocked(apiClient.post).mockRejectedValueOnce(
			new Error('Der Server hat nicht rechtzeitig geantwortet')
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen und bestellen' }));
		await vi.waitFor(() =>
			expect(bestaetigungStore.anfrage?.text).toContain(
				'Der Server hat nicht rechtzeitig geantwortet'
			)
		);
		expect(bestaetigungStore.anfrage?.text).not.toContain('nicht erreicht');
		expect(onbestellt).not.toHaveBeenCalled();
	});
});
