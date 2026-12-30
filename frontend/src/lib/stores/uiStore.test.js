import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../apiFetch.js', () => ({ apiFetch: vi.fn() }));

// Fünf Zahlen, fünf Türen: Käme eine von der falschen oder ins falsche Feld, zählte das Menü
// etwas anderes als die Seite dahinter.
describe('uiStore: die Zahlen der Seitenleiste', () => {
	it.each(
		/** @type {const} */ ([
			['fetchZurueckzulegen', '/api/vormerkungen/zuruecklegen/anzahl', 'zurueckzulegen'],
			['fetchZurueckzustellen', '/api/vormerkungen/nicht-abgeholt/anzahl', 'zurueckzustellen'],
			[
				'fetchPendingReservierungen',
				'/api/reservierungen/klassensatz/anzahl',
				'pendingReservierungen'
			],
			['fetchOffeneAnliegen', '/api/anliegen/anzahl', 'offeneAnliegen'],
			['fetchOffeneEtiketten', '/api/exemplare/etiketten-offen/anzahl', 'offeneEtiketten']
		])
	)('%s fragt %s und füllt nur %s; ohne Antwort bleibt die Zahl', async (hole, adresse, feld) => {
		vi.resetModules();
		const { apiFetch } = await import('../apiFetch.js');
		const { uiStore: store } = await import('./uiStore.svelte.js');
		const zahlen = () => ({
			zurueckzulegen: store.zurueckzulegen,
			zurueckzustellen: store.zurueckzustellen,
			pendingReservierungen: store.pendingReservierungen,
			offeneAnliegen: store.offeneAnliegen,
			offeneEtiketten: store.offeneEtiketten
		});
		const erwartet = { ...zahlen(), [feld]: 5 };

		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ anzahl: 5 }) })
		);
		await store[hole]();
		expect(apiFetch).toHaveBeenLastCalledWith(adresse);
		expect(zahlen()).toEqual(erwartet);

		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 503 }));
		await store[hole]();
		vi.mocked(apiFetch).mockRejectedValue(new TypeError('kein Netz'));
		await store[hole]();
		expect(zahlen()).toEqual(erwartet);
	});
});

// Verlassen-Schutz (Register B, 07.09.2026): Der Setter von activeTab ist die EINE
// Stelle, an der ein Bildschirm mit ungespeicherter Arbeit den Wechsel anhalten kann —
// egal ob Seitenleiste, Router, Deep-Link oder Escape-Regel ihn auslösen.
describe('uiStore.activeTab mit Verlassen-Schutz', () => {
	/** @type {import('./uiStore.svelte.js').uiStore} */
	let store;
	beforeEach(async () => {
		vi.resetModules();
		({ uiStore: store } = await import('./uiStore.svelte.js'));
	});

	it('wechselt ohne Wächter sofort', () => {
		store.activeTab = 'settings';
		expect(store.activeTab).toBe('settings');
		expect(store.blockierterWechsel).toBeNull();
	});

	it('hält den Wechsel an, solange der Wächter Arbeit meldet', () => {
		store.verlassenSperre = () => true;
		store.activeTab = 'settings';
		expect(store.activeTab, 'bleibt auf dem alten Tab').toBe('kiosk');
		expect(store.blockierterWechsel, 'merkt sich das Ziel').toBe('settings');
	});

	it('bleibe() verwirft nur das Ziel, erzwingeWechsel() führt es aus', () => {
		store.verlassenSperre = () => true;
		store.activeTab = 'settings';
		store.bleibe();
		expect(store.activeTab).toBe('kiosk');
		expect(store.blockierterWechsel).toBeNull();

		store.activeTab = 'berichte';
		store.erzwingeWechsel();
		expect(store.activeTab).toBe('berichte');
		expect(store.blockierterWechsel).toBeNull();
		expect(store.verlassenSperre, 'der Wächter des verlassenen Bildschirms ist weg').toBeNull();
	});

	it('lässt durch, sobald der Wächter nichts mehr meldet — und beim selben Tab', () => {
		store.verlassenSperre = () => false;
		store.activeTab = 'settings';
		expect(store.activeTab).toBe('settings');
		store.verlassenSperre = () => true;
		store.activeTab = 'settings';
		expect(store.blockierterWechsel, 'kein Wechsel, kein Dialog').toBeNull();
	});
});

// Wechsel zur Ausleihe (14.09.2026): Ein Klick auf „Ausleihe" ließ den Fokus auf dem Knopf
// der Seitenleiste, und der nächste Scan lief ohne Meldung ins Leere. Der Setter ruft deshalb
// bei JEDEM Wechsel zur Ausleihe den Haken der Omnibox — auch wenn sie schon offen ist, denn
// genau dann ändert sich kein Zustand, und kein Effekt der Omnibox läuft von selbst. Den Weg im
// Browser prüft e2e/scanner-fokus-menue.spec.js.
describe('uiStore.activeTab: Wechsel zur Ausleihe', () => {
	/** @type {import('./uiStore.svelte.js').uiStore} */
	let store;
	beforeEach(async () => {
		vi.resetModules();
		({ uiStore: store } = await import('./uiStore.svelte.js'));
	});

	it('ruft den Haken bei jedem Wechsel zur Ausleihe, auch wenn sie schon offen ist', () => {
		const haken = vi.fn();
		store.beimWechselZurTheke = haken;

		store.activeTab = 'kiosk';
		expect(
			haken,
			'schon offen: der Klick auf „Ausleihe" braucht den Fokus trotzdem'
		).toHaveBeenCalledTimes(1);
		store.activeTab = 'berichte';
		expect(haken, 'ein anderer Bereich ruft ihn nicht').toHaveBeenCalledTimes(1);
		store.activeTab = 'kiosk';
		expect(haken).toHaveBeenCalledTimes(2);
	});

	it('ruft ihn nicht, solange der Verlassen-Schutz hält, aber nach erzwingeWechsel()', () => {
		const haken = vi.fn();
		store.activeTab = 'berichte';
		store.beimWechselZurTheke = haken;
		store.verlassenSperre = () => true;

		store.activeTab = 'kiosk';
		expect(
			haken,
			'der Wechsel ist angehalten, das Scanfeld steht noch nicht'
		).not.toHaveBeenCalled();
		store.erzwingeWechsel();
		expect(store.activeTab).toBe('kiosk');
		expect(haken).toHaveBeenCalledTimes(1);
	});
});

// Aus Mahnwesen und Abgängern geht die Akte in der Leserdatei auf. Das Kreuz führt in die Liste zurück, aus
// der sie kam, und nur auf diesem Weg steht die Liste noch, wie sie war.
describe('uiStore: der Weg zurück aus der Leserakte', () => {
	/** @type {import('./uiStore.svelte.js').uiStore} */
	let store;
	beforeEach(async () => {
		vi.resetModules();
		({ uiStore: store } = await import('./uiStore.svelte.js'));
		store.activeTab = 'mahnwesen';
		store.oeffneAkte('s1', 'gebuehren');
		// Die Leserdatei nimmt die Anforderung an und setzt sie zurück (Schuelerdatei.svelte).
		store.requestedStudentId = null;
	});
	const stand = () => ({
		seite: store.activeTab,
		akteAus: store.leserakteAus,
		zurueck: store.zurueckAusLeserakte
	});
	const AKTE_OFFEN = { seite: 'students_dir', akteAus: 'mahnwesen', zurueck: false };
	const ZURUECK = { seite: 'mahnwesen', akteAus: null, zurueck: true };

	it('kennt die Liste, und zurück in ihr gilt der Weg als erledigt', () => {
		expect(stand()).toEqual(AKTE_OFFEN);
		store.activeTab = 'mahnwesen';
		expect(stand()).toEqual(ZURUECK);
		store.activeTab = 'berichte';
		expect(stand()).toEqual({ seite: 'berichte', akteAus: null, zurueck: false });
	});

	it('wer aus der Akte anderswohin geht, beginnt die Liste danach vorn', () => {
		store.activeTab = 'berichte';
		expect(stand()).toEqual({ seite: 'berichte', akteAus: null, zurueck: false });
		store.activeTab = 'mahnwesen';
		expect(stand()).toEqual({ seite: 'mahnwesen', akteAus: null, zurueck: false });
	});

	it('die Leserdatei aus dem Menü hat keinen Weg zurück', () => {
		store.activeTab = 'students_dir';
		expect(stand(), 'sie ist schon offen: kein Wechsel').toEqual(AKTE_OFFEN);
		store.activeTab = 'mahnwesen';
		store.activeTab = 'students_dir';
		expect(stand()).toEqual({ seite: 'students_dir', akteAus: null, zurueck: false });
	});

	it('hält der Verlassen-Schutz an, bleibt der Weg bekannt; nach „Verwerfen“ geht er zurück', () => {
		store.verlassenSperre = () => true;
		store.activeTab = 'mahnwesen';
		expect(stand()).toEqual(AKTE_OFFEN);
		store.erzwingeWechsel();
		expect(stand()).toEqual(ZURUECK);
	});
});
