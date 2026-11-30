import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import Mahnwesen from './Mahnwesen.svelte';
import { apiFetch, apiGet } from '../../apiFetch.js';
import { bescheideStore } from '../../stores/bescheide.svelte.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
import { offlineSync } from '../../stores/offlineSync.svelte.js';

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
	it('lädt nach einer Änderung an einem anderen Platz still nach, nach einer Ausleihe nicht', () => {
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
		expect(leitung.holeNeu(), 'kein Fehlschlag, also kein neuer Versuch').toBe(true);
		expect(lade).not.toHaveBeenCalled();
		lade.mockRestore();
		wartend.mockRestore();
	});
});
