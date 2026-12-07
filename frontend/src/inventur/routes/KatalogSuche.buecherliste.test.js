import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import { appState } from '$lib/store.svelte.js';
import { leereAuswahl } from '$lib/buecherAuswahl.svelte.js';
import { snackbars } from '../../lib/stores/snackbars.svelte.js';
import { FENSTER_BLOCKIERT } from '../../lib/utils/listenDruck.js';
import { apiFetch } from '../../lib/apiFetch.js';

vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const buch = (/** @type {number} */ n, /** @type {any} */ felder = {}) => ({
	id: `b${n}`,
	title: `Wetterbuch ${n}`,
	author: 'Nachname, Vorname',
	signatur: 'Kri / Nac',
	gesamt: 1,
	verfuegbar: 1,
	verliehen: 0,
	...felder
});
const KATALOG = [
	buch(1),
	buch(2),
	buch(3, { title: 'Klimabuch 3', signatur: 'Klima / Nac', verfuegbar: 0, verliehen: 1 }),
	// Mehr Treffer, als die Seite auf einmal zeigt.
	...Array.from({ length: 60 }, (_, i) => buch(100 + i, { title: `Sternenbuch ${i}` }))
];

/** @type {string[]} */
let gedruckt = [];
/** @type {any} */
let fenster;

beforeEach(() => {
	vergissTitelListen();
	leereAuswahl();
	appState.selectedBook = null;
	vi.mocked(holeBuecherListe).mockResolvedValue(KATALOG);
	vi.mocked(apiFetch).mockImplementation(
		async (pfad) =>
			/** @type {any} */ ({
				ok: true,
				json: async () =>
					String(pfad).startsWith('/api/signaturen')
						? [{ signatur: 'Kri', name: 'Krimi', titel: 2, exemplare: 2 }]
						: {
								treffer: String(pfad).includes('LMF-4711')
									? { titel_id: 'b1', barcode: 'LMF-4711' }
									: null
							}
			})
	);
	gedruckt = [];
	fenster = {
		document: {
			open: vi.fn(),
			write: (/** @type {string} */ h) => gedruckt.push(h),
			close: vi.fn()
		},
		focus: vi.fn(),
		print: vi.fn()
	};
	vi.spyOn(window, 'open').mockImplementation(() => fenster);
});

afterEach(() => {
	vi.restoreAllMocks();
	window.history.replaceState(null, '', '/');
});

const kaestchen = (/** @type {string} */ titel) =>
	screen.getByRole('checkbox', { name: `${titel} auswählen` });
const leiste = () => screen.getByRole('region', { name: 'Aktionen für die ausgewählten Bücher' });
const suche = (/** @type {string} */ wort) =>
	fireEvent.input(screen.getByLabelText(/Suchen nach Titel/), { target: { value: wort } });

async function oeffne() {
	render(Katalogseite);
	await screen.findByRole('checkbox', { name: 'Wetterbuch 1 auswählen' });
}

describe('Suche & Filter: Bücherliste', () => {
	it('die Leiste kommt mit dem ersten Kreuz und geht mit dem letzten', async () => {
		await oeffne();
		expect(screen.queryByRole('region', { name: /ausgewählten Bücher/ })).toBeNull();
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		expect(leiste().textContent).toContain('1 ausgewählt');
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		expect(screen.queryByRole('region', { name: /ausgewählten Bücher/ })).toBeNull();
	});

	it('ein Klick auf das Cover öffnet die Akte; ist etwas angekreuzt, kreuzt er an', async () => {
		await oeffne();
		const cover = () => screen.getByRole('button', { name: 'Wetterbuch 2' });
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		await fireEvent.click(cover());
		expect(leiste().textContent).toContain('2 ausgewählt');
		expect(appState.selectedBook).toBeNull();

		await fireEvent.click(within(leiste()).getByRole('button', { name: 'Auswahl aufheben' }));
		await fireEvent.click(cover());
		expect(appState.selectedBook?.id).toBe('b2');
		expect(window.location.pathname).toBe('/medienkatalog/buch/b2');
	});

	it('die Kreuze bleiben über mehrere Suchen, und alle Suchwörter stehen über der Liste', async () => {
		await oeffne();
		await suche('Wetter');
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		await suche('Klima');
		await fireEvent.click(kaestchen('Klimabuch 3'));
		expect(leiste().textContent).toContain('2 ausgewählt');

		await fireEvent.click(within(leiste()).getByRole('button', { name: /Liste drucken/ }));
		await waitFor(() => expect(gedruckt).toHaveLength(1));
		expect(fenster.print).toHaveBeenCalledTimes(1);
		const dok = new DOMParser().parseFromString(gedruckt[0], 'text/html');
		expect(dok.querySelector('h1')?.textContent).toBe('Bücherliste „Wetter“, „Klima“');
		expect(
			[...dok.querySelectorAll('tbody tr')].map((tr) => [...tr.children].map((z) => z.textContent))
		).toEqual([
			['Klima'],
			['Klima / Nac', 'Klimabuch 3', 'Nachname, Vorname', '', 'verliehen'],
			['Kri · Krimi'],
			['Kri / Nac', 'Wetterbuch 1', 'Nachname, Vorname', '', 'da']
		]);
		// Die Auswahl bleibt: Wer im Druckdialog abbricht, sammelt nicht von vorn.
		expect(leiste().textContent).toContain('2 ausgewählt');
	});

	it('„Alle auswählen“ meint jeden Treffer, auch die noch nicht gezeigten', async () => {
		await oeffne();
		await suche('Sternen');
		expect(screen.getAllByRole('checkbox')).toHaveLength(50);
		await fireEvent.click(kaestchen('Sternenbuch 0'));
		await fireEvent.click(within(leiste()).getByRole('button', { name: 'Alle 60 auswählen' }));
		expect(leiste().textContent).toContain('60 ausgewählt');
		expect(within(leiste()).queryByRole('button', { name: /^Alle/ })).toBeNull();
	});

	it('ohne Suche gibt es kein „Alle auswählen“: Es wäre der ganze Katalog', async () => {
		await oeffne();
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		expect(within(leiste()).queryByRole('button', { name: /^Alle/ })).toBeNull();
	});

	it('ein gescanntes Exemplar steht nicht als Suchwort in der Überschrift', async () => {
		await oeffne();
		await suche('LMF-4711');
		await screen.findByText(/LMF-4711/);
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		await fireEvent.click(within(leiste()).getByRole('button', { name: /Liste drucken/ }));
		await waitFor(() => expect(gedruckt).toHaveLength(1));
		expect(gedruckt[0]).toContain('<h1>Bücherliste</h1>');
	});

	it('öffnet der Browser kein Fenster, sagt die Meldung, was zu tun ist', async () => {
		fenster = null;
		const meldung = vi.spyOn(snackbars, 'addToast');
		await oeffne();
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		await fireEvent.click(within(leiste()).getByRole('button', { name: /Liste drucken/ }));
		await waitFor(() => expect(meldung).toHaveBeenCalledWith(FENSTER_BLOCKIERT, 'warning'));
	});

	it('kommen die Namen der Signaturen nicht, druckt die Liste ohne sie', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('kein Netz'));
		await oeffne();
		await fireEvent.click(kaestchen('Wetterbuch 1'));
		await fireEvent.click(within(leiste()).getByRole('button', { name: /Liste drucken/ }));
		await waitFor(() => expect(gedruckt).toHaveLength(1));
		expect(gedruckt[0]).toContain('<th colspan="5">Kri</th>');
	});
});
