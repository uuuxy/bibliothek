import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, fireEvent, screen } from '@testing-library/svelte';
import Inventur from './Inventur.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { spieleFehlerton } from '../../utils/audio.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

const LAUF = { session_id: 's1', label: 'Alles', erwartet: 3, fehlend: 1, gestartet_am: '' };
const feld = () => screen.queryByLabelText('Barcode scannen');
const meldungen = () => snackbars.toasts.map((t) => t.message);
/** @param {string} name */
const klicke = async (name) => fireEvent.click(await screen.findByRole('button', { name }));

/** Tippt wie ein Handscanner in das Element, das den Fokus hat. */
async function scanne() {
	for (const key of [...'B-40007', 'Enter']) {
		await fireEvent.keyDown(document.activeElement ?? document.body, { key });
	}
}

beforeEach(() => {
	vi.mocked(spieleFehlerton).mockClear();
	for (const { id } of [...snackbars.toasts]) snackbars.removeToast(id);
	authStore.currentUser = /** @type {any} */ ({
		rolle: 'mitarbeiter',
		permissions: ['inventory_scan', 'manage_inventory']
	});
	document.elementFromPoint = () => feld();
	vi.mocked(apiFetch).mockImplementation(async (pfad) => {
		const liste = String(pfad).startsWith('/api/inventur/sessions') ? [LAUF] : [];
		return /** @type {any} */ ({ ok: true, status: 200, json: async () => liste });
	});
	render(Inventur);
});
afterEach(() => {
	bestaetigungStore.antworten(null);
	authStore.currentUser = null;
	cleanup();
});

// Ein Buch, dessen Scan verpufft, steht beim Abschluss als Verlust da, obwohl es jemand in der Hand hatte.
describe('Inventur: Kein Scan geht still verloren', () => {
	it('holt den nächsten Scan nach einem Klick neben das Feld hinein', async () => {
		await klicke('Fortsetzen');
		feld()?.blur();
		expect(document.activeElement).toBe(document.body);
		await fireEvent.keyDown(document.body, { key: 'B' });
		expect(document.activeElement).toBe(feld());
	});

	it('meldet einen Scan in die Rückfrage vor dem Abschluss und lässt sie offen', async () => {
		await klicke('Fortsetzen');
		await klicke('Inventur abschließen');
		await vi.waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		await scanne();
		expect(meldungen()).toEqual([
			'Das Buch ist nicht gezählt: Erst das Fenster schließen, dann scannen'
		]);
		expect(spieleFehlerton).toHaveBeenCalledOnce();
		expect(bestaetigungStore.anfrage).toBeTruthy();
	});

	it('sagt in der Übersicht nichts: Dort wird nicht gescannt', async () => {
		await klicke('Verwerfen');
		await vi.waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		await scanne();
		expect(meldungen()).toEqual([]);
	});
});
