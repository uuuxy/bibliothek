import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../../../lib/apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() },
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => `Fehler ${res.status}`)
}));
vi.mock('$lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiFetch, apiClient } from '../../../../lib/apiFetch.js';
import { melde } from '$lib/store.svelte.js';
import { snackbars } from '../../../../lib/stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../../../lib/stores/bestaetigung.svelte.js';
import AuflageZuordnenDialog from './AuflageZuordnenDialog.svelte';

// Der Dialog „Andere Auflage zuordnen". Material 3, Dialogs:
// „Disable confirming actions until a choice is made. Dismissive actions are never
// disabled." Dazu: Gehört der gewählte Titel schon zu einem Buch, kommen dessen Auflagen
// mit — das steht vor dem Klick da, und wenn die Nachfrage scheitert, sagt der Dialog das.

const treffer = {
	id: 'neu',
	title: 'Mathe 7',
	auflage: '4. Aufl.',
	erscheinungsjahr: 2023,
	istLernmittel: true,
	gesamt: 30,
	verfuegbar: 30,
	imZulauf: 0
};
const buecher = (liste) => ({ ok: true, status: 200, json: async () => liste });
const auflagen = (n) => ({
	ok: true,
	status: 200,
	json: async () => ({ auflagen: Array.from({ length: n }, (_, i) => ({ id: `a${i}` })) })
});

async function bisZumTreffer() {
	const onZugeordnet = vi.fn();
	const screen = render(AuflageZuordnenDialog, {
		props: { open: true, titelId: 'alt', bekannte: ['alt'], onZugeordnet }
	});
	await fireEvent.input(screen.getByLabelText('Andere Auflage suchen'), {
		target: { value: 'Mathe' }
	});
	await vi.advanceTimersByTimeAsync(250);
	return { screen, onZugeordnet };
}

beforeEach(() => {
	bestaetigungStore.antworten(null);
	vi.useFakeTimers();
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiClient.post).mockReset();
});
afterEach(() => {
	vi.useRealTimers();
});

describe('AuflageZuordnenDialog', () => {
	it('sagt „Kein Lernmittel gefunden“ erst, wenn der Server geantwortet hat', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (buecher([])));
		const screen = render(AuflageZuordnenDialog, {
			props: { open: true, titelId: 'alt', bekannte: ['alt'], onZugeordnet: vi.fn() }
		});
		await fireEvent.input(screen.getByLabelText('Andere Auflage suchen'), {
			target: { value: 'Mathe' }
		});
		expect(screen.queryByText('Kein Lernmittel gefunden')).toBeNull();
		await vi.advanceTimersByTimeAsync(250);
		expect(screen.getByText('Kein Lernmittel gefunden')).toBeTruthy();
	});

	it('sperrt „Zuordnen" bis zur Wahl, „Abbrechen" nie', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ (auflagen(1)));
		const { screen } = await bisZumTreffer();

		const zuordnen = screen.getByRole('button', { name: 'Zuordnen' });
		expect(zuordnen.hasAttribute('disabled')).toBe(true);
		expect(screen.getByRole('button', { name: 'Abbrechen' }).hasAttribute('disabled')).toBe(false);

		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		expect(zuordnen.hasAttribute('disabled')).toBe(false);
	});

	it('sagt vor dem Klick, dass Auflagen mitkommen', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ (auflagen(3)));
		const { screen } = await bisZumTreffer();
		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		expect(
			screen.getByText(/schon mit 2\s+anderen Auflagen zusammengefasst; alle kommen mit/)
		).toBeTruthy();
	});

	it('behauptet nichts, wenn die Nachfrage scheitert', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 500 }));
		const { screen } = await bisZumTreffer();
		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		expect(screen.getByText(/ließ sich nicht prüfen/)).toBeTruthy();
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“
	it('meldet eine Abweisung des Servers im Dialog „Nicht zugeordnet“ und reicht nichts weiter', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ (auflagen(1)));
		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 400 }));
		const { screen, onZugeordnet } = await bisZumTreffer();
		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen' }));
		await vi.advanceTimersByTimeAsync(0);

		expect(apiClient.post).toHaveBeenCalledWith('/api/buecher/titel/alt/auflagen', {
			titel_id: 'neu'
		});
		expect(bestaetigungStore.anfrage?.titel).toBe('Nicht zugeordnet');
		expect(bestaetigungStore.anfrage?.text).toBe('Fehler 400');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(screen.queryByRole('alert')).toBeNull();
		expect(onZugeordnet).not.toHaveBeenCalled();
	});

	// Nach einer Zeitüberschreitung hat die Zuordnung den Server erreicht und ist vielleicht
	// geschehen. Die Meldung nennt den Fehler statt „hat den Server nicht erreicht"; ein zweiter
	// Klick ordnet nichts doppelt zu (repository.verbindeWerke).
	it('sagt nach einem Netzfehler nicht, die Zuordnung habe den Server nicht erreicht', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ (auflagen(1)));
		vi.mocked(apiClient.post).mockRejectedValue(
			new Error('Der Server hat nicht rechtzeitig geantwortet')
		);
		const { screen, onZugeordnet } = await bisZumTreffer();
		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen' }));
		await vi.advanceTimersByTimeAsync(0);

		expect(bestaetigungStore.anfrage?.text).toContain(
			'Der Server hat nicht rechtzeitig geantwortet'
		);
		expect(bestaetigungStore.anfrage?.text).not.toContain('nicht erreicht');
		expect(onZugeordnet).not.toHaveBeenCalled();
	});

	// Die Anfrage läuft weiter, wenn der Dialog schließt (ui/dialogAnfrage). Ihre Antwort gilt der
	// Wahl vom Klick und meldet den Erfolg, nicht einen Fehler.
	it('meldet die Zuordnung, wenn der Dialog vor der Antwort zuging', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (buecher([treffer])))
			.mockResolvedValueOnce(/** @type {any} */ (buecher([])))
			.mockResolvedValueOnce(/** @type {any} */ (auflagen(1)));
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockReturnValueOnce(new Promise((r) => (antworte = r)));
		vi.mocked(melde).mockClear();
		const toast = vi.spyOn(snackbars, 'addToast');
		const { screen, onZugeordnet } = await bisZumTreffer();
		await fireEvent.click(screen.getByRole('button', { name: /4\. Aufl\. · 2023/ }));
		await vi.advanceTimersByTimeAsync(0);
		await fireEvent.click(screen.getByRole('button', { name: 'Zuordnen' }));
		await screen.rerender({ open: false });
		antworte(auflagen(2));
		await vi.advanceTimersByTimeAsync(0);

		expect(onZugeordnet).toHaveBeenCalledWith([{ id: 'a0' }, { id: 'a1' }]);
		expect(melde).toHaveBeenCalledWith('Zugeordnet: 4. Aufl. · 2023', 'success');
		expect(toast).not.toHaveBeenCalled();
		toast.mockRestore();
	});
});
