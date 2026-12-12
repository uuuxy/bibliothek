import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { patch: vi.fn() }
}));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import Leserakte from './Leserakte.svelte';

// Eine Anfrage läuft weiter, wenn ihre Maske schließt. Ihre Antwort schließt und beschreibt nur,
// woraus sie kam; was danach offen steht, gehört zu einer anderen Eingabe oder einem anderen Leser.

/** @type {(wert: any) => void} */
let gib = () => {};
const meldungen = () => snackbars.toasts.map((t) => t.message);
const klicke = (/** @type {string | RegExp} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));
const vorname = () => /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Vorname/));

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const id = /schueler\/([AB])$/.exec(String(url))?.[1];
		if (!id) return serverAntwort(200, []);
		const jahr = id === 'A' ? 2030 : 2028;
		const akte = { id, vorname: 'Kind', nachname: id, klasse: '05A', art: 'schueler' };
		return serverAntwort(200, { ...akte, barcode_id: `S-${id}`, abgaenger_jahr: jahr });
	});
	vi.mocked(apiClient.patch).mockImplementation(
		() => /** @type {any} */ (new Promise((ja) => (gib = ja)))
	);
});
afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	bestaetigungStore.antworten(null);
	authStore.currentUser = null;
});

/** @param {string} id */
const zeigt = (id) =>
	waitFor(() => expect(screen.getAllByText(`Kind ${id}`).length).toBeGreaterThan(0));

async function akteVonA() {
	const ansicht = render(Leserakte, { leser: { id: 'A' }, onDeselect: vi.fn() });
	await zeigt('A');
	return ansicht;
}

describe('Leserakte: die Antwort kommt nach dem Schließen', () => {
	it('Stammdaten: die neu geöffnete Maske bleibt mit dem Getippten offen', async () => {
		await akteVonA();
		await klicke('Bearbeiten');
		await fireEvent.input(vorname(), { target: { value: 'Erster' } });
		await klicke('Speichern');
		await klicke('Zurück');
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(screen.queryByLabelText(/^Vorname/)).toBeNull());
		await klicke('Bearbeiten');
		await fireEvent.input(vorname(), { target: { value: 'Zweiter' } });

		gib(serverAntwort(200, {}));
		await waitFor(() => expect(meldungen()).toContain('Änderungen gespeichert'));

		expect(/** @type {any} */ (screen.queryByLabelText(/^Vorname/))?.value).toBe('Zweiter');
	});

	/** Das Abgangsjahr von A auf 2031, die Antwort steht noch aus. */
	async function jahrUnterwegs() {
		const ansicht = await akteVonA();
		await klicke(/^Abgang 2030/);
		await fireEvent.input(screen.getByLabelText('Abgangsjahr'), { target: { value: '2031' } });
		await klicke('Speichern');
		return ansicht;
	}

	it('Abgangsjahr: der nächste Leser behält seines', async () => {
		const ansicht = await jahrUnterwegs();
		await ansicht.rerender({ leser: { id: 'B' } });
		await zeigt('B');

		gib(serverAntwort(200, {}));
		await new Promise((r) => setTimeout(r, 20));

		expect(screen.getByRole('button', { name: /^Abgang/ }).textContent).toContain('Abgang 2028');
	});

	it('Abgangsjahr: ein Fehler nach dem Wechsel steht in der Snackbar', async () => {
		const ansicht = await jahrUnterwegs();
		await ansicht.rerender({ leser: { id: 'B' } });
		await zeigt('B');

		gib(serverAntwort(409, { error: 'Nicht gespeichert: Der Leser ist anonymisiert' }));

		await waitFor(() =>
			expect(meldungen()).toEqual(['Nicht gespeichert: Der Leser ist anonymisiert'])
		);
	});

	it('Abgangsjahr: nach „Abbrechen“ zeigt die Akte das gespeicherte Jahr', async () => {
		await jahrUnterwegs();
		await klicke('Abbrechen');

		gib(serverAntwort(200, {}));

		await waitFor(() =>
			expect(screen.getByRole('button', { name: /^Abgang/ }).textContent).toContain('Abgang 2031')
		);
	});
});
