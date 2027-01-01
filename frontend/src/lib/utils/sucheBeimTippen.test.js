import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { erzeugeSucheBeimTippen } from './sucheBeimTippen.svelte.js';

// Was an der Suche beim Tippen für jedes Feld gilt. Welche Tür gefragt wird und was bei einer späten
// Antwort steht, prüfen die Tests der Suchen, die sie benutzen.
describe('Suche beim Tippen', () => {
	const hole = vi.fn();

	beforeEach(() => {
		vi.useFakeTimers();
		hole.mockReset().mockResolvedValue({ treffer: [], fehler: '' });
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	it('fragt erst, wenn 250 ms niemand tippt, und nur nach dem letzten Text', async () => {
		const s = erzeugeSucheBeimTippen(hole);
		for (const text of ['Li', 'Lin', 'Linde']) {
			s.suche = text;
			s.tippen();
			await vi.advanceTimersByTimeAsync(249);
		}
		expect(hole).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(hole.mock.calls).toEqual([['Linde']]);
	});

	it('zählt Leerzeichen am Rand nicht', async () => {
		const s = erzeugeSucheBeimTippen(hole);
		s.suche = ' L ';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(hole).not.toHaveBeenCalled();

		s.suche = ' Linde ';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(hole.mock.calls).toEqual([['Linde']]);
		expect(s.ohneTreffer).toBe(true);
	});

	it('nimmt mit dem Text auch die Fehlermeldung weg', async () => {
		hole.mockResolvedValue({ treffer: [], fehler: 'Keine Berechtigung für diese Aktion' });
		const s = erzeugeSucheBeimTippen(hole);
		s.suche = 'Linde';
		s.tippen();
		await vi.advanceTimersByTimeAsync(250);
		expect(s.fehler).toBe('Keine Berechtigung für diese Aktion');

		s.suche = '';
		s.tippen();
		expect(s.fehler).toBe('');
	});
});
