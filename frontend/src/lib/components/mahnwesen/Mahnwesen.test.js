import { describe, it, expect, vi, afterEach } from 'vitest';
import { fireEvent, render, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import Mahnwesen from './Mahnwesen.svelte';
import { apiClient, apiFetch, apiGet } from '../../apiFetch.js';
import { bescheideStore } from '../../stores/bescheide.svelte.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { offlineSync } from '../../stores/offlineSync.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn(),
	apiGet: vi.fn()
}));

const leitung = vi.hoisted(() => ({
	/** @type {any} */ holeNeu: null,
	/** @type {any} */ gilt: null
}));
vi.mock('../../liveEvents.js', async (importOriginal) => ({
	...(await importOriginal()),
	abonniereNeuladen: (
		/** @type {string} */ name,
		/** @type {() => any} */ holeNeu,
		/** @type {(e: any) => boolean} */ gilt
	) => {
		if (name === 'action') Object.assign(leitung, { holeNeu, gilt });
		return () => {};
	}
}));

// Der Store des Reiters „Schadensersatz" gilt für die Sitzung. Geladen wurde er nur beim ersten
// Besuch des Mahnwesens; danach zeigte der Reiter diesen Stand, auch wenn an einem anderen Platz
// inzwischen eine Forderung gemeldet oder ein Bescheid übergeben war.
describe('Mahnwesen', () => {
	it('lädt den Reiter „Schadensersatz" bei jedem Besuch', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ klassen: [] }) })
		);
		vi.mocked(apiGet).mockResolvedValue([]);

		render(Mahnwesen).unmount();
		await vi.waitFor(() => expect(bescheideStore.geladen).toBe(true));
		vi.mocked(apiGet).mockClear();

		render(Mahnwesen);
		await vi.waitFor(() => expect(apiGet).toHaveBeenCalledWith('/api/bescheide'));
	});

	// Ein zurückgegebenes oder verlängertes Buch stünde sonst weiter als überfällig da. Warten an diesem
	// Platz Vorgänge ohne Netz, steht die Liste nicht da; sie lädt, wenn sie übertragen sind.
	it('lädt nach einer Änderung an einem anderen Platz still nach, nach einer Ausleihe nicht', async () => {
		const lade = vi.spyOn(mahnwesenStore, 'lade').mockResolvedValue(true);
		const wartend = vi.spyOn(offlineSync, 'wartendeAnzahl', 'get').mockReturnValue(0);
		render(Mahnwesen);
		const meldung = (/** @type {string} */ event) => {
			const data = JSON.stringify({ event });
			return { data };
		};
		for (const event of ['rueckgabe', 'fremdrueckgabe', 'aenderung'])
			expect(leitung.gilt(meldung(event)), event).toBe(true);
		expect(leitung.gilt(meldung('ausleihe'))).toBe(false);

		lade.mockClear();
		leitung.holeNeu();
		expect(lade).toHaveBeenCalledWith({ still: true });

		lade.mockClear();
		wartend.mockReturnValue(1);
		expect(await leitung.holeNeu(), 'kein Fehlschlag, also kein neuer Versuch').toBe(true);
		expect(lade).not.toHaveBeenCalled();
		lade.mockRestore();
		wartend.mockRestore();
	});

	// Das Recht view_dunning steht an beiden Listen der Seite. Wird es entzogen, während jemand im
	// Reiter „Schadensersatz“ steht, blieben dort sonst Namen und Beträge stehen.
	it('ist das Recht entzogen, gehen mit der Mahnliste auch die Forderungen', async () => {
		const abgelehnt = () =>
			Promise.reject(Object.assign(new Error('Keine Berechtigung'), { status: 403 }));
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ klassen: [] }) })
		);
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/bescheide' ? [{ id: 'b1', status: 'offen' }] : [{ schueler_id: 's1' }]
		);
		render(Mahnwesen);
		await vi.waitFor(() => expect(bescheideStore.beiDerSchule).toBe(2));
		await vi.waitFor(() => expect(mahnwesenStore.laedt).toBe(false));

		// Zahlung, Storno und Übergabe an einem anderen Platz ändern den Reiter „Schadensersatz“.
		vi.mocked(apiGet).mockClear();
		expect(await leitung.holeNeu()).toBe(true);
		expect(apiGet, 'mit dem Recht lädt auch der Reiter nach').toHaveBeenCalledWith(
			'/api/bescheide'
		);

		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (new Response('{"error":"Keine Berechtigung"}', { status: 403 }))
		);
		vi.mocked(apiGet).mockImplementation(abgelehnt);
		expect(await leitung.holeNeu(), 'ein fehlendes Recht wird nicht nachgeholt').toBe(true);
		expect(mahnwesenStore.daten).toBeNull();
		expect([...bescheideStore.liste, ...bescheideStore.ausstehend]).toEqual([]);
		expect(bescheideStore.ladefehler).toContain('Keine Berechtigung');
	});

	// Die Mahnliste und die Forderungen kommen mit eigenen Abrufen. Scheitert nur der zweite, stünde im
	// Reiter „Schadensersatz“ der alte Stand, bis wieder jemand etwas bucht.
	it('holt nach, wenn nur die Forderungen nicht kamen', async () => {
		const lade = vi.spyOn(mahnwesenStore, 'lade').mockResolvedValue(true);
		vi.mocked(apiGet).mockResolvedValue([]);
		render(Mahnwesen);
		expect(await leitung.holeNeu()).toBe(true);

		vi.mocked(apiGet).mockRejectedValue(Object.assign(new Error('Störung'), { status: 500 }));
		expect(await leitung.holeNeu()).toBe(false);
		lade.mockRestore();
	});

	// Das Fenster nennt Namen, Bücher und Beträge. Scheitert nur das Nachladen, bleibt es: Darin
	// stehen Beträge, die jemand gerade eingetragen hat.
	it.each([
		['ohne das Recht geht ein offener Bescheid mit', 403, false],
		['bei einer Störung bleibt ein offener Bescheid stehen', 500, true]
	])('%s', async (_name, status, bleibt) => {
		mahnwesenStore.verwirf();
		bescheideStore.verwirf();
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		const gestoert = () => new Response('{"error":"Störung"}', { status: 500 });
		vi.mocked(apiFetch).mockImplementation(async () => /** @type {any} */ (gestoert()));
		vi.mocked(apiGet).mockImplementation(async (url) => {
			if (url === '/api/bescheide') return [];
			if (url === '/api/bescheide/ausstehend')
				return [{ schueler_id: 's1', schueler_name: 'Mia Muster', klasse: '07A', land: true }];
			return { schueler_name: 'Mia Muster', fehlende_angaben: [], positionen: [], ausleihen: [] };
		});
		mahnwesenStore.stufenFilter = 'Schadensersatz';
		const seite = render(Mahnwesen);
		(await seite.findByRole('button', { name: 'Bescheid erstellen' })).click();
		await seite.findByText('Schadensersatz-Bescheid für Mia Muster');

		vi.mocked(apiFetch).mockImplementation(
			async () => /** @type {any} */ (new Response('{"error":"nein"}', { status }))
		);
		vi.mocked(apiGet).mockImplementation(() =>
			Promise.reject(Object.assign(new Error('nein'), { status }))
		);
		await leitung.holeNeu();
		await tick();
		const titel = seite.queryByText('Schadensersatz-Bescheid für Mia Muster');
		expect(!!titel).toBe(bleibt);
		mahnwesenStore.verwirf();
		authStore.currentUser = null;
	});
});

// Ein sichtbares Laden nimmt die Kreuze mit. Wer nur kurz in einer Akte nachsah, druckte danach Briefe für
// weniger Kinder, ohne es zu merken.
describe('Mahnwesen: zurück aus der Leserakte', () => {
	afterEach(() => {
		vi.restoreAllMocks();
		uiStore.activeTab = 'kiosk';
	});
	const ausDerAkte = () => {
		uiStore.activeTab = 'mahnwesen';
		uiStore.oeffneAkte('s1');
		uiStore.activeTab = 'mahnwesen';
	};
	const ausDemMenue = () => (uiStore.activeTab = 'mahnwesen');
	const STILL = [{ still: true }];
	const SICHTBAR = /** @type {any[]} */ ([]);

	it.each([
		['aus der Akte still', ausDerAkte, true, [STILL]],
		['aus der Akte sichtbar, wenn es still scheitert', ausDerAkte, false, [STILL, SICHTBAR]],
		['aus dem Menü sichtbar', ausDemMenue, true, [SICHTBAR]]
	])('lädt %s', async (_name, weg, gelingt, aufrufe) => {
		vi.mocked(apiGet).mockResolvedValue([]);
		const lade = vi.spyOn(mahnwesenStore, 'lade').mockResolvedValue(gelingt);
		weg();
		render(Mahnwesen);
		await new Promise((weiter) => setTimeout(weiter));
		expect(lade.mock.calls).toEqual(aufrufe);
	});
});

// Der Bescheid bucht die Bücher als verloren: Unter der alten Liste stünden sie weiter als überfällig.
describe('Mahnwesen: nach einem Bescheid', () => {
	it('lädt still nach und sichtbar, wenn das scheitert', async () => {
		mahnwesenStore.verwirf();
		bescheideStore.verwirf();
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		vi.mocked(apiGet).mockImplementation(async (url) => {
			if (url === '/api/bescheide') return [];
			if (url === '/api/bescheide/ausstehend')
				return [{ schueler_id: 's1', schueler_name: 'Mia Muster', klasse: '07A', land: true }];
			return {
				schueler_name: 'Mia Muster',
				fehlende_angaben: [],
				frist_bis: '2027-01-15',
				positionen: [{ schadensfall_id: 'f1', titel: 'Band', betrag: 12, topf: 'land' }],
				ausleihen: []
			};
		});
		const sende = vi
			.spyOn(apiClient, 'post')
			.mockResolvedValue(/** @type {any} */ (new Response('{"id":"b1","referenznummer":"1"}')));
		const lade = vi
			.spyOn(mahnwesenStore, 'lade')
			.mockImplementation(async ({ still = false } = {}) => !still);
		try {
			mahnwesenStore.stufenFilter = 'Schadensersatz';
			const seite = render(Mahnwesen);
			await fireEvent.click(await seite.findByRole('button', { name: 'Bescheid erstellen' }));
			const fenster = within(await seite.findByRole('dialog'));
			await fenster.findByText('Band');
			lade.mockClear();
			await fireEvent.click(fenster.getByRole('button', { name: 'Bescheid erstellen' }));
			await vi.waitFor(() => expect(seite.queryByRole('dialog')).toBeNull());
			expect(lade.mock.calls).toEqual([[{ still: true }], []]);
		} finally {
			lade.mockRestore();
			sende.mockRestore();
			mahnwesenStore.verwirf();
			authStore.currentUser = null;
		}
	});
});

// Ist eine Klasse gewählt, hakt der Mahnlauf nur sie vor: Wer schnell bestätigt, mahnt sonst
// die ganze Schule an.
describe('Mahnwesen: Mahnlauf bei gewählter Klasse', () => {
	it('hakt nur die gewählte Klasse vor', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_dunning', 'send_dunning']
		});
		const kind = (/** @type {string} */ id, /** @type {string} */ klasse) => ({
			schueler_id: id,
			name: `Kind ${id}`,
			klasse,
			medien: [{ ausleihe_id: `a${id}`, titel: 'Band', tage_ueberfaellig: 9, mahnstufe: 0 }]
		});
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					klassen: [
						{ klasse: '05a', schueler: [kind('1', '05a')] },
						{ klasse: '06b', schueler: [kind('2', '06b')] }
					]
				})
			})
		);
		vi.mocked(apiGet).mockResolvedValue([]);
		const seite = render(Mahnwesen);
		await vi.waitFor(() => expect(mahnwesenStore.versandKlassen).toHaveLength(2));
		mahnwesenStore.gewaehlteKlasse = '06b';
		try {
			await fireEvent.click(await seite.findByRole('button', { name: /Alle anmahnen/ }));
			const senden = await seite.findByRole('button', { name: /Klassen? anmahnen/ });
			expect((senden.textContent || '').replace(/\s+/g, ' ').trim()).toBe('1 Klasse anmahnen');
		} finally {
			mahnwesenStore.gewaehlteKlasse = '';
		}
	});
});
