import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { apiFetch } from '../../apiFetch.js';
import { erzeugeSchuelersuche } from './vormerkungSchuelersuche.js';
import { serverAntwort } from '../../serverAntwort.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// Der Vormerkungs-Reiter sucht Schüler über die Schülerdatei, nicht über die Theken-Suche
// (Befund-Register, Entscheidung 3 vom 05.09.2026). Hier ohne Browser: welche Tür, welche
// Form. Was beim Tippen gilt, prüft utils/sucheBeimTippen.test.js.
describe('Schülersuche des Vormerkungs-Reiters', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockReset();
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	const antwort = (liste, ok = true) =>
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok, json: async () => liste }));

	/** @param {string} text */
	async function sucheNach(text) {
		const s = erzeugeSchuelersuche();
		s.suche = text;
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		return s;
	}

	it('fragt GET /api/schueler?q= (view_students), nie die Theken-Suche', async () => {
		antwort([]);
		await sucheNach('  Anna Müller ');
		const [url] = vi.mocked(apiFetch).mock.calls[0];
		expect(url).toBe('/api/schueler?q=Anna%20M%C3%BCller');
		expect(url).not.toContain('/api/search');
	});

	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1).
	it('liest in einer gescannten Nummer ein ß hinter der Vorsilbe als Bindestrich', async () => {
		antwort([]);
		await sucheNach('Sß10001');
		expect(vi.mocked(apiFetch).mock.calls[0][0]).toBe('/api/schueler?q=S-10001');
	});

	it('bildet die Zeile der Schülerdatei auf die Auswahl des Reiters ab', async () => {
		antwort([{ id: '42', vorname: 'Anna', nachname: 'Müller', klasse: '07A', barcode_id: 'S-1' }]);
		expect((await sucheNach('Müller')).treffer).toEqual([
			{ id: '42', title: 'Anna Müller', subtitle: '07A · S-1' }
		]);
	});

	it('setzt ohne Klasse keinen Trennpunkt vor die Nummer', async () => {
		antwort([{ id: '43', vorname: 'Ben', nachname: 'Berg', klasse: '', barcode_id: 'S-2' }]);
		expect((await sucheNach('Berg')).treffer[0].subtitle).toBe('S-2');
	});

	// Eine leere Auswahl hieße „Keine Schüler gefunden": Lehnt der Server ab, steht sein Grund da.
	it('nennt bei einer Fehlerantwort den Grund des Servers', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);
		const s = await sucheNach('Berg');
		expect([s.fehler, s.ohneTreffer]).toEqual(['Keine Berechtigung für diese Aktion', false]);
	});

	it('liefert bei einer Antwort ohne Liste eine leere Auswahl', async () => {
		antwort({ error: 'nicht erlaubt' });
		const s = await sucheNach('Berg');
		expect([s.treffer, s.fehler]).toEqual([[], '']);
	});
});
