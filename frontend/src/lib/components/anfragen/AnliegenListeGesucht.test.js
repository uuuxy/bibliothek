import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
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
/** Was die Liste auf ein Signal hin tut. @type {Record<string, () => unknown>} */
let bei = {};
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => unknown} */ holeNeu) => {
		bei[name] = holeNeu;
		return () => delete bei[name];
	}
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
	bei = {};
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

// Gescannt wird ein gesuchtes Buch auf dieser Seite (anfragenScan.js) oder an der Theke; beides meldet die
// Live-Leitung. Daneben schreibt vielleicht jemand eine Notiz an eine Lehrkraft.
describe('AnliegenListe: während sie offen steht', () => {
	const FELD = 'Notiz für die Mail an die Lehrkraft';
	/** Der nächste Abruf der Liste wartet, bis der Test ihn beantwortet. */
	function abrufWartet() {
		/** @type {(liste: any[]) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockImplementationOnce(
			() =>
				new Promise((fertig) => {
					antworte = (liste) => fertig(/** @type {any} */ ({ ok: true, json: async () => liste }));
				})
		);
		const fertig = bei.action();
		return { antworte: (/** @type {any[]} */ liste) => antworte(liste), fertig };
	}

	it('nimmt ein gescanntes Buch heraus, und eine angefangene Notiz bleibt stehen', async () => {
		const screen = lade([meldung, gesucht]);
		await screen.findByRole('button', { name: 'Andorra' });
		await fireEvent.click(screen.getAllByRole('button', { name: 'Abhaken' })[0]);
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(FELD));
		await fireEvent.input(feld, { target: { value: 'kommt im Januar' } });

		const abruf = abrufWartet();
		await Promise.resolve();
		expect(screen.getByLabelText(FELD), 'kein Ladekreis statt der Liste').toBe(feld);
		abruf.antworte([meldung]);
		await abruf.fertig;

		await waitFor(() => expect(screen.queryByRole('button', { name: 'Andorra' })).toBeNull());
		expect(screen.getByLabelText(FELD)).toBe(feld);
		expect(feld.value).toBe('kommt im Januar');
		expect(uiStore.offeneAnliegen, 'die Zahl am Reiter').toBe(1);
	});

	it('ein Abruf von vorher bringt die abgehakte Zeile nicht zurück', async () => {
		const screen = lade([meldung, gesucht]);
		await fireEvent.click((await screen.findAllByRole('button', { name: 'Abhaken' }))[0]);

		const abruf = abrufWartet();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ mail: 'versendet', anzahl: 1 }) })
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Erledigt & Mail senden' }));
		await waitFor(() => expect(screen.queryByText('Mathematik 8')).toBeNull());

		abruf.antworte([meldung, gesucht]);
		await abruf.fertig;
		await Promise.resolve();
		expect(screen.queryByText('Mathematik 8')).toBeNull();
		expect(screen.getByRole('button', { name: 'Andorra' })).toBeTruthy();
	});
});
