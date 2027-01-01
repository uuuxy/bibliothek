import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { spieleFehlerton } from '../../utils/audio.js';
import { tippe } from '../../utils/scanTippen.js';
import { appState, beginneAnfragenVorn } from '../../../inventur/lib/store.svelte.js';
import AbholfachDialog from '../ui/AbholfachDialog.svelte';
import Anfragen from './Anfragen.svelte';

const ZAHLEN = {
	zurueckzulegen: 0,
	zurueckzustellen: 0,
	pendingReservierungen: 0,
	offeneAnliegen: 0
};

/** @param {string[]} permissions */
function seiteMit(permissions) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
	return render(Anfragen);
}
/** Die Reiter samt ihrer Zahl. */
const reiter = () =>
	screen.getAllByRole('tab').map((r) => r.textContent?.replace(/\s+/g, ' ').trim());
const gewaehlt = () => screen.getByRole('tab', { selected: true }).textContent?.trim();
const adressen = () => vi.mocked(apiFetch).mock.calls.map(([adresse]) => adresse);

const vorher = authStore.currentUser;
beforeEach(() => {
	Object.assign(uiStore, ZAHLEN);
	beginneAnfragenVorn();
	// „Zurück ins Regal“ steht nur da, wenn etwas zurückzustellen ist.
	vi.mocked(apiFetch).mockImplementation(
		async (adresse) =>
			/** @type {any} */ ({
				ok: true,
				json: async () =>
					String(adresse).endsWith('nicht-abgeholt')
						? [{ id: 'e1', barcode_id: 'B-1', titel: 'Momo' }]
						: []
			})
	);
	vi.mocked(apiFetch).mockClear();
});
afterEach(() => {
	authStore.currentUser = vorher;
	Object.assign(uiStore, ZAHLEN);
	beginneAnfragenVorn();
});

// Jeder Reiter hängt am Recht seiner Routen (anfragenReiter.js): Ohne es antwortete die Tür mit 403.
describe('Anfragen: die Reiter folgen den Rechten', () => {
	it.each([
		[
			'manage_vormerkungen',
			'Reservierungen',
			['Für Schüler zurücklegen', 'Zurück ins Regal'],
			['/api/vormerkungen/zuruecklegen', '/api/vormerkungen/nicht-abgeholt']
		],
		['handle_requests', 'Klassensätze', ['Klassensätze'], ['/api/reservierungen/klassensatz']],
		['handle_reports', 'Meldungen', ['Meldungen'], ['/api/anliegen/offen']]
	])('mit %s allein steht „%s“ da, offen, und fragt nur seine Türen', async (...fall) => {
		const [recht, name, abschnitte, tueren] = fall;
		seiteMit([recht]);

		expect(reiter()).toEqual([name]);
		expect(gewaehlt()).toBe(name);
		await waitFor(() =>
			expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual(
				abschnitte
			)
		);
		expect(adressen()).toEqual(tueren);
	});

	it('mit allen dreien beginnt die Seite bei den Reservierungen; jeder Reiter zeigt nur seine Listen', async () => {
		seiteMit(['manage_vormerkungen', 'handle_requests', 'handle_reports']);
		expect(reiter()).toEqual(['Reservierungen', 'Klassensätze', 'Meldungen']);
		expect(gewaehlt()).toBe('Reservierungen');
		await screen.findByRole('heading', { name: 'Zurück ins Regal' });
		expect(screen.queryByRole('heading', { name: 'Klassensätze' })).toBeNull();

		await fireEvent.click(screen.getByRole('tab', { name: 'Klassensätze' }));
		expect(await screen.findByRole('heading', { name: 'Klassensätze' })).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'Zurück ins Regal' })).toBeNull();

		await fireEvent.click(screen.getByRole('tab', { name: 'Meldungen' }));
		expect(await screen.findByRole('heading', { name: 'Meldungen' })).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'Klassensätze' })).toBeNull();
	});
});

// Die Seitenleiste zählt alle zusammen an „Anfragen“ (Seitenleiste.test.js); hier sagt jeder Reiter,
// wo davon etwas liegt.
describe('Anfragen: die Zahlen an den Reitern', () => {
	it('zählt je Reiter, was dort wartet', () => {
		Object.assign(uiStore, {
			zurueckzulegen: 2,
			zurueckzustellen: 4,
			pendingReservierungen: 3,
			offeneAnliegen: 1
		});
		seiteMit(['manage_vormerkungen', 'handle_requests', 'handle_reports']);
		expect(
			screen.getAllByRole('tab').map((r) => r.querySelector('[aria-hidden="true"]')?.textContent)
		).toEqual(['6', '3', '1']);
	});
});

// Der Fokus steht nach dem Wechsel auf dem Reiter: Sein Enter wählte nur den Reiter noch einmal.
describe('Anfragen: ein Scan', () => {
	it.each(['Reservierungen', 'Klassensätze', 'Meldungen'])('zählt unter „%s“', async (name) => {
		const post = vi
			.spyOn(apiClient, 'post')
			.mockResolvedValue(Response.json({ type: 'rueckgabe', book: { titel: 'Momo' } }));
		const seite = seiteMit(['manage_vormerkungen', 'handle_requests', 'handle_reports']);
		const reiter = screen.getByRole('tab', { name });
		await fireEvent.click(reiter);

		tippe(reiter, 'B-10001');
		await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
		expect(post).toHaveBeenCalledWith('/api/action', expect.objectContaining({ query: 'B-10001' }));

		seite.unmount();
		tippe(document.body, 'B-10002');
		expect(post, 'die nächste Seite hat ihre eigene Regel').toHaveBeenCalledTimes(1);
		post.mockRestore();
	});
});

// Das nächste Buch kommt oft, bevor jemand „Verstanden“ drückt. Das Fenster nennt dann weiter das Kind von
// davor; ohne die Meldung käme das Buch in dessen Fach.
describe('Anfragen: ein Scan, während „Ins Abholfach legen“ offen steht', () => {
	it('bucht nichts, sagt es mit einem Fehlerton und einer Meldung, und das Fenster bleibt', async () => {
		const post = vi
			.spyOn(apiClient, 'post')
			.mockImplementation(async () =>
				Response.json({ type: 'abholfach', has_vormerkung: true, vormerkung_user: 'Mia, 06B' })
			);
		render(AbholfachDialog);
		seiteMit(['manage_vormerkungen']);
		tippe(document.body, 'B-10001');
		const fenster = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });

		tippe(document.body, 'B-10002');
		await tick();
		expect(post).toHaveBeenCalledTimes(1);
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
		expect(snackbars.toasts.map((t) => t.message)).toEqual([
			'Das Buch ist nicht gebucht: Erst das Fenster schließen, dann scannen'
		]);
		expect(fenster.isConnected).toBe(true);

		abholfachStore.verwirf();
		post.mockRestore();
	});
});

// Aus einer Meldung gehen Buchakte und Leserakte auf und bauen die Seite ab.
describe('Anfragen: der offene Reiter', () => {
	it('steht beim Wiederkommen wieder da', async () => {
		const seite = seiteMit(['manage_vormerkungen', 'handle_reports']);
		await fireEvent.click(screen.getByRole('tab', { name: 'Meldungen' }));
		seite.unmount();

		seiteMit(['manage_vormerkungen', 'handle_reports']);
		expect(gewaehlt()).toBe('Meldungen');
	});

	it('ist der erste, wenn das Konto den gemerkten nicht öffnen darf', () => {
		appState.anfragenReiter = 'meldungen';
		seiteMit(['handle_requests']);
		expect(gewaehlt()).toBe('Klassensätze');
	});
});
