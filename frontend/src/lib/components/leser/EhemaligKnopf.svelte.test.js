import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

// Das echte Modul bleibt, weil authStore beim Laden einen Haken darin anmeldet.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { patch: vi.fn() }
}));

import EhemaligKnopf from './EhemaligKnopf.svelte';
import { apiClient } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { richteDoppelklickSchutzEin } from '../../utils/doppelklick.js';

const patch = vi.mocked(/** @type {any} */ (apiClient).patch);
const meldung = () => snackbars.toasts[0];
const knopf = (/** @type {string} */ name) =>
	/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name }));

/** Die Antwort der Tür (internal/api/leser/leser_ehemalig.go, nenneEhemalig). @param {any} stand */
const antwort = (stand) => Response.json({ status: 'success', zugang_umgestellt: false, ...stand });

/** Rendert den Knopf so gebunden wie in der Akte. @param {any} angaben */
function zeige(angaben = {}) {
	const akte = $state({
		leser: { id: 'k1', vorname: 'Kora', nachname: 'Kern', art: 'lehrkraft', ...angaben }
	});
	const props = {
		get leser() {
			return akte.leser;
		},
		set leser(wert) {
			akte.leser = wert;
		}
	};
	return { akte, ...render(EhemaligKnopf, { props }) };
}

describe('EhemaligKnopf', () => {
	beforeEach(() => {
		patch.mockReset();
		snackbars.toasts = [];
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['edit_students'] };
	});
	afterEach(() => {
		authStore.currentUser = null;
	});

	it('markiert ohne Rückfrage, trägt den Stand in die Akte ein und sagt, was mit der Anmeldung ist', async () => {
		patch.mockResolvedValue(
			antwort({ ist_abgaenger: true, abgaenger_jahr: 2026, zugang_umgestellt: true })
		);
		const { akte } = zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));

		expect(patch).toHaveBeenCalledExactlyOnceWith('/api/schueler/k1', { ist_abgaenger: true });
		await waitFor(() => expect(knopf('Wieder aktiv setzen')).toBeTruthy());
		expect($state.snapshot(akte.leser)).toMatchObject({
			ist_abgaenger: true,
			abgaenger_jahr: 2026
		});
		expect(meldung().message).toBe(
			'Kora Kern steht jetzt unter „Ehemalige“ und kann sich nicht mehr anmelden'
		);
		expect(meldung().aktion?.label).toBe('Rückgängig');
	});

	it('„Rückgängig“ setzt die Person wieder aktiv und öffnet die Anmeldung', async () => {
		patch
			.mockResolvedValueOnce(
				antwort({ ist_abgaenger: true, abgaenger_jahr: 2026, zugang_umgestellt: true })
			)
			.mockResolvedValueOnce(
				antwort({ ist_abgaenger: false, abgaenger_jahr: 0, zugang_umgestellt: true })
			);
		const { akte } = zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));
		await waitFor(() => expect(meldung()?.aktion).toBeTruthy());
		meldung().aktion?.onClick();

		await waitFor(() =>
			expect(meldung().message).toBe(
				'Kora Kern steht wieder unter „Aktive Leser“ und kann sich wieder anmelden'
			)
		);
		expect(patch).toHaveBeenLastCalledWith('/api/schueler/k1', { ist_abgaenger: false });
		expect($state.snapshot(akte.leser)).toMatchObject({ ist_abgaenger: false, abgaenger_jahr: 0 });
		expect(meldung().aktion).toBeUndefined();
	});

	// Praktikum und Fachbereich haben keinen Zugang, und ein Konto, das schon vorher inaktiv war,
	// bleibt zu: Dann stimmte der Satz über die Anmeldung nicht.
	it('schweigt zur Anmeldung, wenn kein Zugang gewechselt hat', async () => {
		patch.mockImplementation(async (_pfad, { ist_abgaenger }) =>
			antwort({ ist_abgaenger, abgaenger_jahr: ist_abgaenger ? 2026 : 0 })
		);
		zeige({ art: 'praktikum' });
		await fireEvent.click(knopf('Als ehemalig markieren'));
		await waitFor(() => expect(meldung()?.message).toBe('Kora Kern steht jetzt unter „Ehemalige“'));
		await fireEvent.click(knopf('Wieder aktiv setzen'));
		await waitFor(() =>
			expect(meldung().message).toBe('Kora Kern steht wieder unter „Aktive Leser“')
		);
	});

	it('lässt die Akte stehen und nennt den Grund, wenn der Server ablehnt', async () => {
		const grund = 'Der eigene Eintrag lässt sich nicht als ehemalig markieren.';
		patch.mockResolvedValue(Response.json({ error: grund }, { status: 403 }));
		const { akte } = zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));

		await waitFor(() => expect(meldung()).toMatchObject({ message: grund, type: 'error' }));
		expect(akte.leser.ist_abgaenger).toBeUndefined();
		expect(knopf('Als ehemalig markieren').disabled).toBe(false);
	});

	it('ist bei einem Zugang ohne „Benutzer & Rechte verwalten“ abgeschaltet und sagt warum', () => {
		const grund = /Diese Person hat einen Zugang zu „Mein Portal“/;
		const ohne = zeige({ hat_zugang: true });
		expect(knopf('Als ehemalig markieren').disabled).toBe(true);
		expect(screen.getByText(grund)).toBeTruthy();
		ohne.unmount();

		authStore.currentUser = {
			rolle: 'mitarbeiter',
			permissions: ['edit_students', 'manage_users']
		};
		const mit = zeige({ hat_zugang: true });
		expect(knopf('Als ehemalig markieren').disabled).toBe(false);
		expect(screen.queryByText(grund)).toBeNull();
		mit.unmount();

		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['edit_students'] };
		zeige({ hat_zugang: false });
		expect(knopf('Als ehemalig markieren').disabled).toBe(false);
	});

	// Der Knopf kehrt seine Wirkung um: Der zweite Klick eines Doppelklicks nähme das Markieren zurück.
	it('überhört den zweiten Klick eines Doppelklicks', async () => {
		patch.mockResolvedValue(antwort({ ist_abgaenger: true, abgaenger_jahr: 2026 }));
		const schutzAus = richteDoppelklickSchutzEin(document);
		zeige();
		for (const [folge, name] of ['Als ehemalig markieren', 'Wieder aktiv setzen'].entries()) {
			await waitFor(() => expect(knopf(name)).toBeTruthy());
			await fireEvent.pointerDown(knopf(name));
			await fireEvent.click(knopf(name), { detail: folge + 1 });
		}
		schutzAus();

		expect(patch).toHaveBeenCalledOnce();
	});

	it('schickt keine zweite Anfrage, solange die erste läuft', async () => {
		patch.mockReturnValue(new Promise(() => {}));
		zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));
		await fireEvent.click(knopf('Als ehemalig markieren'));

		expect(patch).toHaveBeenCalledOnce();
	});

	it('nimmt „Rückgängig“ mit, wenn die Akte schließt', async () => {
		patch.mockResolvedValue(antwort({ ist_abgaenger: true, abgaenger_jahr: 2026 }));
		const { unmount } = zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));
		await waitFor(() => expect(meldung()?.aktion).toBeTruthy());
		unmount();

		expect(snackbars.toasts).toEqual([]);
	});

	it('meldet eine späte Antwort nach dem Schließen, ohne „Rückgängig“', async () => {
		let antworte = /** @type {(r: Response) => void} */ (() => {});
		patch.mockReturnValue(new Promise((loese) => (antworte = loese)));
		const { unmount } = zeige();
		await fireEvent.click(knopf('Als ehemalig markieren'));
		unmount();
		antworte(antwort({ ist_abgaenger: true, abgaenger_jahr: 2026 }));

		await waitFor(() => expect(meldung()?.message).toBe('Kora Kern steht jetzt unter „Ehemalige“'));
		expect(meldung().aktion).toBeUndefined();
	});
});
