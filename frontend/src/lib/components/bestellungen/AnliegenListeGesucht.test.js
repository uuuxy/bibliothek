import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { appState } from '../../../inventur/lib/store.svelte.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	FRIST_MAILVERSAND_MS: 1000,
	leseApiFehler: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));

// Ein gesuchtes Buch steht unter „Meldungen“ zwischen den Meldungen der Lehrkräfte. Name und Titel
// führen zur Akte; „Abhaken“ öffnet ein Menü mit dem Ausgang, denn es geht nur mit Rückgabe oder
// Verlust (GesuchtAbhaken.svelte, internal/repository/ausleihe_gesucht.go).
const gesucht = {
	id: 'g',
	art: 'gesucht',
	titel_text: 'Andorra',
	titel_id: 't1',
	klasse: '08B',
	kommentar: 'Sagt, am 10.12. abgegeben',
	erstellt_am: '2026-12-15T09:00:00Z',
	leser_id: 'l1',
	leser_name: 'Ida Birke',
	leser_art: 'schueler',
	barcode_id: '4000000000108'
};
const meldung = {
	id: 'm',
	art: 'meldung',
	titel_text: 'Mathematik 8',
	klasse: '08A',
	von: 'Anna Beispiel',
	erstellt_am: '2026-12-11T08:00:00Z'
};
const wunsch = {
	id: 'w',
	art: 'wunsch',
	titel_text: 'Atlas',
	klasse: '05A',
	erstellt_am: '2026-09-01T08:00:00Z'
};

/** @param {any[]} liste */
function lade(liste) {
	vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => liste }));
	return render(AnliegenListe);
}

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});

describe('AnliegenListe: gesuchte Bücher', () => {
	it('zeigt Klasse, Name, Exemplar und Grund bei den Meldungen, Abhaken mit Menü', async () => {
		const screen = lade([wunsch, meldung, gesucht]);
		const zeile = /** @type {HTMLElement} */ (
			(await screen.findByRole('button', { name: 'Andorra' })).closest('li')
		);
		expect((zeile.textContent ?? '').replace(/\s+/g, ' ')).toContain(
			'Klasse 08B · Ida Birke · Exemplar 4000000000108 · laut Schüler zurückgegeben, gesucht seit 15.12.2026 · „Sagt, am 10.12. abgegeben“'
		);
		expect(within(zeile).getByText('Gesucht')).toBeTruthy();
		expect(
			within(zeile)
				.getByRole('button', { name: /Abhaken/ })
				.getAttribute('aria-haspopup')
		).toBe('menu');
		expect(screen.getAllByRole('button', { name: /Abhaken/ })).toHaveLength(3);
		expect(
			screen.getByRole('checkbox', { name: 'Andorra, gesucht bei Ida Birke auswählen' })
		).toBeTruthy();
		const text = screen.container.textContent ?? '';
		expect(text.indexOf('Andorra'), 'nicht unter „Wünsche“').toBeLessThan(text.indexOf('Wünsche'));
		expect(text).toContain('Meldungen der Lehrkräfte aus „Mein Portal“ und gesuchte Bücher');
	});

	it('nennt beim Kollegium den Ausleiher', async () => {
		const screen = lade([{ ...gesucht, klasse: '', leser_art: 'lehrkraft' }]);
		const zeile = (await screen.findByRole('button', { name: 'Andorra' })).closest('li');
		expect(zeile?.textContent ?? '').toContain('laut Ausleiher zurückgegeben');
	});

	it('öffnet mit dem Namen die Leserakte und mit dem Titel die Buchakte', async () => {
		const oeffne = vi.spyOn(uiStore, 'oeffneAkte').mockImplementation(() => {});
		const screen = lade([gesucht]);

		await fireEvent.click(await screen.findByRole('button', { name: 'Akte von Ida Birke öffnen' }));
		expect(oeffne).toHaveBeenCalledWith('l1', 'ausleihen');
		await fireEvent.click(screen.getByRole('button', { name: 'Andorra' }));
		expect(appState.activeBookId).toBe('t1');
		expect(uiStore.activeTab).toBe('book_detail');
	});
});
