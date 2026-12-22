import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

// „Einmalig ignorieren" und „Sperre aufheben" folgen dem Recht ihrer Route:
// Der Server lässt override_block nur mit override_warnings wirken (internal/api/theke/eingabe.go),
// und PATCH …/lock verlangt lock_students. Sichtbarkeit = hatRecht
// (frontend-hygiene-rechte.test.js), nicht Rolle.
//
// Seit dem 24.09.2026 entscheidet das Merkmal des Servers, welcher der beiden Knöpfe steht:
// Eine Sperre am Leser (X-Sperre: leser) lässt sich nur aufheben, ein Hinweis
// (X-Sperre: uebergehbar) nur einmalig übergehen.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn(), patch: vi.fn() },
	registriereSitzungAbgelaufenHandler: vi.fn()
}));
vi.mock('../../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn(), appState: {} }));

import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { apiClient } from '../../apiFetch.js';

// Nach jedem Fall die Zeitgeber der Theke stoppen. `scanfeldWiederScharfstellen` plant
// einen Fokussprung über 50 ms, der `document` anfasst — endet die Datei vorher, baut
// Vitest jsdom ab, und der Rückruf reisst den GANZEN Lauf rot („Unhandled Errors:
// document is not defined"), obwohl jeder Test grün ist. Genau so stand die CI am
// 16.09.2026. Belegt in stores/omniboxZeitgeber.test.js.
afterEach(() => omniboxStore.stoppeZeitgeber());

import { authStore } from '../../stores/authStore.svelte.js';
import OmniboxSperrHinweis from './OmniboxSperrHinweis.svelte';
import { serverAntwort } from '../../serverAntwort.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

/** @param {'leser' | 'uebergehbar'} art */
function sperre(art) {
	omniboxStore.sperrHinweis = {
		message:
			art === 'leser'
				? 'Die Ausleihe ist gesperrt: Manuelle Sperre: Ausweis verloren'
				: 'Die Ausleihe ist gesperrt: 1 unbezahlter Schadensfall offen',
		query: 'B-1',
		art
	};
}

/** @param {string[]} [permissions] */
const mitRecht = (permissions = ['lock_students', 'override_warnings']) =>
	(authStore.currentUser = { rolle: 'helfer', permissions });
const ohneRecht = () =>
	(authStore.currentUser = { rolle: 'helfer', permissions: ['view_students', 'edit_students'] });

describe('OmniboxSperrHinweis', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
		omniboxStore.aktiverLeser = {
			id: 's1',
			vorname: 'Anna',
			nachname: 'Probe',
			is_manually_blocked: true
		};
	});

	it('Sperre am Leser: nur Aufheben, kein Übergehen', () => {
		mitRecht();
		sperre('leser');
		const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(screen.getByText(/Ausleihe blockiert/)).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Sperre aufheben' })).toBeTruthy();
		expect(screen.queryByText(/Einmalig ignorieren/)).toBeNull();
	});

	it('Hinweis: nur einmalig Übergehen, kein Aufheben', () => {
		mitRecht();
		sperre('uebergehbar');
		const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(screen.getByText(/Einmalig ignorieren/)).toBeTruthy();
		expect(screen.queryByText(/Sperre aufheben/)).toBeNull();
	});

	it('ohne das Recht, auch mit „Leser bearbeiten“: kein Knopf, der Satz nennt, was fehlt', () => {
		ohneRecht();
		sperre('leser');
		let screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(
			screen.getByText(/Aufheben braucht das Recht „Ausleihsperre setzen und aufheben“/)
		).toBeTruthy();
		expect(screen.queryByText(/Sperre aufheben/)).toBeNull();
		expect(screen.getByText(/Abbrechen/)).toBeTruthy();
		screen.unmount();

		sperre('uebergehbar');
		screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(
			screen.getByText(/Übergehen braucht das Recht „Hinweise an der Theke übergehen“/)
		).toBeTruthy();
		expect(screen.queryByText(/Einmalig ignorieren/)).toBeNull();
	});

	// Zwei Rechte, zwei Türen: Wer Sperren aufhebt, übergeht damit noch keinen Hinweis, und umgekehrt.
	it.each(
		/** @type {const} */ ([
			['leser', 'lock_students', /Sperre aufheben/],
			['uebergehbar', 'override_warnings', /Einmalig ignorieren/]
		])
	)('der Knopf zu „%s“ folgt nur %s', (art, recht, knopf) => {
		const anderes = recht === 'lock_students' ? 'override_warnings' : 'lock_students';
		mitRecht([anderes]);
		sperre(art);
		const ohne = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(ohne.queryByRole('button', { name: knopf })).toBeNull();
		ohne.unmount();

		mitRecht([recht]);
		const mit = render(OmniboxSperrHinweis, { onReload: () => {} });
		expect(mit.getByRole('button', { name: knopf })).toBeTruthy();
	});

	// Wie in jeder Rückfrage: „Abbrechen“ links, die Aktion rechts, beide gleich groß.
	it.each(/** @type {const} */ (['leser', 'uebergehbar']))(
		'„Abbrechen“ steht vor der Aktion (%s)',
		(art) => {
			mitRecht();
			sperre(art);
			const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
			const knoepfe = screen.getAllByRole('button');
			expect(knoepfe.map((k) => k.textContent?.trim())).toEqual([
				'Abbrechen',
				art === 'leser' ? 'Sperre aufheben' : 'Einmalig ignorieren'
			]);
		}
	);

	// Ein Handscanner schickt nach jedem Scan ein Enter. Der erste Fokus steht deshalb auf
	// „Abbrechen" — ein Scan bei offenem Dialog darf weder aufheben noch übergehen.
	for (const art of /** @type {const} */ (['leser', 'uebergehbar'])) {
		it(`der erste Fokus steht auf „Abbrechen" (${art})`, async () => {
			mitRecht();
			sperre(art);
			const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
			await vi.waitFor(() =>
				expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Abbrechen' }))
			);
		});
	}

	it('Aufheben geht über die Sperr-Tür und wiederholt den Scan ohne Übergehen', async () => {
		mitRecht();
		sperre('leser');
		vi.mocked(apiClient.patch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ id: 's1', is_manually_blocked: false, ist_gesperrt: false })
			})
		);
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ type: 'info' }) })
		);
		const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		await fireEvent.click(screen.getByRole('button', { name: 'Sperre aufheben' }));

		await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalled());
		expect(apiClient.patch).toHaveBeenCalledWith('/api/admin/students/s1/lock', {
			is_locked: false
		});
		expect(apiClient.post).toHaveBeenCalledWith(
			'/api/action',
			expect.objectContaining({ query: 'B-1', override_block: false })
		);
		expect(omniboxStore.aktiverLeser?.is_manually_blocked).toBe(false);
		expect(omniboxStore.sperrHinweis).toBeNull();
	});

	it('scheitert das Aufheben, steht der Grund im Dialog (M3: Fehler der Bestätigung im Dialog)', async () => {
		mitRecht();
		sperre('leser');
		vi.mocked(apiClient.patch).mockResolvedValue(
			serverAntwort(409, { error: 'Ein anonymisierter Datensatz bleibt gesperrt.' })
		);
		const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
		await fireEvent.click(screen.getByRole('button', { name: 'Sperre aufheben' }));

		await vi.waitFor(() =>
			expect(screen.getByRole('alert').textContent).toContain(
				'Ein anonymisierter Datensatz bleibt gesperrt.'
			)
		);
		expect(apiClient.post).not.toHaveBeenCalled();
		expect(omniboxStore.sperrHinweis).not.toBeNull();
	});

	// „Abbrechen“ geht auch, solange das Aufheben läuft. Danach steht womöglich schon der Hinweis
	// zum nächsten Leser da; die Antwort gehört nicht zu ihm.
	describe('Antwort nach „Abbrechen“', () => {
		/** Aufheben, abbrechen, der nächste Hinweis; @param {any} antwort kommt erst danach. */
		async function spaet(antwort) {
			mitRecht();
			sperre('leser');
			/** @type {(wert: any) => void} */
			let gib = () => {};
			vi.mocked(apiClient.patch).mockReturnValue(
				/** @type {any} */ (new Promise((ja) => (gib = ja)))
			);
			const screen = render(OmniboxSperrHinweis, { onReload: () => {} });
			await fireEvent.click(screen.getByRole('button', { name: 'Sperre aufheben' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
			sperre('uebergehbar');
			await vi.waitFor(() => expect(screen.getByText(/Einmalig ignorieren/)).toBeTruthy());
			gib(antwort);
			return screen;
		}

		it('ein Fehler steht in der Snackbar, nicht im nächsten Hinweis', async () => {
			const screen = await spaet(serverAntwort(409, { error: 'Bleibt gesperrt.' }));
			await vi.waitFor(() =>
				expect(snackbars.toasts.map((m) => m.message)).toEqual(['Bleibt gesperrt.'])
			);
			expect(screen.queryByRole('alert')).toBeNull();
		});

		it('ein Erfolg lässt den nächsten Hinweis stehen und wiederholt keinen Scan', async () => {
			await spaet(serverAntwort(200, { is_manually_blocked: false, ist_gesperrt: false }));
			await vi.waitFor(() =>
				expect(snackbars.toasts.map((m) => m.message)).toEqual(['Sperre für Anna Probe aufgehoben'])
			);
			expect(omniboxStore.sperrHinweis?.art).toBe('uebergehbar');
			expect(apiClient.post).not.toHaveBeenCalled();
		});
	});
});
