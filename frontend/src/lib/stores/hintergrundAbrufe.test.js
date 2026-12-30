import { describe, it, expect, vi, beforeEach } from 'vitest';

// Jeder Abruf hängt am Recht seiner Route und endet mit der Anmeldung. Das Abo der Nachbuch-Zahl
// fragte sonst nach dem Abmelden für das nächste Konto weiter, auch ohne Theken-Recht. Die Zahlen an
// der Seitenleiste enden mit: Ein Konto ohne das Recht sähe sonst die des vorigen.
const beendeNachbuch = vi.fn();
const nachbuch = { init: vi.fn(() => beendeNachbuch) };
vi.mock('./nachbuchMeldungen.svelte.js', () => ({ nachbuchMeldungen: nachbuch }));
const ruheNachbuchen = vi.fn();
vi.mock('./offlineSync.svelte.js', () => ({ offlineSync: { init: vi.fn(() => ruheNachbuchen) } }));
const uiStore = {
	zurueckzulegen: 0,
	zurueckzustellen: 0,
	pendingReservierungen: 0,
	offeneAnliegen: 0,
	offeneEtiketten: 0,
	fetchZurueckzulegen: vi.fn(),
	fetchZurueckzustellen: vi.fn(),
	fetchPendingReservierungen: vi.fn(),
	fetchOffeneAnliegen: vi.fn(),
	fetchOffeneEtiketten: vi.fn()
};
vi.mock('./uiStore.svelte.js', () => ({ uiStore }));

const { starteHintergrundAbrufe } = await import('./hintergrundAbrufe.svelte.js');

describe('Hintergrund-Abrufe', () => {
	beforeEach(() => vi.clearAllMocks());

	it('das Aufräumen beendet das Abo der Nachbuch-Zahl und lässt das Nachbuchen ruhen', () => {
		const aufraeumen = starteHintergrundAbrufe({
			rolle: 'helfer',
			permissions: ['perform_actions']
		});
		expect(nachbuch.init).toHaveBeenCalledOnce();

		aufraeumen();
		expect(beendeNachbuch).toHaveBeenCalledOnce();
		expect(ruheNachbuchen).toHaveBeenCalledOnce();
	});

	it('ohne Theken-Recht gibt es kein Abo der Nachbuch-Zahl', () => {
		starteHintergrundAbrufe({ rolle: 'lehrkraft', permissions: ['view_books'] })();
		expect(nachbuch.init).not.toHaveBeenCalled();
	});

	// Jede Zahl kommt von einer Route mit eigenem Recht; wer eines nicht hat, holt sie nicht und
	// sammelt keinen 403.
	it.each([
		[['view_orders', 'edit_books'], []],
		[['manage_vormerkungen'], ['fetchZurueckzulegen', 'fetchZurueckzustellen']],
		[['handle_requests'], ['fetchPendingReservierungen']],
		[['handle_reports'], ['fetchOffeneAnliegen']],
		[['edit_copies'], ['fetchOffeneEtiketten']]
	])('holt mit %j nur die Zahlen dieses Rechts: %j', (permissions, geholt) => {
		starteHintergrundAbrufe({ rolle: 'mitarbeiter', permissions })();
		const zahlen = /** @type {const} */ ([
			'fetchZurueckzulegen',
			'fetchZurueckzustellen',
			'fetchPendingReservierungen',
			'fetchOffeneAnliegen',
			'fetchOffeneEtiketten'
		]);
		expect(zahlen.filter((name) => uiStore[name].mock.calls.length > 0)).toEqual(geholt);
	});

	it('das Aufräumen nimmt die Zahlen an der Seitenleiste mit', () => {
		const aufraeumen = starteHintergrundAbrufe({
			rolle: 'admin',
			permissions: ['view_orders', 'edit_copies']
		});
		Object.assign(uiStore, {
			zurueckzulegen: 4,
			zurueckzustellen: 5,
			pendingReservierungen: 3,
			offeneAnliegen: 2,
			offeneEtiketten: 7
		});
		aufraeumen();
		expect(uiStore).toMatchObject({
			zurueckzulegen: 0,
			zurueckzustellen: 0,
			pendingReservierungen: 0,
			offeneAnliegen: 0,
			offeneEtiketten: 0
		});
	});
});
