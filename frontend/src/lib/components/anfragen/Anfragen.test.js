import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { appState, beginneAnfragenVorn } from '../../../inventur/lib/store.svelte.js';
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
