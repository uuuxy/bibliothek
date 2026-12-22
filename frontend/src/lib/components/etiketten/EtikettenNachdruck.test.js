import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';

// Kommt die Liste der fehlenden Etiketten nicht, steht ihr Grund da. „Für alle Exemplare wurden
// Etiketten gedruckt" wäre eine falsche Entwarnung, und eine zweite, allgemeine Meldung neben
// der des Servers (apiGet zeigt sie selbst) verdeckte den Grund.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(),
	apiPost: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));

import { apiGet, apiPost } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import EtikettenNachdruck from './EtikettenNachdruck.svelte';
import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';

describe('Fehlende Etiketten: die Liste kommt nicht', () => {
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(snackbars.addToast).mockClear();
	});

	it('zeigt den Grund statt „Für alle Exemplare wurden Etiketten gedruckt“ und lädt neu', async () => {
		vi.mocked(apiGet).mockRejectedValue(new Error('Die Datenbank antwortet nicht'));
		render(EtikettenNachdruck);

		await vi.waitFor(() => expect(screen.getByText('Exemplare nicht geladen')).toBeTruthy());
		expect(screen.getByText('Die Datenbank antwortet nicht')).toBeTruthy();
		expect(screen.queryByText(/Für alle Exemplare wurden Etiketten gedruckt/)).toBeNull();
		expect(snackbars.addToast, 'eine zweite Meldung neben der des Servers').not.toHaveBeenCalled();

		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl') ? { anzahl: 0 } : []
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await vi.waitFor(() =>
			expect(screen.getByText(/Für alle Exemplare wurden Etiketten gedruckt/)).toBeTruthy()
		);
		expect(screen.queryByText('Exemplare nicht geladen')).toBeNull();
	});
});

// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den Bindestrich
// als ß (FACHKONZEPT §1); wer ein Etikett zum Nachdruck scannt, sucht nach der Nummer.
describe('Fehlende Etiketten: Suche nach einem gescannten Etikett', () => {
	it('liest ein ß hinter der Vorsilbe als Bindestrich', async () => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl') ? { anzahl: 0 } : []
		);
		render(EtikettenNachdruck);
		await vi.waitFor(() => expect(vi.mocked(apiGet)).toHaveBeenCalled());

		await fireEvent.input(screen.getByRole('searchbox', { name: 'Exemplare filtern' }), {
			target: { value: 'Bß00123' }
		});
		await vi.waitFor(() => {
			const urls = vi.mocked(apiGet).mock.calls.map((c) => String(c[0]));
			expect(urls).toContain('/api/exemplare/etiketten-offen?q=B-00123');
		});
	});
});

// Zwischen Tippen und Anfrage liegen 300 ms. „Kein Exemplar … passt zu“ nennt das Suchwort und stünde
// sonst zu einem Wort da, nach dem noch niemand gefragt hat.
describe('Fehlende Etiketten: der Leerzustand', () => {
	it('gilt der Suche davor und geht mit dem nächsten Tastendruck', async () => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl') ? { anzahl: 0 } : []
		);
		render(EtikettenNachdruck);
		await screen.findByText(/Für alle Exemplare wurden Etiketten gedruckt/);

		await fireEvent.input(screen.getByRole('searchbox', { name: 'Exemplare filtern' }), {
			target: { value: 'Mathe' }
		});
		expect(screen.queryByText(/passt zu/)).toBeNull();
		expect(await screen.findByText(/Kein Exemplar ohne Etikett passt zu „Mathe“/)).toBeTruthy();
	});
});

// Ohne den Reiter „Buch-Etiketten“ reicht das Druck-Center keine Übergabe herein. Die Knöpfe in den
// Druck fehlen dann, statt einen Erfolg zu melden, den kein Reiter einlöst (OFFEN 5.227).
describe('Fehlende Etiketten: der Weg in den Druck', () => {
	const ZEILE = { barcode_id: 'B-1', titel: 'Natura 2', autor: '', zugang_am: '2026-12-01' };
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl')
				? { anzahl: 1 }
				: [{ ...ZEILE, etikett_gedruckt: url.includes('erledigt') }]
		);
	});

	it.each([
		['mit', true],
		['ohne', false]
	])('%s Reiter „Buch-Etiketten“', async (_n, mitReiter) => {
		render(EtikettenNachdruck, mitReiter ? { onUebergeben: vi.fn() } : {});
		await fireEvent.click(await screen.findByLabelText('B-1 von „Natura 2“ auswählen'));
		expect(!!screen.queryByRole('button', { name: /an den Druck übergeben/i })).toBe(mitReiter);

		await fireEvent.click(screen.getByRole('button', { name: 'Erledigt' }));
		await fireEvent.click(await screen.findByLabelText('B-1 von „Natura 2“ auswählen'));
		expect(!!screen.queryByRole('button', { name: /noch einmal drucken/ })).toBe(mitReiter);
	});
});

// docs/sweeps.md, Toolbars: Aktionen für markierte Zeilen stehen in ui/AuswahlLeiste, alle
// Knöpfe in der Hausdichte von 36 px. Ohne Haken steht keine Aktion da.
describe('EtikettenNachdruck: Aktionen in der Auswahlleiste', () => {
	const ZEILE = { barcode_id: 'B-1', titel: 'Natura 2', autor: '', zugang_am: '2026-12-01' };
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl') ? { anzahl: 1 } : [{ ...ZEILE, etikett_gedruckt: false }]
		);
	});

	it('zeigt die Aktionen erst mit einem Haken, unten in der Leiste und 36 px hoch', async () => {
		render(EtikettenNachdruck, { onUebergeben: vi.fn() });
		const haken = await screen.findByLabelText('B-1 von „Natura 2“ auswählen');
		expect(screen.queryByRole('button', { name: /an den Druck übergeben/i })).toBeNull();

		await fireEvent.click(haken);
		const leiste = screen.getByRole('region', { name: 'Aktionen für die ausgewählten Exemplare' });
		expect(within(leiste).getByText('1 ausgewählt')).toBeTruthy();
		const knoepfe = ['1 an den Druck übergeben', '1 als erledigt vermerken'].map((name) =>
			within(leiste).getByRole('button', { name })
		);
		for (const k of knoepfe) expect(k.className).not.toContain('h-10');

		await fireEvent.click(within(leiste).getByRole('button', { name: 'Auswahl aufheben' }));
		expect(
			screen.queryByRole('region', { name: 'Aktionen für die ausgewählten Exemplare' })
		).toBeNull();
	});

	// Die Zahl am Reiter und in der Seitenleiste folgt gleich, nicht erst dem Abruf alle zwei Minuten.
	it('holt nach dem Vermerken die Zahl der fehlenden Etiketten neu', async () => {
		vi.mocked(apiPost).mockResolvedValue({ markiert: 1 });
		const zahl = vi.spyOn(uiStore, 'fetchOffeneEtiketten').mockResolvedValue(undefined);
		render(EtikettenNachdruck, { onUebergeben: vi.fn() });
		await fireEvent.click(await screen.findByLabelText('B-1 von „Natura 2“ auswählen'));
		expect(zahl).not.toHaveBeenCalled();

		await fireEvent.click(screen.getByRole('button', { name: '1 als erledigt vermerken' }));
		await waitFor(() => expect(zahl).toHaveBeenCalledTimes(1));
		zahl.mockRestore();
	});

	// docs/sweeps.md, „Unsichtbar markiert“: Eine neue Suche leert die Markierung wie der Wechsel
	// der Stufe, auch wenn das markierte Exemplar wieder unter den Treffern steht.
	it('leert die Markierung mit einer neuen Suche', async () => {
		render(EtikettenNachdruck, { onUebergeben: vi.fn() });
		await fireEvent.click(await screen.findByLabelText('B-1 von „Natura 2“ auswählen'));
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();

		await fireEvent.input(screen.getByRole('searchbox', { name: 'Exemplare filtern' }), {
			target: { value: 'Natura' }
		});
		await waitFor(() =>
			expect(apiGet).toHaveBeenLastCalledWith(expect.stringContaining('q=Natura'))
		);
		expect(screen.queryByText('1 ausgewählt')).toBeNull();
	});
});

// Die Köpfe Titel und Zugang ordnen die Liste, und die Übergabe setzt die Etiketten in derselben
// Reihenfolge auf den Bogen. Vorgabe ist die des Servers, der neueste Zugang zuerst.
describe('Fehlende Etiketten: Sortieren', () => {
	const ZEILEN = [
		{ barcode_id: 'B-3', titel: 'Zebra', autor: '', zugang_am: '2026-12-03' },
		{ barcode_id: 'B-1', titel: 'Atlas', autor: '', zugang_am: '2026-12-02' },
		{ barcode_id: 'B-2', titel: 'Mond', autor: '', zugang_am: '2026-12-01' }
	];
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl')
				? { anzahl: 3 }
				: ZEILEN.map((z) => ({ ...z, etikett_gedruckt: false }))
		);
	});
	afterEach(() => {
		druckWarteschlange.copies = null;
	});

	it('ordnet die Liste und übergibt in derselben Reihenfolge', async () => {
		render(EtikettenNachdruck, { onUebergeben: vi.fn() });
		await screen.findByLabelText('B-3 von „Zebra“ auswählen');
		const titel = () =>
			[...document.querySelectorAll('tbody tr')].map((z) =>
				['Zebra', 'Atlas', 'Mond'].find((t) => z.textContent?.includes(t))
			);

		expect(titel()).toEqual(['Zebra', 'Atlas', 'Mond']);
		expect(screen.getByRole('columnheader', { name: /Zugang/ }).getAttribute('aria-sort')).toBe(
			'descending'
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Nach Titel sortieren' }));
		expect(titel()).toEqual(['Atlas', 'Mond', 'Zebra']);

		await fireEvent.click(screen.getByRole('checkbox', { name: 'Alle auswählen' }));
		await fireEvent.click(screen.getByRole('button', { name: /an den Druck übergeben/i }));
		expect(druckWarteschlange.copies?.map((c) => c.barcode_id)).toEqual(['B-1', 'B-2', 'B-3']);
	});
});
