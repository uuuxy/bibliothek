import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { druckeListe, druckeZettel } from './listenDruck.js';
import { PDF_BLOCKIERT } from './pdfImFenster.js';
import { apiFetch } from '../apiFetch.js';
import { snackbars } from '../stores/snackbars.svelte.js';

vi.mock('../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn()
}));

const LISTE = {
	titel: 'Mahnliste',
	nebenzeile: 'alle Klassen',
	spalten: [{ kopf: 'Titel' }],
	zeilen: [{ zellen: ['Emil'] }]
};
const ZETTEL = [{ fuer: 'Klasse 7a', titel: 'Emil', zeilen: ['25 Exemplare'] }];

// Jede Liste und jeder Zettel geht hier hindurch: Was an einem Druck scheitern kann, meldet diese
// eine Stelle.
describe('listenDruck', () => {
	/** @type {any} */
	let tab;
	/** @type {any} */
	let meldung;
	const erzeuge = URL.createObjectURL;

	beforeEach(() => {
		tab = { closed: false, close: vi.fn(), location: { replace: vi.fn() } };
		vi.spyOn(window, 'open').mockImplementation(() => tab);
		URL.createObjectURL = vi.fn(() => 'blob:blatt');
		meldung = vi.spyOn(snackbars, 'addToast').mockImplementation(() => {});
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			new Response(new Blob(['%PDF']), { headers: { 'Content-Type': 'application/pdf' } })
		);
	});
	afterEach(() => {
		URL.createObjectURL = erzeuge;
		vi.restoreAllMocks();
	});

	it.each([
		['Liste', () => druckeListe(LISTE), '/api/print/liste', LISTE],
		['Zettel', () => druckeZettel(ZETTEL), '/api/print/zettel', { zettel: ZETTEL }]
	])(
		'%s: schickt dem Server die Daten und zeigt sein PDF im Tab',
		async (_, drucke, pfad, rumpf) => {
			expect(await drucke()).toBe(true);
			const [adresse, anfrage] = vi.mocked(apiFetch).mock.calls[0];
			expect(adresse).toBe(pfad);
			expect(anfrage?.method).toBe('POST');
			expect(JSON.parse(String(anfrage?.body))).toEqual(rumpf);
			expect(tab.location.replace).toHaveBeenCalledWith('blob:blatt');
			expect(meldung).not.toHaveBeenCalled();
		}
	);

	it('sperrt der Browser den Tab, sagt eine Meldung das, und es geht nichts hinaus', async () => {
		tab = null;
		expect(await druckeListe(LISTE)).toBe(false);
		expect(meldung).toHaveBeenCalledWith(PDF_BLOCKIERT, 'warning');
		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('nennt den Grund des Servers und schließt den leeren Tab', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			new Response(JSON.stringify({ error: 'Einstellungen nicht lesbar' }), { status: 500 })
		);
		expect(await druckeListe(LISTE)).toBe(false);
		expect(meldung).toHaveBeenCalledWith('Einstellungen nicht lesbar', 'error');
		expect(tab.close).toHaveBeenCalledOnce();
	});

	it('meldet auch, wenn der Server nicht antwortet', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));
		expect(await druckeListe(LISTE)).toBe(false);
		expect(meldung).toHaveBeenCalledWith('Keine Verbindung zum Server', 'error');
		expect(tab.close).toHaveBeenCalledOnce();
	});
});
