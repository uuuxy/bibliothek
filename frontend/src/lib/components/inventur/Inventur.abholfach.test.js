import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, cleanup, fireEvent, waitFor } from '@testing-library/svelte';
import Inventur from './Inventur.svelte';
import AbholfachDialog from '../ui/AbholfachDialog.svelte';
import { apiFetch } from '../../apiFetch.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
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
const ZWEITER = { exemplar_id: 'ex-2', barcode_id: 'B-40026', titel: 'Wolkenfahrt' };

/** Öffnet den Bericht des früheren Laufs und hakt das Buch als gefunden ab.
 * @param {unknown} fund die Antwort des Servers auf den Fund, auch als Promise
 * @param {unknown} [zweiterFund] die auf den Fund des zweiten Buchs */
async function meldeFund(fund, zweiterFund) {
	authStore.currentUser = /** @type {any} */ ({
		rolle: 'mitarbeiter',
		permissions: ['inventory_scan', 'manage_inventory']
	});
	vi.mocked(apiFetch).mockImplementation(async (pfad) => {
		const p = String(pfad);
		let daten = /** @type {unknown} */ ([]);
		if (p.startsWith('/api/inventur/abgeschlossen')) daten = { laeufe: [LAUF] };
		else if (p.startsWith('/api/inventur/fehlbestand')) daten = [VERLUST, ZWEITER];
		else if (p.endsWith('/gefunden')) daten = await (p.includes('ex-2') ? zweiterFund : fund);
		return /** @type {any} */ ({ ok: true, status: 200, json: async () => daten });
	});
	// Der Dialog hängt in App.svelte, neben der Ansicht.
	render(AbholfachDialog);
	const screen = render(Inventur);
	await fireEvent.click(await screen.findByRole('button', { name: 'Fehlbestand' }));
	await fireEvent.click(
		await screen.findByRole('checkbox', { name: /^Sternenfahrt als gefunden/ })
	);
	return screen;
}

afterEach(() => {
	cleanup();
	abholfachStore.verwirf();
	vi.mocked(apiFetch).mockReset();
});

describe('Inventur: gefundenes Buch für einen Wartenden', () => {
	it('zeigt das Fenster „Ins Abholfach legen“', async () => {
		const screen = await meldeFund({ abholfach_fuer: 'Nora Eiche, 07A' });

		const fenster = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(fenster.textContent).toContain('Sternenfahrt');
		expect(fenster.textContent).toContain('B-40025 · für Nora Eiche, 07A');
	});

	it('bleibt stehen, wenn auf das nächste gefundene niemand wartet', async () => {
		/** @type {((fund: any) => void)[]} */
		const gib = [];
		const spaeter = () => new Promise((ja) => gib.push(ja));
		const screen = await meldeFund(spaeter(), spaeter());
		await fireEvent.click(screen.getByRole('checkbox', { name: /^Wolkenfahrt als gefunden/ }));
		gib[0]({ abholfach_fuer: 'Nora Eiche, 07A' });
		await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		gib[1]({});
		await waitFor(() =>
			expect(screen.queryByRole('checkbox', { name: /^Wolkenfahrt/ })).toBeNull()
		);

		const fenster = screen.getByRole('dialog', { name: 'Ins Abholfach legen' });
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
