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
		uiStore.zurueckzulegen = 2;
		uiStore.zurueckzustellen = 4;
		// Der Zulauf steht schon vor dem Öffnen im Speicher: init() lädt ihn nur alle 60 Sekunden
		// neu. Lädt es doch, kommt derselbe Zulauf.
		const zulauf = [{ id: 'l1', items: [{ menge: 4 }, { menge: 2 }] }];
		bestellStore.incomingShipments = zulauf;
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bestellungen/zulauf' ? zulauf : []
		);
		try {
			render(Bestellwesen);
			// Schüler und Klassensätze zusammen, wie die Seitenleiste sie zählt.
			const reservierungen = await screen.findByRole('tab', { name: /^Reservierungen/ });
			expect(reservierungen.textContent).toMatch(/9/);
			expect(screen.getByRole('tab', { name: /^Wareneingang/ }).textContent?.trim()).toBe(
				'Wareneingang'
			);
		} finally {
			vi.mocked(apiGet).mockImplementation(async () => []);
			bestellStore.incomingShipments = [];
			uiStore.pendingReservierungen = 0;
			uiStore.zurueckzulegen = 0;
			uiStore.zurueckzustellen = 0;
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

// Wer mehrere Lieferungen einbucht, macht im selben Reiter weiter. Das Buchen dauert; wer inzwischen
// einen anderen Reiter geöffnet hat, bleibt dort.
describe('Bestellwesen: nach dem Einbuchen', () => {
	/** @param {string} titel */
	const lieferung = (titel) => ({
		id: titel,
		supplierName: 'Händler',
		date: '30.09.2026',
		items: [{ titel_id: titel, titel, menge: 1, exemplar_ids: [`e-${titel}`] }]
	});
	/** @param {string} titel */
	async function bucheEin(titel) {
		await fireEvent.click(await screen.findByRole('checkbox', { name: `${titel} auswählen` }));
		await fireEvent.click(screen.getByRole('button', { name: 'Einbuchen' }));
	}
	/** @type {any[]} */
	let zulauf = [];
	beforeEach(() => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		zulauf = [lieferung('Momo'), lieferung('Krabat')];
		vi.mocked(apiPost).mockReset();
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bestellungen/zulauf' ? zulauf : []
		);
	});
	afterEach(() => {
		for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	});

	it('steht im Wareneingang gleich die nächste Lieferung zum Einbuchen da', async () => {
		vi.mocked(apiPost).mockImplementation(async (_url, daten) => {
			zulauf = zulauf.filter((l) => !daten.exemplar_ids.includes(`e-${l.id}`));
			return { received_items: [{ barcode_id: 'B-1' }] };
		});
		render(Bestellwesen);
		await fireEvent.click(await screen.findByRole('tab', { name: 'Wareneingang' }));

		await bucheEin('Momo');
		await waitFor(() => expect(screen.queryByText('Momo')).toBeNull());
		await bucheEin('Krabat');

		await waitFor(() => expect(screen.getByText('Keine Positionen im Zulauf')).toBeTruthy());
		expect(vi.mocked(apiPost).mock.calls.map(([, daten]) => daten)).toEqual([
			{ exemplar_ids: ['e-Momo'] },
			{ exemplar_ids: ['e-Krabat'] }
		]);
		expect(screen.getByRole('tab', { name: 'Wareneingang' }).ariaSelected).toBe('true');
	});

	it('bleibt offen, was inzwischen geöffnet wurde', async () => {
		let gib = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((ja) => (gib = () => ja({ received_items: [{ barcode_id: 'B-1' }] })))
		);
		render(Bestellwesen);
		await fireEvent.click(await screen.findByRole('tab', { name: 'Wareneingang' }));
		await bucheEin('Momo');
		await fireEvent.click(screen.getByRole('tab', { name: 'Bestellhistorie' }));

		gib();
		await waitFor(() => expect(snackbars.toasts.at(-1)?.message).toMatch(/^Eingebucht/));

		expect(screen.getByRole('tab', { name: 'Bestellhistorie' }).ariaSelected).toBe('true');
	});
});
