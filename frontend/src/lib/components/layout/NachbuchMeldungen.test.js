import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, screen } from '@testing-library/svelte';
import { serverAntwort } from '../../serverAntwort.js';

// Kommt die Liste der Meldungen nicht, steht an ihrer Stelle der Grund mit „Erneut versuchen".
// „Nichts offen." hieße, es sei alles erledigt, während das Band offene Meldungen zählt.
vi.mock('../../liveEvents.js', () => ({ abonniereNeuladen: () => () => {} }));
const fetchMock = vi.fn();
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: (...args) => fetchMock(...args),
	apiClient: { post: vi.fn() }
}));

const { nachbuchMeldungen } = await import('../../stores/nachbuchMeldungen.svelte.js');
const { default: NachbuchMeldungen } = await import('./NachbuchMeldungen.svelte');

const zeile = {
	id: 'm1',
	barcode: 'B-1',
	titel: 'Momo',
	ergebnis: 'nicht_gebucht',
	grund: 'Ausweis unbekannt',
	gescannt_am: '2026-10-26T10:00:00Z'
};

describe('Meldungen aus dem Nachbuchen: die Nummer', () => {
	// Ohne Titel ist das Buch unbekannt, und dann kann der Scan auch die ISBN vom Verlag sein.
	it.each([
		['die gedruckte Nummer eines alten Etiketts', '7688700012351', 'Momo', '76887'],
		['auch, wenn sie mit 978 beginnt', '9783100012357', 'Momo', '97831'],
		['eine unbekannte ISBN ganz', '9783100012357', '', '9783100012357']
	])('nennt %s', async (_, barcode, titel, genannt) => {
		nachbuchMeldungen._zuruecksetzen();
		fetchMock.mockReset().mockResolvedValueOnce(serverAntwort(200, [{ ...zeile, barcode, titel }]));
		render(NachbuchMeldungen);
		nachbuchMeldungen.oeffne();
		expect(await screen.findByText(genannt)).toBeTruthy();
	});
});

describe('Meldungen aus dem Nachbuchen: die Liste kommt nicht', () => {
	beforeEach(() => {
		nachbuchMeldungen._zuruecksetzen();
		fetchMock.mockReset();
	});

	it('zeigt den Grund des Servers statt „Nichts offen." und lädt auf „Erneut versuchen"', async () => {
		fetchMock.mockResolvedValueOnce(serverAntwort(500, { error: 'Liste vom Server abgelehnt' }));
		render(NachbuchMeldungen);
		nachbuchMeldungen.oeffne();

		await vi.waitFor(() => expect(screen.getByText('Meldungen nicht geladen')).toBeTruthy());
		expect(screen.getByText('Liste vom Server abgelehnt')).toBeTruthy();
		expect(screen.queryByText('Nichts offen')).toBeNull();

		fetchMock.mockResolvedValueOnce(serverAntwort(200, [zeile]));
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		await vi.waitFor(() => expect(screen.getByText('Ausweis unbekannt')).toBeTruthy());
		expect(screen.queryByText('Meldungen nicht geladen')).toBeNull();
		// Der Zeitpunkt wie überall (formatZeitpunkt): Jahr vierstellig, ohne Sekunden.
		expect(screen.getByText(/^26\.10\.2026, \d{2}:00$/)).toBeTruthy();
	});

	// Ohne den Knopf fiele der Fokus aus dem Dialog, und die nächste Tab-Taste ginge auf die Seite dahinter.
	it('erledigt ein anderer Platz die Meldung, bleibt der Fokus im Dialog', async () => {
		fetchMock.mockResolvedValueOnce(serverAntwort(200, [zeile]));
		render(NachbuchMeldungen);
		nachbuchMeldungen.oeffne();
		const knopf = await screen.findByRole('button', { name: 'Erledigt' });
		const dialog = screen.getByRole('dialog');
		knopf.focus();

		fetchMock.mockResolvedValueOnce(serverAntwort(200, []));
		await nachbuchMeldungen.lade();

		await screen.findByText('Nichts offen');
		await vi.waitFor(() => expect(dialog.contains(document.activeElement)).toBe(true));
	});

	it('zeigt nach einem Netzausfall keine alte Liste unter einem anderen Filter', async () => {
		fetchMock.mockResolvedValueOnce(serverAntwort(200, [zeile]));
		render(NachbuchMeldungen);
		nachbuchMeldungen.oeffne();
		await vi.waitFor(() => expect(screen.getByText('Ausweis unbekannt')).toBeTruthy());

		fetchMock.mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Auch erledigte zeigen' }));

		await vi.waitFor(() => expect(screen.getByText('Meldungen nicht geladen')).toBeTruthy());
		expect(screen.getByText('Keine Verbindung zum Server')).toBeTruthy();
		expect(screen.queryByText('Ausweis unbekannt')).toBeNull();
	});
});
