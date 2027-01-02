import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => (await res.json()).error)
}));
/** Was die Liste auf ein Signal hin tut. @type {Record<string, () => unknown>} */
let bei = {};
vi.mock('../../liveEvents.js', () => ({
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => unknown} */ holeNeu) => {
		bei[name] = holeNeu;
		return () => delete bei[name];
	}
}));

vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import { druckeListe } from '../../utils/listenDruck.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import FuerSchuelerZuruecklegen from './FuerSchuelerZuruecklegen.svelte';

// Die Liste der Bücher, die im Regal stehen und für Schüler zurückzulegen sind
// (GET /api/vormerkungen/zuruecklegen, internal/api/theke/vormerkungen.go).

const MIA = {
	id: 'v1',
	titel_id: 't1',
	titel: 'Momo',
	signatur: 'A',
	klasse: '06B',
	schueler_name: 'Mia Muster',
	erstellt_am: '2026-12-30T10:00:00Z',
	verfuegbar: 9
};
const TOM = { ...MIA, id: 'v2', schueler_name: 'Tom Tal', klasse: '09C', verfuegbar: 8 };

/** @param {any} koerper @param {number} [status] */
const antwort = (koerper, status = 200) =>
	/** @type {any} */ ({ ok: status < 400, status, json: async () => koerper });
const zeilen = () =>
	screen.queryAllByRole('listitem').map((z) => z.textContent?.replace(/\s+/g, ' ').trim());
const druckknopf = () =>
	/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Liste drucken' }));
const satz = () =>
	screen.queryByText('Hol das Buch aus dem Regal und scanne es, dann liegt es für das Kind bereit');

beforeEach(() => {
	vi.clearAllMocks();
	bei = {};
	uiStore.zurueckzulegen = 0;
});
afterEach(() => {
	uiStore.zurueckzulegen = 0;
	vi.useRealTimers();
});

describe('FuerSchuelerZuruecklegen', () => {
	it('nennt Buch, Klasse, Kind, Signatur und Tag, ohne Nummer, Kästchen und Knopf', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([{ ...MIA, barcode_id: 'B-000123' }, TOM]));
		render(FuerSchuelerZuruecklegen);

		await waitFor(() => expect(zeilen()).toHaveLength(2));
		expect(apiFetch).toHaveBeenCalledExactlyOnceWith('/api/vormerkungen/zuruecklegen');
		expect(zeilen()[0]).toMatch(
			/Momo Klasse 06B · Mia Muster · Signatur A · 30\.12\.2026 9 verfügbar$/
		);
		expect(zeilen()[1]).toMatch(/Klasse 09C · Tom Tal · .* 8 verfügbar$/);
		expect(satz()).toBeTruthy();
		expect(screen.queryByText(/B-000123/)).toBeNull();
		expect(screen.queryByRole('checkbox')).toBeNull();
		expect(screen.queryByRole('button', { name: /bereit|zurück/i })).toBeNull();
	});

	it('nennt den Standort eines Exemplars, das nicht an seinem Platz steht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([{ ...MIA, signatur: undefined, standort: 'Raum 12' }])
		);
		render(FuerSchuelerZuruecklegen);
		await waitFor(() => expect(zeilen()[0]).toMatch(/Mia Muster · Standort Raum 12 · 30\.12/));
	});

	it('unterscheidet „nichts zurückzulegen“ von „nicht geladen“', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(
			antwort({ error: 'Datenbank nicht erreichbar' }, 503)
		);
		render(FuerSchuelerZuruecklegen);
		expect(await screen.findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(screen.queryByText('Zurzeit gibt es nichts zurückzulegen')).toBeNull();

		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByText('Zurzeit gibt es nichts zurückzulegen')).toBeTruthy();
		expect(satz(), 'ohne Buch ist nichts zu holen').toBeNull();
		expect(screen.queryByText('Datenbank nicht erreichbar')).toBeNull();
	});

	it('nimmt den Fehler weg, sobald die Leitung die Liste nachholt', async () => {
		vi.mocked(apiFetch).mockRejectedValueOnce(new TypeError('kein Netz'));
		render(FuerSchuelerZuruecklegen);
		expect(await screen.findByText('Reservierungen nicht geladen')).toBeTruthy();

		vi.mocked(apiFetch).mockResolvedValue(antwort([MIA]));
		expect(await bei.action()).toBe(true);
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		expect(screen.queryByText('Reservierungen nicht geladen')).toBeNull();
	});

	// Die Seitenleiste zählt dieselben Bücher; ihre Zahl käme sonst erst mit dem nächsten Takt nach.
	it('nimmt nach dem Scan an der Theke die Zeile weg und zieht die Zahl im Menü nach', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([MIA, TOM]));
		render(FuerSchuelerZuruecklegen);
		await waitFor(() => expect(uiStore.zurueckzulegen).toBe(2));

		vi.mocked(apiFetch).mockResolvedValue(antwort([TOM]));
		expect(await bei.action()).toBe(true);
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		expect(zeilen()[0]).toContain('Tom Tal');
		expect(uiStore.zurueckzulegen).toBe(1);
	});

	// Etwa eine Sperre, nach der ein anderes Kind an der Reihe ist: Das meldet die Leitung nicht, und die
	// Zahl im Menü bleibt gleich.
	it('lädt jede halbe Minute neu, bis sie verlassen wird', async () => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		vi.mocked(apiFetch).mockResolvedValue(antwort([MIA]));
		const { unmount } = render(FuerSchuelerZuruecklegen);
		await waitFor(() => expect(zeilen()).toHaveLength(1));

		vi.mocked(apiFetch).mockResolvedValue(antwort([TOM]));
		vi.advanceTimersByTime(30_000);
		await waitFor(() => expect(zeilen()[0]).toContain('Tom Tal'));
		expect(apiFetch).toHaveBeenCalledTimes(2);

		unmount();
		vi.advanceTimersByTime(60_000);
		expect(apiFetch).toHaveBeenCalledTimes(2);
	});

	it('eine ältere Antwort überschreibt die jüngere nicht', async () => {
		/** @type {((a: any) => void)[]} */
		const offen = [];
		vi.mocked(apiFetch).mockImplementation(() => new Promise((fertig) => offen.push(fertig)));
		render(FuerSchuelerZuruecklegen);
		void bei.action();
		offen[1](antwort([TOM]));
		await waitFor(() => expect(zeilen()).toHaveLength(1));
		offen[0](antwort([MIA, TOM]));
		await new Promise((weiter) => setTimeout(weiter));
		expect(zeilen()).toHaveLength(1);
		expect(uiStore.zurueckzulegen).toBe(1);
	});

	it('lässt die Liste stehen, wenn das Auffrischen scheitert, und meldet es der Leitung', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort([MIA]));
		render(FuerSchuelerZuruecklegen);
		await waitFor(() => expect(zeilen()).toHaveLength(1));

		vi.mocked(apiFetch).mockRejectedValueOnce(new TypeError('kein Netz'));
		expect(await bei.action(), 'false holt die Leitung nach').toBe(false);
		expect(zeilen()).toHaveLength(1);
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('nimmt die Namen weg, wenn das Recht entzogen ist', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort([MIA]));
		render(FuerSchuelerZuruecklegen);
		await waitFor(() => expect(zeilen()).toHaveLength(1));

		vi.mocked(apiFetch).mockResolvedValueOnce(antwort({ error: 'Keine Berechtigung' }, 403));
		await bei.action();
		expect(await screen.findByText('Keine Berechtigung')).toBeTruthy();
		expect(screen.queryByText(/Mia Muster/)).toBeNull();
	});

	it('druckt, was die Liste gerade zeigt, und erst, wenn etwas darin steht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		render(FuerSchuelerZuruecklegen);
		expect(druckknopf().disabled, 'solange sie lädt').toBe(true);
		await screen.findByText('Zurzeit gibt es nichts zurückzulegen');
		expect(druckknopf().disabled, 'eine leere Liste ist kein Blatt').toBe(true);

		vi.mocked(apiFetch).mockResolvedValue(antwort([MIA, { ...TOM, signatur: 'B' }]));
		await bei.action();
		await waitFor(() => expect(druckknopf().disabled).toBe(false));
		await fireEvent.click(druckknopf());
		expect(druckeListe).toHaveBeenCalledOnce();
		const { titel, zeilen: gedruckt } = vi.mocked(druckeListe).mock.calls[0][0];
		expect(titel).toBe('Für Schüler zurücklegen');
		expect(gedruckt).toEqual([
			{ zellen: ['A', 'Momo', '', '06B'] },
			{ zellen: ['B', 'Momo', '', '09C'] }
		]);
	});

	it('hört nach dem Verlassen nicht weiter zu', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		const seite = render(FuerSchuelerZuruecklegen);
		expect(Object.keys(bei)).toEqual(['action']);
		seite.unmount();
		expect(bei).toEqual({});
	});
});
