import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => []),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({}) }))
}));

import { apiGet } from '../../apiFetch.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import Bestellwesen from './Bestellwesen.svelte';

// Die Seitenleiste zählt an „Bestellungen“ die offenen Meldungen der Lehrkräfte mit
// (SeitenleisteZiele, wartendeArbeit). Der Reiter „Meldungen“ trägt dieselbe Zahl; ohne sie
// führte die Zahl in der Seitenleiste ins Leere. Beide hängen an handle_requests.
const vorher = authStore.currentUser;
afterEach(() => {
	authStore.currentUser = vorher;
});

describe('Bestellwesen: die Zahlen an den Reitern', () => {
	it('zeigt die offenen Meldungen am Reiter „Meldungen“', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_orders', 'handle_requests']
		});
		uiStore.offeneAnliegen = 2;
		uiStore.pendingReservierungen = 0;
		render(Bestellwesen);
		const reiter = await screen.findByRole('tab', { name: /^Meldungen/ });
		expect(reiter.textContent).toMatch(/2/);
	});
});

// Eine Zahl am Reiter steht für Arbeit, die dort wartet (ui/Reiter). Was bestellt und unterwegs
// ist, wartet auf niemanden; der Wareneingang nennt es selbst („n Exemplare erwartet“). Mit der
// Zahl am Reiter zeigte die Seitenleiste an „Bestellungen“ eine andere Summe als die Reiter.
describe('Bestellwesen: keine Zahl am Wareneingang', () => {
	it('zählt bestellte Exemplare unterwegs nicht am Reiter', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_orders', 'handle_requests']
		});
		uiStore.offeneAnliegen = 0;
		uiStore.pendingReservierungen = 3;
		// Der Zulauf steht schon vor dem Öffnen im Speicher: init() lädt ihn nur alle 60 Sekunden
		// neu. Lädt es doch, kommt derselbe Zulauf.
		const zulauf = [{ id: 'l1', items: [{ menge: 4 }, { menge: 2 }] }];
		bestellStore.incomingShipments = zulauf;
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bestellungen/zulauf' ? zulauf : []
		);
		try {
			render(Bestellwesen);
			const klassensaetze = await screen.findByRole('tab', { name: /^Klassensatz-Reservierungen/ });
			expect(klassensaetze.textContent).toMatch(/3/);
			expect(screen.getByRole('tab', { name: /^Wareneingang/ }).textContent?.trim()).toBe(
				'Wareneingang'
			);
		} finally {
			vi.mocked(apiGet).mockImplementation(async () => []);
			bestellStore.incomingShipments = [];
			uiStore.pendingReservierungen = 0;
		}
	});
});
