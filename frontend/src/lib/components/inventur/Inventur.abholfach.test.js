import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, cleanup, fireEvent, waitFor } from '@testing-library/svelte';
import Inventur from './Inventur.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// Ein als Verlust gebuchtes Buch taucht wieder auf, und jemand wartet auf den Titel: Der Server
// hat es ihm zugeteilt, und die Inventur sagt in einem Fenster, für wen es ins Abholfach gehört.

const LAUF = {
	session_id: 's1',
	label: 'Inventur 2026',
	abgeschlossen_am: '2026-12-01T10:00:00Z',
	erwartet: 3,
	fehlend: 1
};
const VERLUST = { exemplar_id: 'ex-1', barcode_id: 'B-40025', titel: 'Sternenfahrt' };

/** Öffnet den Bericht des früheren Laufs und hakt das Buch als gefunden ab.
 * @param {Record<string, unknown>} fund die Antwort des Servers auf den Fund */
async function meldeFund(fund) {
	authStore.currentUser = /** @type {any} */ ({
		rolle: 'mitarbeiter',
		permissions: ['inventory_scan', 'manage_inventory']
	});
	vi.mocked(apiFetch).mockImplementation(async (pfad) => {
		const p = String(pfad);
		let daten = /** @type {unknown} */ ([]);
		if (p.startsWith('/api/inventur/abgeschlossen')) daten = { laeufe: [LAUF] };
		else if (p.startsWith('/api/inventur/fehlbestand')) daten = [VERLUST];
		else if (p.endsWith('/gefunden')) daten = fund;
		return /** @type {any} */ ({ ok: true, status: 200, json: async () => daten });
	});
	const screen = render(Inventur);
	await fireEvent.click(await screen.findByRole('button', { name: 'Fehlbestand' }));
	await fireEvent.click(
		await screen.findByRole('checkbox', { name: /^Sternenfahrt als gefunden/ })
	);
	return screen;
}

afterEach(() => {
	cleanup();
	vi.mocked(apiFetch).mockReset();
});

describe('Inventur: gefundenes Buch für einen Wartenden', () => {
	it('zeigt das Fenster „Ins Abholfach legen“', async () => {
		const screen = await meldeFund({ abholfach_fuer: 'Nora Eiche, 07A' });

		const fenster = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(fenster.textContent).toContain('Sternenfahrt');
		expect(fenster.textContent).toContain('B-40025 · für Nora Eiche, 07A');
	});

	it('zeigt kein Fenster, wenn niemand wartet', async () => {
		const screen = await meldeFund({});

		await waitFor(() =>
			expect(screen.queryByRole('checkbox', { name: /^Sternenfahrt/ })).toBeNull()
		);
		expect(screen.queryByRole('dialog')).toBeNull();
	});
});
