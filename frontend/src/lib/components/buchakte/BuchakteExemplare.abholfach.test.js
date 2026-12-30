import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import BuchakteExemplare from './BuchakteExemplare.svelte';
import AbholfachDialog from '../ui/AbholfachDialog.svelte';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { apiClient } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {object} */ (await importOriginal()),
	apiClient: { put: vi.fn() }
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

// Stellt jemand in der Buchakte ein gesperrtes Exemplar auf „Verfügbar“ und wartet jemand auf den
// Titel, hat der Server es ihm zugeteilt: Die Akte sagt in einem Fenster, für wen es ins
// Abholfach gehört (wie nach dem Wareneingang), und lädt Exemplare und Vormerkungen neu.

const titel = { id: 't-1', title: 'Sternenfahrt', author: 'Anna Autorin' };

/** @param {object} antwort auch als Promise @param {object} [exemplar] */
async function speichereStatus(antwort, exemplar = {}) {
	vi.mocked(apiClient.put).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => antwort })
	);
	// Der Dialog hängt in App.svelte, neben der Akte.
	render(AbholfachDialog);
	const ladeAlles = vi.fn();
	const exemplare = [
		{
			id: 'ex-1',
			barcode_id: 'B-40025',
			ist_ausleihbar: false,
			zustand_notiz: 'Wasserschaden',
			...exemplar
		}
	];
	const screen = render(BuchakteExemplare, { props: { exemplare, titel, ladeAlles } });
	await fireEvent.click(screen.getByRole('button', { name: 'Status ändern' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
	return { screen, ladeAlles };
}

beforeEach(() => {
	abholfachStore.verwirf();
	authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['edit_copies', 'view_books'] };
	vi.mocked(apiClient.put).mockReset();
});

describe('Buchakte: Exemplar für einen Wartenden', () => {
	it('zeigt das Fenster „Ins Abholfach legen“ und lädt die Akte neu', async () => {
		const { screen, ladeAlles } = await speichereStatus({ abholfach_fuer: 'Nora Eiche, 07A' });

		const fenster = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(fenster.textContent).toContain('Sternenfahrt');
		expect(fenster.textContent).toContain('B-40025 · für Nora Eiche, 07A');
		expect(ladeAlles).toHaveBeenCalledWith('t-1');
	});

	it('zeigt das Fenster auch, wenn die Akte inzwischen zu ist', async () => {
		/** @type {(antwort: object) => void} */
		let gib = () => {};
		const { screen } = await speichereStatus(new Promise((ja) => (gib = ja)));
		screen.unmount();

		gib({ abholfach_fuer: 'Nora Eiche, 07A' });

		const fenster = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(fenster.textContent).toContain('B-40025 · für Nora Eiche, 07A');
	});

	it('zeigt kein Fenster, wenn niemand wartet', async () => {
		const { screen, ladeAlles } = await speichereStatus({});

		await vi.waitFor(() => expect(screen.queryByRole('button', { name: 'Speichern' })).toBeNull());
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(ladeAlles).not.toHaveBeenCalled();
	});

	// Lag das Exemplar im Abholfach, wartet dessen Vormerkung nach dem Sperren wieder: Die Akte lädt
	// neu, sonst stünde es weiter „Im Abholfach“ und die Vormerkung „Abholbereit“. War es im Regal für
	// ein Kind vorgemerkt, ist es jetzt ein anderes, das im Bestand sonst noch „verfügbar“ hieße.
	it.each([
		['im Abholfach lag', { im_abholfach: true }],
		['im Regal vorgemerkt war', { ist_vorgemerkt: true }]
	])('lädt ohne Fenster neu, wenn das Exemplar %s', async (_, exemplar) => {
		const { screen, ladeAlles } = await speichereStatus({}, exemplar);

		await vi.waitFor(() => expect(ladeAlles).toHaveBeenCalledWith('t-1'));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('Abbrechen zeigt kein Fenster', async () => {
		const exemplare = [{ id: 'ex-1', barcode_id: 'B-40025', ist_ausleihbar: true }];
		const screen = render(BuchakteExemplare, { props: { exemplare, titel, ladeAlles: vi.fn() } });
		await fireEvent.click(screen.getByRole('button', { name: 'Status ändern' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));

		expect(screen.queryByRole('button', { name: 'Speichern' })).toBeNull();
		expect(screen.queryByRole('dialog')).toBeNull();
	});
});
