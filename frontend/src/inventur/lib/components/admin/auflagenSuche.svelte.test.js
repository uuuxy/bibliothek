import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../../../../lib/apiFetch.js', () => ({
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => `Fehler ${res.status}`)
}));

import { apiFetch } from '../../../../lib/apiFetch.js';
import { erzeugeAuflagenSuche, kandidaten, AUFLAGEN_TREFFER_MAX } from './auflagenSuche.svelte.js';

// Die Suche des Dialogs „Andere Auflage zuordnen". Sie fragt
// die Titel-Verwaltung zweimal — mit und ohne Exemplare —, weil eine alte Auflage oft keins
// mehr hat. Angeboten wird nur, was der Server zusammenfasst: Lernmittel, die noch nicht zu
// diesem Buch gehören.

const titel = (id, title, jahr, lernmittel = true) => ({
	id,
	title,
	erscheinungsjahr: jahr,
	istLernmittel: lernmittel
});
const antwort = (liste) => ({ ok: true, status: 200, json: async () => liste });

describe('kandidaten', () => {
	it('nimmt beide Hälften, nur Lernmittel, ohne die bekannten, jeden Titel einmal', () => {
		const mit = [titel('A', 'Mathe 7', 2019), titel('R', 'Roman', 2020, false)];
		const ohne = [titel('B', 'Mathe 7', 2014), titel('a', 'Mathe 7', 2019)];
		const liste = kandidaten([mit, ohne], ['SELBST']);
		expect(liste.map((t) => t.id)).toEqual(['A', 'B']);
	});

	it('lässt die Titel weg, die schon zu diesem Buch gehören — auch in anderer Schreibweise', () => {
		const liste = kandidaten([[titel('abc', 'Mathe 7', 2019)], []], ['ABC']);
		expect(liste).toEqual([]);
	});

	it('ordnet nach Titel und dann die jüngste Auflage zuerst, höchstens die Grenze', () => {
		const viele = Array.from({ length: AUFLAGEN_TREFFER_MAX + 5 }, (_, i) =>
			titel(`t${i}`, 'Deutschbuch 7', 2000 + i)
		);
		const liste = kandidaten([viele, [titel('x', 'Chemie 8', 2010)]], []);
		expect(liste).toHaveLength(AUFLAGEN_TREFFER_MAX);
		expect(liste[0].id).toBe('x');
		expect(liste[1].erscheinungsjahr).toBe(2000 + AUFLAGEN_TREFFER_MAX + 4);
	});

	it('stellt den Titel vorn, der mit den Wörtern der Suche beginnt, bevor gekappt wird', () => {
		const frueher = Array.from({ length: AUFLAGEN_TREFFER_MAX + 5 }, (_, i) =>
			titel(`a${i}`, `Arbeitsheft Red Line ${i}`, 2010)
		);
		const liste = kandidaten([frueher, [titel('r', 'Red Line 1', 2015)]], [], undefined, [
			'red',
			'line'
		]);
		expect(liste[0].id).toBe('r');
	});
});

describe('erzeugeAuflagenSuche', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockReset();
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	it('meldet „ohne Treffer“ erst nach der Antwort auf das, was im Feld steht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([])));
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		expect(s.ohneTreffer).toBe(false);
		await vi.advanceTimersByTimeAsync(250);
		expect(s.ohneTreffer).toBe(true);

		s.suche = 'Mathematik';
		expect(s.ohneTreffer).toBe(false);
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.ohneTreffer).toBe(true);
		s.zuruecksetzen();
		expect(s.ohneTreffer).toBe(false);
	});

	it('meldet „ohne Treffer“ nicht, wenn es einen gibt oder der Server ablehnt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (antwort([titel('A', 'Mathe 7', 2019)]))
		);
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect([s.treffer.length, s.ohneTreffer]).toEqual([1, false]);

		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 403 }));
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect([s.fehler !== '', s.ohneTreffer]).toEqual([true, false]);
	});

	// Derselbe Text noch einmal: Bis zur neuen Antwort gilt die alte nicht.
	it('vergisst die Antwort beim Zurücksetzen, beim Leeren und nach einem Netzfehler', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([])));
		const s = erzeugeAuflagenSuche(() => []);
		/** @param {string} text */
		const sucheNach = async (text) => {
			s.suche = text;
			s.tippen();
			await vi.advanceTimersByTimeAsync(250);
		};

		await sucheNach('Mathe');
		s.zuruecksetzen();
		s.suche = 'Mathe';
		expect(s.ohneTreffer).toBe(false);

		await sucheNach('Mathe');
		await sucheNach('M');
		s.suche = 'Mathe';
		expect(s.ohneTreffer).toBe(false);

		await sucheNach('Mathe');
		vi.mocked(apiFetch).mockRejectedValue(new Error('Netz weg'));
		await sucheNach('Mathe');
		expect([s.fehler !== '', s.ohneTreffer]).toEqual([true, false]);
	});

	it('zeigt unter dem geleerten Feld sofort keine Treffer mehr, auch keine verspäteten', async () => {
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (antwort([titel('A', 'Mathe 7', 2019)]))
		);
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.treffer).toHaveLength(1);
		s.suche = '';
		s.tippen();
		expect(s.treffer).toEqual([]);

		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => (antworte = fertig)));
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		s.suche = '';
		s.tippen();
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([])));
		antworte(antwort([titel('A', 'Mathe 7', 2019)]));
		await vi.advanceTimersByTimeAsync(100);
		expect(s.treffer).toEqual([]);
	});

	it('bietet ohne eigene Vorgabe nur Lernmittel an, der Titelanfang steht vorn', async () => {
		const liste = [
			titel('heft', 'Arbeitsheft Red Line', 2015),
			titel('buch', 'Red Line 1', 2015),
			titel('roman', 'Red Line', 2020, false)
		];
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort(liste)));
		const suche = erzeugeAuflagenSuche(() => []);
		suche.suche = 'Red Line';
		suche.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(suche.treffer.map((t) => t.id)).toEqual(['buch', 'heft']);
	});

	it('fragt beide Hälften der Titel-Verwaltung ab', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([])));
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(apiFetch).toHaveBeenCalledWith('/api/books?q=Mathe');
		expect(apiFetch).toHaveBeenCalledWith('/api/books?q=Mathe&bestand=ohne');
	});

	it('lässt eine späte Antwort auf die ältere Eingabe die Liste nicht überschreiben', async () => {
		/** @type {(v: any) => void} */
		let spaet = () => {};
		const langsam = new Promise((res) => (spaet = res));
		vi.mocked(apiFetch)
			.mockReturnValueOnce(/** @type {any} */ (langsam))
			.mockReturnValueOnce(/** @type {any} */ (langsam))
			.mockResolvedValue(/** @type {any} */ (antwort([titel('neu', 'Mathe 7', 2023)])));
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Ma';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		s.suche = 'Mathe 7';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.treffer.map((t) => t.id)).toEqual(['neu']);

		spaet(antwort([titel('alt', 'Mathe 5', 2010)]));
		await vi.advanceTimersByTimeAsync(0);
		expect(s.treffer.map((t) => t.id)).toEqual(['neu']);
	});

	it('meldet einen Fehler als Fehler und nicht als leere Liste', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (antwort([titel('A', 'Mathe 7', 2019)])))
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 403 }));
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.fehler).toBe('Fehler 403');
		expect(s.treffer).toEqual([]);
	});

	it('meldet auch den Fehler der ersten Hälfte, und bei zweien den ersten', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 500 }))
			.mockResolvedValueOnce(/** @type {any} */ (antwort([titel('A', 'Mathe 7', 2019)])));
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'Mathe';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.fehler).toBe('Fehler 500');
		expect(s.treffer).toEqual([]);

		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 500 }))
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 403 }));
		s.suche = 'Mathe 8';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.fehler).toBe('Fehler 500');
	});

	it('sucht erst ab zwei Zeichen', async () => {
		const s = erzeugeAuflagenSuche(() => []);
		s.suche = 'M';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(apiFetch).not.toHaveBeenCalled();
	});
});
