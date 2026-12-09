import { describe, it, expect, vi, beforeEach } from 'vitest';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehler.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiGet, apiClient } from '../../apiFetch.js';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPost = apiClient.post;
import { BescheidFormular, zeilenAus } from './bescheidFormular.svelte.js';

// Stufe 2 des Mahnverfahrens: Der Dialog zeigt überfällige Bücher ohne Forderung und
// offene Forderungen in EINER Liste, schickt sie aber getrennt, wie der Server sie kennt
// — die Bücher bucht er als Verlust, die Forderungen ordnet er zu.

const vorschlag = {
	schueler_name: 'Test Verlustkind',
	frist_bis: '2026-10-13',
	fehlende_angaben: [],
	positionen: [
		{
			schadensfall_id: 'f1',
			art: 'beschaedigt',
			titel: 'Mathe 7',
			betrag: 12,
			topf: 'land'
		},
		{ schadensfall_id: 'f2', art: 'beschaedigt', titel: 'Roman', betrag: 5, topf: 'schultraeger' }
	],
	ausleihen: [
		{
			ausleihe_id: 'a1',
			titel: 'Physik 8',
			betrag: 24.9,
			topf: 'land',
			faellig_seit: '2026-08-15'
		}
	]
};

describe('zeilenAus', () => {
	it('führt Bücher und Forderungen mit Schlüssel und Quelle zusammen, Bücher zuerst', () => {
		const zeilen = zeilenAus(vorschlag);
		expect(zeilen.map((z) => [z.key, z.quelle, z.art])).toEqual([
			['a1', 'ausleihe', 'nicht_zurueckgegeben'],
			['f1', 'forderung', 'beschaedigt'],
			['f2', 'forderung', 'beschaedigt']
		]);
	});

	it('kommt mit einem Vorschlag ohne Listen aus', () => {
		expect(zeilenAus(null)).toEqual([]);
		expect(zeilenAus({})).toEqual([]);
	});
});

describe('BescheidFormular', () => {
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiPost).mockReset();
	});

	it('wählt nach dem Laden nur Bücher des Landes vor und übernimmt Frist und Beträge', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		const f = new BescheidFormular('s1');
		await f.laden();
		expect(f.laedt).toBe(false);
		expect(f.frist).toBe('2026-10-13');
		expect(f.gewaehlt).toEqual({ a1: true, f1: true, f2: false });
		expect(f.betraege).toEqual({ a1: 24.9, f1: 12, f2: 5 });
		expect(f.summe).toBeCloseTo(36.9);
		expect(f.bereit).toBe(true);
	});

	it('trennt im Rumpf Bücher und Forderungen mit dem eingetragenen Betrag', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		const f = new BescheidFormular('s1');
		await f.laden();
		f.betraege.a1 = 20;
		expect(f.rumpf()).toEqual({
			topf: 'land',
			frist_bis: '2026-10-13',
			positionen: [{ schadensfall_id: 'f1', betrag: 12 }],
			ausleihen: [{ ausleihe_id: 'a1', betrag: 20 }]
		});
	});

	it('ist ohne Auswahl, ohne Frist oder mit fehlenden Angaben nicht bereit', async () => {
		vi.mocked(apiGet).mockResolvedValue({ ...vorschlag, fehlende_angaben: ['Schulnummer'] });
		const f = new BescheidFormular('s1');
		await f.laden();
		expect(f.bereit).toBe(false);

		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		const g = new BescheidFormular('s1');
		await g.laden();
		g.gewaehlt.a1 = false;
		g.gewaehlt.f1 = false;
		expect(g.bereit).toBe(false);
		g.gewaehlt.a1 = true;
		g.frist = '';
		expect(g.bereit).toBe(false);
	});

	// Ein leeres Feld zählte als 0 €: Der Brief entstand, verbrauchte die Referenznummer und
	// buchte das Buch als Verlust, ohne etwas zu fordern. Ein negativer Betrag endete als
	// Serverfehler ohne Grund.
	it('nennt eine fehlende Frist erst nach dem Klick', () => {
		const f = new BescheidFormular('s1');
		f.frist = '';
		expect(f.fristFehlt).toBe(false);
		f.verlangt = true;
		expect(f.fristFehlt).toBe(true);
		f.frist = '2026-10-13';
		expect(f.fristFehlt).toBe(false);
	});

	it('ist erst bereit, wenn jedes gewählte Buch einen Betrag ab einem Cent hat', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		const f = new BescheidFormular('s1');
		await f.laden();
		for (const leer of [/** @type {any} */ (''), null, 0, -25, 0.004]) {
			f.betraege.a1 = leer;
			expect(f.bereit, `Betrag ${leer}`).toBe(false);
			expect(await f.erstellen()).toBeNull();
		}
		expect(apiPost).not.toHaveBeenCalled();
		f.betraege.a1 = 0.01;
		expect(f.bereit).toBe(true);
		// Ein Buch, das nicht gewählt ist, zählt nicht mit, auch ohne Betrag.
		f.betraege.f2 = /** @type {any} */ ('');
		expect(f.bereit).toBe(true);
	});

	it('schickt beim Erstellen den Rumpf und liefert den Brief', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		vi.mocked(apiPost).mockResolvedValue(
			antwort({ id: 'b1', referenznummer: '4711 2026 1234 0001' })
		);
		const f = new BescheidFormular('s1');
		await f.laden();
		const brief = await f.erstellen();
		expect(brief?.referenznummer).toBe('4711 2026 1234 0001');
		expect(vi.mocked(apiPost)).toHaveBeenCalledWith('/api/schueler/s1/bescheide', f.rumpf());
		expect(f.sendet).toBe(false);
	});

	it('merkt sich den Grund, wenn der Vorschlag nicht kommt; ein neuer Versuch räumt ihn', async () => {
		vi.mocked(apiGet).mockRejectedValue(new Error('Die Datenbank antwortet nicht'));
		const f = new BescheidFormular('s1');
		await f.laden();
		expect(f.ladefehler).toBe('Die Datenbank antwortet nicht');
		expect(f.bereit).toBe(false);

		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		await f.laden();
		expect(f.ladefehler).toBe('');
		expect(f.bereit).toBe(true);
	});

	it('liefert null mit dem Grund, wenn der Server abweist, und bleibt bedienbar', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		vi.mocked(apiPost).mockResolvedValue(antwort({ error: 'Schon beschieden' }, false, 409));
		const f = new BescheidFormular('s1');
		await f.laden();
		expect(await f.erstellen()).toBeNull();
		expect(f.fehlschlag).toBe('Schon beschieden');
		expect(f.sendet).toBe(false);
		expect(f.bereit).toBe(true);
	});

	it('nennt ohne Netz den Netzwerkfehler als Grund', async () => {
		vi.mocked(apiGet).mockResolvedValue(vorschlag);
		vi.mocked(apiPost).mockRejectedValue(new TypeError('Failed to fetch'));
		const f = new BescheidFormular('s1');
		await f.laden();
		expect(await f.erstellen()).toBeNull();
		expect(f.fehlschlag).toBe('Netzwerkfehler beim Erstellen des Bescheids');
	});
});
