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
	pendingReservierungen: 0,
	offeneAnliegen: 0,
	offeneEtiketten: 0,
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

	// Beide Zahlen kommen von Routen mit handle_requests; wer nur Bestellungen ansehen darf, holt sie
	// nicht und sammelt keinen 403.
	it.each([
		[['view_orders'], false],
		[['handle_requests'], true]
	])('holt die Zahlen der Klassensätze und Meldungen mit %j: %s', (permissions, holt) => {
		starteHintergrundAbrufe({ rolle: 'mitarbeiter', permissions })();
		expect(uiStore.fetchPendingReservierungen).toHaveBeenCalledTimes(holt ? 1 : 0);
		expect(uiStore.fetchOffeneAnliegen).toHaveBeenCalledTimes(holt ? 1 : 0);
	});

	it('das Aufräumen nimmt die Zahlen an der Seitenleiste mit', () => {
		const aufraeumen = starteHintergrundAbrufe({
			rolle: 'admin',
			permissions: ['view_orders', 'edit_books']
		});
		Object.assign(uiStore, { pendingReservierungen: 3, offeneAnliegen: 2, offeneEtiketten: 7 });
		aufraeumen();
		expect(uiStore).toMatchObject({
			pendingReservierungen: 0,
			offeneAnliegen: 0,
			offeneEtiketten: 0
		});
	});
});
