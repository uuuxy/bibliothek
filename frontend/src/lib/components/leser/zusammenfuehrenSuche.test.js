import { describe, it, expect, vi, afterEach } from 'vitest';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn()
}));

import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { erzeugeKandidatenSuche } from './zusammenfuehrenSuche.svelte.js';

afterEach(() => {
	vi.useRealTimers();
});

// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den Bindestrich
// als ß (FACHKONZEPT §1); wer den Ausweis des zweiten Datensatzes scannt, sucht nach der Nummer.
describe('Kandidatensuche beim Zusammenführen', () => {
	// 250 ms wartet die Suche, danach der Server: Bis dahin weiß niemand, ob es einen gibt.
	it('meldet „ohne Treffer“ erst nach der Antwort auf das, was im Feld steht', async () => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const suche = erzeugeKandidatenSuche(() => 'p1');

		suche.suche = 'Linde';
		suche.tippen();
		expect(suche.ohneTreffer).toBe(false);
		await vi.advanceTimersByTimeAsync(250);
		expect(suche.ohneTreffer).toBe(true);

		suche.suche = 'Lindner';
		expect(suche.ohneTreffer).toBe(false);
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(suche.ohneTreffer).toBe(true);
		suche.zuruecksetzen();
		expect(suche.ohneTreffer).toBe(false);
	});

	it('meldet „ohne Treffer“ nicht, wenn es einen gibt oder der Server ablehnt', async () => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => [{ id: 'k1' }] })
		);
		vi.mocked(leseApiFehler).mockResolvedValue('Keine Berechtigung für diese Aktion');
		const suche = erzeugeKandidatenSuche(() => 'p1');
		suche.suche = 'Linde';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect([suche.treffer.length, suche.ohneTreffer]).toEqual([1, false]);

		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 403 }));
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect([suche.fehler !== '', suche.ohneTreffer]).toEqual([true, false]);
	});

	// Derselbe Text noch einmal: Bis zur neuen Antwort gilt die alte nicht.
	it('vergisst die Antwort beim Zurücksetzen, beim Leeren und nach einem Netzfehler', async () => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const suche = erzeugeKandidatenSuche(() => 'p1');
		/** @param {string} text */
		const sucheNach = async (text) => {
			suche.suche = text;
			suche.tippen();
			await vi.advanceTimersByTimeAsync(250);
		};

		await sucheNach('Linde');
		suche.zuruecksetzen();
		suche.suche = 'Linde';
		expect(suche.ohneTreffer).toBe(false);

		await sucheNach('Linde');
		await sucheNach('L');
		suche.suche = 'Linde';
		expect(suche.ohneTreffer).toBe(false);

		await sucheNach('Linde');
		vi.mocked(apiFetch).mockRejectedValue(new Error('Netz weg'));
		await sucheNach('Linde');
		expect([suche.fehler !== '', suche.ohneTreffer]).toEqual([true, false]);
	});

	it('zeigt unter dem geleerten Feld sofort keine Treffer mehr, auch keine verspäteten', async () => {
		vi.useFakeTimers();
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		const einer = /** @type {any} */ ({ ok: true, json: async () => [{ id: 'k1' }] });
		vi.mocked(apiFetch).mockResolvedValue(einer);
		const suche = erzeugeKandidatenSuche(() => 'p1');
		suche.suche = 'Linde';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(suche.treffer).toHaveLength(1);
		suche.suche = '';
		suche.tippen();
		expect(suche.treffer).toEqual([]);

		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => (antworte = fertig)));
		suche.suche = 'Linde';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		suche.suche = '';
		suche.tippen();
		antworte(einer);
		await vi.advanceTimersByTimeAsync(100);
		expect(suche.treffer).toEqual([]);
	});

	it('schickt Leerzeichen und Umlaute verschlüsselt, und null heißt niemand', async () => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => null })
		);
		const suche = erzeugeKandidatenSuche(() => 'p1');
		suche.suche = 'Anna Müller';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);

		expect(vi.mocked(apiFetch)).toHaveBeenLastCalledWith(
			'/api/schueler/p1/zusammenfuehren-kandidaten?q=Anna%20M%C3%BCller'
		);
		expect([suche.treffer, suche.fehler, suche.ohneTreffer]).toEqual([[], '', true]);
	});

	it('liest in einer gescannten Nummer ein ß hinter der Vorsilbe als Bindestrich', async () => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const suche = erzeugeKandidatenSuche(() => 'p1');

		suche.suche = 'Sß10001';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);

		expect(vi.mocked(apiFetch)).toHaveBeenCalledWith(
			'/api/schueler/p1/zusammenfuehren-kandidaten?q=S-10001'
		);
	});
});
