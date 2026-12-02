import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, screen } from '@testing-library/svelte';

// Der Server antwortet auf jede Änderung mit dem ganzen Warenkorb; hier mit dem, den das Fenster
// zeigt, also so, als nähme er die Änderung an.
vi.mock('../../apiFetch.js', async (original) => {
	const echt = /** @type {any} */ (await original());
	const stand = async () => {
		const { warenkorb } = await import('../../stores/warenkorb.svelte.js');
		return warenkorb.positionen.map((p) => ({ ...p }));
	};
	return {
		...echt,
		apiClient: { ...echt.apiClient, patch: vi.fn(async () => ({ ok: true, json: stand })) },
		apiGet: vi.fn(stand),
		apiPost: vi.fn(async () => ({})),
		apiDelete: vi.fn(stand)
	};
});
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient, apiDelete, apiGet } from '../../apiFetch.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { warenkorb } from '../../stores/warenkorb.svelte.js';
import WarenkorbPosition from './WarenkorbPosition.svelte';

/** @param {number} menge @param {number} [preis] */
function position(menge, preis = 0) {
	warenkorb.positionen = [
		{
			id: 't-1',
			titel: 'Mathematik 7',
			autor: 'Autor',
			isbn: '9789991940014',
			verlag: '',
			cover_url: '',
			menge,
			preis,
			preis_vorschlag: 0,
			generate_barcodes: false,
			ist_lernmittel: true,
			mittel: 'land'
		}
	];
	// Die Position aus dem Speicher, nicht das Objekt von oben: Nur sie ist reaktiv.
	const { getByRole } = render(WarenkorbPosition, { position: warenkorb.positionen[0] });
	return {
		minus: /** @type {HTMLButtonElement} */ (getByRole('button', { name: 'Menge verringern' })),
		plus: /** @type {HTMLButtonElement} */ (getByRole('button', { name: 'Menge erhöhen' }))
	};
}

const patch = () => vi.mocked(apiClient.patch).mock.calls.map((c) => [c[0], c[1]]);

beforeEach(() => {
	vi.clearAllMocks();
	warenkorb.verwirf();
	bestellStore.recommendations = [];
	bestellStore.preiseErfassen = true;
});

// Unter 1 geht die Menge einer Position nicht; entfernt wird sie über das Kreuz. Der Knopf
// „Menge verringern" zeigt das: Er ist bei 1 gesperrt, statt ohne Wirkung zu bleiben. Jede
// Änderung steht sofort da und geht an den Server.
describe('WarenkorbPosition: die Menge', () => {
	it('sperrt „Menge verringern" bei 1', () => {
		const { minus, plus } = position(1);
		expect(minus.disabled).toBe(true);
		expect(plus.disabled).toBe(false);
	});

	it('gibt den Knopf über 1 frei, sperrt ihn bei 1 wieder und schickt jede Menge', async () => {
		const { minus, plus } = position(1);

		await fireEvent.click(plus);
		expect(warenkorb.positionen[0].menge).toBe(2);
		expect(minus.disabled).toBe(false);

		await fireEvent.click(minus);
		expect(warenkorb.positionen[0].menge).toBe(1);
		expect(minus.disabled).toBe(true);
		await warenkorb.abgeschlossen();
		expect(patch()).toEqual([
			['/api/warenkorb/t-1', { menge: 2 }],
			['/api/warenkorb/t-1', { menge: 1 }]
		]);
	});
});

// Der Preis geht beim Verlassen des Felds hinaus, einmal; was bis dahin getippt ist, bleibt stehen,
// auch wenn der Warenkorb inzwischen neu lädt.
describe('WarenkorbPosition: der Preis', () => {
	it('schickt den getippten Preis beim Verlassen und behält ihn über ein Neuladen', async () => {
		position(1, 12.5);
		const feld = /** @type {HTMLInputElement} */ (screen.getByRole('textbox', { name: 'Preis' }));

		await fireEvent.input(feld, { target: { value: '9,9' } });
		// Ein anderer Platz ändert die Menge; der Server kennt den getippten Preis noch nicht.
		vi.mocked(apiGet).mockResolvedValueOnce([
			{ ...warenkorb.positionen[0], menge: 2, preis: 12.5 }
		]);
		await warenkorb.lade();
		expect(warenkorb.positionen[0].menge).toBe(2);
		expect(feld.value).toBe('9,9');
		expect(patch()).toEqual([]);

		await fireEvent.change(feld);
		await warenkorb.abgeschlossen();
		expect(patch()).toEqual([['/api/warenkorb/t-1', { preis: 9.9 }]]);
		expect(warenkorb.positionen[0].preis).toBe(9.9);
	});

	it('schickt nichts, wenn der Preis gleich bleibt', async () => {
		position(1, 12.5);
		const feld = screen.getByRole('textbox', { name: 'Preis' });
		await fireEvent.input(feld, { target: { value: '12,50' } });
		await fireEvent.change(feld);
		expect(patch()).toEqual([]);
	});
});

// Das Feld „Topf" zeigt, in welchem Topf die Position liegt, und schiebt sie in einen anderen: ein
// falsch gekennzeichnetes Schulbuch in die Schülerbücherei, eine Spende in die Bestellung ohne Topf.
describe('WarenkorbPosition: der Topf und das Entfernen', () => {
	it('zeigt den Topf der Position und schiebt sie über das Feld in die Spende', async () => {
		position(1);
		const feld = screen.getByRole('combobox', { name: 'Topf von Mathematik 7' });
		expect(feld.textContent).toContain('Lernmittelfreiheit');

		await fireEvent.click(feld);
		const toepfe = screen.getAllByRole('option').map((o) => o.textContent ?? '');
		expect(toepfe).toHaveLength(3);
		['Lernmittelfreiheit', 'Schülerbücherei', 'Spende'].forEach((wort, i) =>
			expect(toepfe[i]).toContain(wort)
		);

		await fireEvent.click(screen.getByRole('option', { name: /^Spende/ }));
		expect(warenkorb.positionen[0].mittel).toBe('spende');
		expect(patch()).toEqual([['/api/warenkorb/t-1', { mittel: 'spende' }]]);
	});

	it('nimmt die Position über das Kreuz heraus', async () => {
		position(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Entfernen' }));
		expect(warenkorb.positionen).toEqual([]);
		expect(apiDelete).toHaveBeenCalledWith('/api/warenkorb/t-1');
	});
});

// Steht das Buch im Bestellbedarf, nennt die Position, wie viele fehlen, auch wenn eine ältere
// Auflage bestellt wird; ohne Zeile im Bestellbedarf steht keine Marke.
describe('WarenkorbPosition: die Marke „Bestellbedarf"', () => {
	it('nennt die fehlende Menge des Buchs, zu dem die Position gehört', () => {
		bestellStore.recommendations = [
			{ id: 't-neu', isbn: '9789991940021', fehlen: 18, auflagen: [{ id: 't-1', isbn: '' }] }
		];
		position(5);
		expect(screen.getByText('Bestellbedarf 18')).toBeTruthy();
	});

	it('zeigt keine Marke für einen Titel ohne Bestellbedarf', () => {
		bestellStore.recommendations = [{ id: 't-anders', isbn: '9789991940038', fehlen: 3 }];
		position(1);
		expect(screen.queryByText(/^Bestellbedarf/)).toBeNull();
	});
});
