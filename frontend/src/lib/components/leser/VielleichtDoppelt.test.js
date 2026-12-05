import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(),
	apiGet: vi.fn(async () => []),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import Schuelerdatei from './Schuelerdatei.svelte';

// „Vielleicht doppelt“ an der ganzen Leserdatei: Reiter, Karte, Nein und Zusammenführen mit dem
// vorhandenen Dialog. Welche Paare der Server bildet, prüft internal/lusd/doppelt_test.go.

const kandidat = (/** @type {any} */ mehr) => ({
	klasse: '07B',
	geburtsdatum: '2013-03-14',
	ist_abgaenger: false,
	ist_gesperrt: false,
	art: 'schueler',
	is_manually_blocked: false,
	offene_buecher: 0,
	...mehr
});
const ALT = kandidat({ id: 'a-1', vorname: 'Lena', nachname: 'Schmidt', barcode_id: 'A-00234' });
const NEU = kandidat({
	id: 'b-1',
	vorname: 'Lena',
	nachname: 'Schmitt',
	barcode_id: 'A-01022',
	offene_buecher: 2
});

/** @type {any[]} */
let paare = [];
const ADMIN = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });

async function oeffneReiter() {
	authStore.currentUser = ADMIN;
	render(Schuelerdatei);
	await fireEvent.click(await screen.findByRole('tab', { name: 'Vielleicht doppelt' }));
	return screen.getByText('A-01022').closest('li');
}

describe('Leserdatei: Vielleicht doppelt', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		paare = [{ a: ALT, b: NEU }];
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			Response.json(url === '/api/schueler/vielleicht-doppelt' ? paare : [])
		);
	});
	afterEach(() => {
		authStore.currentUser = vorher;
		vi.clearAllMocks();
	});

	it('steht vor dem Papierkorb und zeigt je Paar beide Datensätze ohne Rahmen in der Karte', async () => {
		const karte = await oeffneReiter();
		const reiter = screen.getAllByRole('tab').map((r) => r.textContent?.trim());
		expect(reiter.indexOf('Vielleicht doppelt')).toBe(reiter.indexOf('Papierkorb') - 1);
		expect(karte?.textContent).toMatch(/Lena\s+Schmidt[\s\S]*A-00234[\s\S]*Lena\s+Schmitt/);
		expect(karte?.textContent).toContain('2 offene Ausleihen');
		expect(karte?.querySelectorAll('.rounded-xl')).toHaveLength(0);
	});

	it('„Nicht doppelt“ nimmt die Karte weg, mit der letzten geht der Reiter', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(new Response(null, { status: 204 }));
		const karte = /** @type {HTMLElement} */ (await oeffneReiter());
		await fireEvent.click(within(karte).getByRole('button', { name: 'Nicht doppelt' }));
		expect(apiClient.post).toHaveBeenCalledWith('/api/schueler/nicht-doppelt', {
			leser_ids: ['a-1', 'b-1']
		});
		await waitFor(() =>
			expect(screen.queryByRole('tab', { name: 'Vielleicht doppelt' })).toBeNull()
		);
		expect(screen.getByRole('tab', { name: 'Aktive Leser' }).ariaSelected).toBe('true');
	});

	it('ein gescheitertes Nein nennt den Grund des Servers und lädt nach', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			Response.json({ error: 'Einer der beiden Leser wurde nicht gefunden' }, { status: 404 })
		);
		const karte = /** @type {HTMLElement} */ (await oeffneReiter());
		paare = [];
		await fireEvent.click(within(karte).getByRole('button', { name: 'Nicht doppelt' }));
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Einer der beiden Leser wurde nicht gefunden',
				'error'
			)
		);
		await waitFor(() =>
			expect(screen.queryByRole('tab', { name: 'Vielleicht doppelt' })).toBeNull()
		);
	});

	it('„Zusammenführen“ öffnet den Dialog mit dem Paar, ohne Suche; der ältere bleibt', async () => {
		const karte = /** @type {HTMLElement} */ (await oeffneReiter());
		await fireEvent.click(within(karte).getByRole('button', { name: 'Zusammenführen' }));
		const dialog = await screen.findByRole('dialog', { name: 'Datensatz zusammenführen' });
		expect(within(dialog).queryByLabelText('Anderen Datensatz suchen')).toBeNull();
		expect(within(dialog).queryByRole('button', { name: 'Auswahl aufheben' })).toBeNull();
		expect(dialog.textContent).toMatch(
			/Dieser Datensatz[\s\S]*A-00234[\s\S]*Anderer Datensatz[\s\S]*A-01022/
		);

		vi.mocked(apiClient.post).mockResolvedValue(
			Response.json({ ziel_id: 'a-1', vorname: 'Lena', nachname: 'Schmidt', klasse: '07B' })
		);
		paare = [];
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Zusammenführen' }));
		expect(apiClient.post).toHaveBeenCalledWith('/api/schueler/a-1/zusammenfuehren', {
			quelle_id: 'b-1'
		});
		await waitFor(() =>
			expect(screen.queryByRole('tab', { name: 'Vielleicht doppelt' })).toBeNull()
		);
	});

	it('ohne das Recht zum Zusammenführen fragt die Leserdatei nicht und zeigt keinen Reiter', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_students']
		});
		render(Schuelerdatei);
		await screen.findByRole('tab', { name: 'Aktive Leser' });
		expect(apiFetch).not.toHaveBeenCalledWith('/api/schueler/vielleicht-doppelt');
		expect(screen.queryByRole('tab', { name: 'Vielleicht doppelt' })).toBeNull();
	});

	it('ein gescheiterter Abruf lässt den Reiter weg', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			url === '/api/schueler/vielleicht-doppelt'
				? Response.json({ error: 'kaputt' }, { status: 500 })
				: Response.json([])
		);
		vi.spyOn(console, 'error').mockImplementation(() => {});
		authStore.currentUser = ADMIN;
		render(Schuelerdatei);
		await waitFor(() => expect(apiFetch).toHaveBeenCalledWith('/api/schueler/vielleicht-doppelt'));
		await screen.findByRole('tab', { name: 'Papierkorb' });
		expect(screen.queryByRole('tab', { name: 'Vielleicht doppelt' })).toBeNull();
	});
});
