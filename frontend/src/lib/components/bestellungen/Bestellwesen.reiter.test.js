import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn(),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => ({}) }))
}));

import { apiGet, apiPost } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { appState, beginneBestellungenVorn } from '../../../inventur/lib/store.svelte.js';
import Bestellwesen from './Bestellwesen.svelte';

// Die Seitenleiste zählt an „Bestellungen“ die offenen Meldungen der Lehrkräfte mit
// (SeitenleisteZiele, wartendeArbeit). Der Reiter „Meldungen“ trägt dieselbe Zahl; ohne sie
// führte die Zahl in der Seitenleiste ins Leere. Beide hängen an handle_reports.
const vorher = authStore.currentUser;
beforeEach(() => beginneBestellungenVorn());
afterEach(() => {
	authStore.currentUser = vorher;
});

describe('Bestellwesen: die Zahlen an den Reitern', () => {
	it('zeigt die offenen Meldungen am Reiter „Meldungen“', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_orders', 'handle_reports']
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

// Aus einer Bestellung der Historie geht die Buchakte auf und baut die Seite ab. Zurück steht sie, wie
// sie war; ein anderer Reiter lässt die Historie vorn beginnen.
describe('Bestellwesen: der Reiter und seine Historie', () => {
	const gewaehlt = () => screen.getByRole('tab', { selected: true }).textContent?.trim();
	const wahl = {
		topf: 'land',
		geoeffnet: null,
		stand: 300,
		sortierung: { spalte: 'lieferant', absteigend: false }
	};

	beforeEach(() => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	});

	it('steht beim Wiederkommen auf demselben Reiter', async () => {
		const seite = render(Bestellwesen);
		expect(gewaehlt()).toBe('Bestellungen');
		await fireEvent.click(screen.getByRole('tab', { name: 'Bestellhistorie' }));
		appState.bestellhistorie = { ...wahl };
		seite.unmount();

		render(Bestellwesen);
		expect(gewaehlt()).toBe('Bestellhistorie');
		expect(appState.bestellhistorie).toEqual(wahl);
	});

	it('lässt sie beim Klick auf den offenen Reiter, wie sie ist, und beginnt sie nach einem anderen vorn', async () => {
		render(Bestellwesen);
		await fireEvent.click(screen.getByRole('tab', { name: 'Bestellhistorie' }));
		appState.bestellhistorie = { ...wahl };
		await fireEvent.click(screen.getByRole('tab', { name: 'Bestellhistorie' }));
		expect(appState.bestellhistorie).toEqual(wahl);

		await fireEvent.click(screen.getByRole('tab', { name: 'Wareneingang' }));
		await fireEvent.click(screen.getByRole('tab', { name: 'Bestellhistorie' }));
		expect(gewaehlt()).toBe('Bestellhistorie');
		expect(appState.bestellhistorie).toEqual({
			topf: '',
			geoeffnet: null,
			stand: 0,
			sortierung: { spalte: 'datum', absteigend: true }
		});
	});
});

// Nach dem Einbuchen zeigt das Bestellwesen den Reiter „Bestellungen“. Das Buchen einer Lieferung
// dauert; wer inzwischen einen anderen Reiter geöffnet hat, bleibt dort.
describe('Bestellwesen: nach dem Einbuchen', () => {
	it.each([
		['Wareneingang', 'Bestellungen'],
		['Bestellhistorie', 'Bestellhistorie']
	])('im Reiter „%s“ steht danach „%s“', async (offen, danach) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		const position = { titel_id: 't1', titel: 'Momo', menge: 1, exemplar_ids: ['e1'] };
		const zulauf = [{ id: 'l1', supplierName: 'Händler', date: '30.09.2026', items: [position] }];
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bestellungen/zulauf' ? zulauf : []
		);
		let gib = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((ja) => (gib = () => ja({ received_items: [{ barcode_id: 'B-1' }] })))
		);
		render(Bestellwesen);
		await fireEvent.click(await screen.findByRole('tab', { name: 'Wareneingang' }));
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Momo auswählen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Einbuchen' }));
		await fireEvent.click(screen.getByRole('tab', { name: offen }));

		gib();
		await waitFor(() => expect(snackbars.toasts.at(-1)?.message).toMatch(/^Eingebucht/));

		expect(screen.getByRole('tab', { name: danach }).ariaSelected).toBe('true');
		for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	});
});
