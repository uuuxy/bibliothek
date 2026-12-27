import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import Schlagworte from './Schlagworte.svelte';
import { apiGet } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', () => ({ apiGet: vi.fn(), apiPut: vi.fn(), apiPost: vi.fn() }));

// Die Pflegeseite sucht seit dem 30.09.2026 am Server über alle Wörter (docs/OFFEN.md 4.20).
// Bis dahin lud sie die ersten 5.000 in alphabetischer Folge und suchte im Browser nur
// darunter; die Wörter aus der bisherigen Bibliothekssoftware hätten zum größten Teil gefehlt.

/** @param {string} wort @param {object} [extra] */
const zeile = (wort, extra = {}) => ({
	id: wort,
	wort,
	titel: 1,
	verweise: [],
	ist_filter: false,
	...extra
});

describe('Schlagworte', () => {
	// Als Block: Gäbe der Schritt die Mock-Funktion zurück, riefe Vitest sie nach dem Test als
	// Aufräum-Schritt auf — ohne Pfad.
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
	});

	// Der Ladefehler nennt die Schlagworte, nicht die Einstellungen, und spricht nicht von
	// Formularen, die hier keine sind.
	it('nennt beim Ladefehler die Schlagworte und lädt neu', async () => {
		vi.mocked(apiGet).mockRejectedValueOnce(new Error('weg')).mockResolvedValue([]);
		const screen = render(Schlagworte);
		expect(await screen.findByText('Schlagworte nicht geladen')).toBeTruthy();
		expect(screen.queryByText('Einstellungen nicht geladen')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		await waitFor(() => expect(screen.queryByText('Schlagworte nicht geladen')).toBeNull());
	});

	// Die Liste ist bei 200 gekappt, darum ordnet der Server: Ein Klick auf einen Kopf fragt neu, der
	// Pfeil steht zuerst beim Schlagwort.
	it('ordnet am Server nach der geklickten Spalte, ein zweiter Klick dreht um', async () => {
		vi.mocked(apiGet).mockResolvedValue({
			zeilen: [zeile('Fantasy'), zeile('Krimi')],
			gesamt: 2,
			verweise: 0,
			filter: 0,
			treffer: 2
		});
		const screen = render(Schlagworte);
		await screen.findByText('Fantasy');
		/** @param {string} name */
		const kopf = (name) => screen.getByRole('columnheader', { name });
		expect(kopf('Schlagwort').getAttribute('aria-sort')).toBe('ascending');

		await fireEvent.click(screen.getByRole('button', { name: 'Nach Filter im Portal sortieren' }));
		await waitFor(() =>
			expect(apiGet).toHaveBeenLastCalledWith(
				'/api/schlagworte/pflege?sortierung=filter&richtung=auf'
			)
		);
		await fireEvent.click(
			screen.getByRole('button', { name: 'Nach Filter im Portal absteigend sortieren' })
		);
		await waitFor(() =>
			expect(apiGet).toHaveBeenLastCalledWith(
				'/api/schlagworte/pflege?sortierung=filter&richtung=ab'
			)
		);
		expect(kopf('Filter im Portal').getAttribute('aria-sort')).toBe('descending');
		expect(kopf('Schlagwort').getAttribute('aria-sort')).toBe('none');
	});

	it('sucht am Server und sagt, wie viele Wörter passen', async () => {
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ pfad) => {
			return pfad.includes('suche=')
				? {
						zeilen: [zeile('Zwergpinguin', { ist_filter: true })],
						gesamt: 12345,
						verweise: 0,
						filter: 1,
						treffer: 1
					}
				: {
						zeilen: Array.from({ length: 200 }, (_, i) => zeile(`Wort ${i}`, { titel: 1234 + i })),
						gesamt: 12345,
						verweise: 0,
						filter: 1,
						treffer: 12345
					};
		});
		const screen = render(Schlagworte);
		await waitFor(() => expect(screen.container.textContent).toMatch(/200 von 12\.345 angezeigt/));
		expect(screen.getByRole('heading', { name: '12.345 Schlagworte' })).toBeTruthy();
		expect(screen.getByRole('cell', { name: '1.234' })).toBeTruthy();
		expect(screen.getByText('1 als Filter im Portal')).toBeTruthy();

		await fireEvent.input(screen.getByLabelText('Schlagwort suchen'), {
			target: { value: 'zwerg' }
		});
		await waitFor(() =>
			expect(apiGet).toHaveBeenLastCalledWith(
				'/api/schlagworte/pflege?sortierung=wort&richtung=auf&suche=zwerg'
			)
		);
		await waitFor(() => expect(screen.container.textContent).toContain('Zwergpinguin'));
		expect(screen.container.textContent).not.toMatch(/angezeigt/);
	});

	// Wie in Leserdatei und Bestellhistorie: Unter 200 Zeilen sähe die Kappung nur, wer bis ans Ende scrollt.
	it('nennt die Kappung über der Liste', async () => {
		vi.mocked(apiGet).mockResolvedValue({
			zeilen: Array.from({ length: 200 }, (_, i) => zeile(`Wort ${i}`)),
			gesamt: 250,
			verweise: 0,
			filter: 0,
			treffer: 250
		});
		const screen = render(Schlagworte);
		const hinweis = await screen.findByText('200 von 250 angezeigt, die Suche grenzt ein');
		const folgt = hinweis.compareDocumentPosition(screen.getByRole('table'));
		expect(folgt & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	// Zwischen Tippen und Antwort liegen 300 ms und die Anfrage: So lange gälte der Satz der Suche davor.
	it('„Kein Schlagwort passt“ geht mit dem nächsten Tastendruck', async () => {
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ pfad) => ({
			zeilen: pfad.includes('suche=') ? [] : [zeile('Fantasy')],
			gesamt: 1,
			verweise: 0,
			filter: 0,
			treffer: pfad.includes('suche=') ? 0 : 1
		}));
		const screen = render(Schlagworte);
		const feld = screen.getByLabelText('Schlagwort suchen');
		await fireEvent.input(feld, { target: { value: 'Xyz' } });
		await waitFor(() => expect(screen.container.textContent).toContain('Kein Schlagwort passt'));

		await fireEvent.input(feld, { target: { value: 'Fantas' } });
		expect(screen.container.textContent).not.toContain('Kein Schlagwort passt');
	});

	// docs/sweeps.md, „Unsichtbar markiert“: Eine neue Suche leert die Markierung, auch wenn das
	// markierte Wort wieder unter den Treffern steht.
	it('leert die Markierung mit einer neuen Suche', async () => {
		vi.mocked(apiGet).mockResolvedValue({
			zeilen: [zeile('Fantasy')],
			gesamt: 1,
			verweise: 0,
			filter: 0,
			treffer: 1
		});
		const screen = render(Schlagworte);
		await fireEvent.click(await screen.findByLabelText('„Fantasy“ auswählen'));
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();

		await fireEvent.input(screen.getByLabelText('Schlagwort suchen'), {
			target: { value: 'Fanta' }
		});
		await waitFor(() =>
			expect(apiGet).toHaveBeenLastCalledWith(
				'/api/schlagworte/pflege?sortierung=wort&richtung=auf&suche=Fanta'
			)
		);
		expect(screen.queryByText('1 ausgewählt')).toBeNull();
	});
});
