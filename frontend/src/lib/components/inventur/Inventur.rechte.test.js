import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, fireEvent, waitFor } from '@testing-library/svelte';
import Inventur from './Inventur.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

const LAUF = { session_id: 's1', label: 'Alles', erwartet: 3, fehlend: 1, gestartet_am: '' };
const abgerufen = () => vi.mocked(apiFetch).mock.calls.map(([pfad]) => String(pfad));

/** @param {string[]} rechte */
function melde(rechte) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
}

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockImplementation(async (pfad) => {
		const liste = String(pfad).startsWith('/api/inventur/sessions') ? [LAUF] : [];
		return /** @type {any} */ ({ ok: true, status: 200, json: async () => liste });
	});
});

afterEach(cleanup);

// Der Menüpunkt hängt an inventory_scan; Starten, Abschließen, Verwerfen und die früheren Läufe
// verlangt der Server mit manage_inventory. Wer nur scannen darf, bekäme bei jedem Öffnen und
// jedem dieser Knöpfe eine Ablehnung.
describe('Inventur nach Rechten', () => {
	it('fragt mit inventory_scan allein nur die laufenden Inventuren ab', async () => {
		melde(['inventory_scan']);
		const screen = render(Inventur);

		await screen.findByRole('button', { name: 'Fortsetzen' });
		expect(screen.queryByRole('button', { name: 'Inventur starten' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Verwerfen' })).toBeNull();
		expect(screen.queryByText('Keine Inventur aktiv')).toBeNull();
		expect(abgerufen()).toEqual(['/api/inventur/sessions']);

		await fireEvent.click(screen.getByRole('button', { name: 'Fortsetzen' }));
		expect(screen.getByLabelText('Barcode scannen')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Inventur abschließen' })).toBeNull();
	});

	it('bietet mit manage_inventory alles an und lädt die Listen für den Start', async () => {
		melde(['inventory_scan', 'manage_inventory']);
		const screen = render(Inventur);

		await screen.findByRole('button', { name: 'Verwerfen' });
		expect(screen.getByRole('button', { name: 'Inventur starten' })).toBeTruthy();
		await waitFor(() =>
			expect(abgerufen()).toEqual([
				'/api/inventur/sessions',
				'/api/signaturen',
				'/api/faecher',
				'/api/inventur/abgeschlossen'
			])
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Fortsetzen' }));
		expect(screen.getByRole('button', { name: 'Inventur abschließen' })).toBeTruthy();
	});
});

// Läuft eine Inventur, steht sie oben mit „Fortsetzen“; „Inventur starten“ folgt als Nebenknopf.
// Ein Leerzustand „Keine Inventur aktiv“ darüber widerspräche der Liste darunter.
describe('Inventur: die laufende zuerst', () => {
	it('zeigt den Leerzustand nur, wenn keine läuft', async () => {
		melde(['inventory_scan', 'manage_inventory']);
		const screen = render(Inventur);
		const weiter = await screen.findByRole('button', { name: 'Fortsetzen' });
		expect(screen.queryByText('Keine Inventur aktiv')).toBeNull();
		const starten = screen.getByRole('button', { name: 'Inventur starten' });
		expect(weiter.compareDocumentPosition(starten) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		cleanup();

		vi.mocked(apiFetch).mockImplementation(
			async () => /** @type {any} */ ({ ok: true, status: 200, json: async () => [] })
		);
		const leer = render(Inventur);
		expect(await leer.findByText('Keine Inventur aktiv')).toBeTruthy();
		expect(leer.getByRole('button', { name: 'Inventur starten' })).toBeTruthy();
		expect(leer.queryByRole('button', { name: 'Fortsetzen' })).toBeNull();
	});

	// Kam die Liste nicht, weiß die Seite nicht, ob eine läuft: Dann steht nur der Ladefehler mit
	// „Erneut versuchen“, kein „Keine Inventur aktiv“, das zum Start einlädt.
	it('behauptet ohne die Liste keinen Leerzustand', async () => {
		melde(['inventory_scan', 'manage_inventory']);
		vi.mocked(apiFetch).mockImplementation(async (pfad) => {
			if (String(pfad).startsWith('/api/inventur/sessions'))
				throw new Error('Die Datenbank antwortet nicht');
			return /** @type {any} */ ({ ok: true, status: 200, json: async () => [] });
		});
		const screen = render(Inventur);
		expect(await screen.findByText('Laufende Inventuren nicht geladen')).toBeTruthy();
		expect(screen.queryByText('Keine Inventur aktiv')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Inventur starten' })).toBeNull();
	});
});
