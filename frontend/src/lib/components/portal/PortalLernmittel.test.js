import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import PortalLernmittel from './PortalLernmittel.svelte';
import { apiFetch } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// Kommen die Klassensätze nicht, sagt der Reiter es und lädt mit „Erneut versuchen“ noch einmal,
// statt die ganze Seite neu laden zu lassen.
describe('PortalLernmittel: die Klassensätze kommen nicht', () => {
	it('lädt mit „Erneut versuchen“ noch einmal', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: false, status: 500 }))
			.mockResolvedValue(/** @type {any} */ ({ ok: true, status: 200, json: async () => [] }));
		const screen = render(PortalLernmittel);
		expect(await screen.findByText(/Klassensätze konnten nicht geladen werden/)).toBeTruthy();
		expect(screen.getByText('Klassensätze nicht geladen')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		expect(await screen.findByText('Noch keine Klassensätze zugeordnet')).toBeTruthy();
		expect(apiFetch).toHaveBeenCalledTimes(2);
	});
});

// Dieselbe Suche wie unter Bibliothek → Klassensätze (M3 Search: „Use to search contents in a
// specific view“): Tippen filtert, eine übrige Klasse klappt auf, kein Treffer sagt es.
describe('PortalLernmittel: Klasse suchen', () => {
	const SAETZE = [
		{ className: '05a', books: [{ id: 'b1', title: 'Mathe 5', subject: 'Mathe' }] },
		{ className: '09z1', books: [{ id: 'b2', title: 'Mathe 9', subject: 'Mathe' }] },
		{ className: '09z2', books: [{ id: 'b3', title: 'Deutsch 9', subject: 'Deutsch' }] }
	];
	const klappe = (/** @type {any} */ screen, /** @type {string} */ name) =>
		screen.getByText(name).closest('button')?.getAttribute('aria-expanded');

	it('filtert nach dem Namen und klappt die eine übrige Klasse auf', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, status: 200, json: async () => SAETZE })
		);
		const screen = render(PortalLernmittel);
		const feld = await screen.findByLabelText('Klasse suchen');

		await fireEvent.input(feld, { target: { value: '09' } });
		expect(screen.queryByText('05a')).toBeNull();
		expect(klappe(screen, '09z1')).toBe('false');

		await fireEvent.input(feld, { target: { value: '09z2' } });
		expect(screen.queryByText('09z1')).toBeNull();
		expect(klappe(screen, '09z2')).toBe('true');

		await fireEvent.input(feld, { target: { value: '12x' } });
		expect(screen.getByText('Keine Klasse gefunden')).toBeTruthy();
	});
});
