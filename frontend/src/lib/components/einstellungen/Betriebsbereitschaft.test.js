import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render } from '@testing-library/svelte';
import Betriebsbereitschaft from './Betriebsbereitschaft.svelte';
import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
});

// Laden und Ladefehler wie auf den anderen Seiten (docs/sweeps.md: ui/Ladekreis, ui/LadeFehler).
// Der Fehler bringt keinen zweiten Knopf mit: „Neu prüfen“ darüber lädt noch einmal.
describe('Betriebsbereitschaft: Laden und Ladefehler', () => {
	it('zeigt beim Laden den Ladekreis', () => {
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		const screen = render(Betriebsbereitschaft);
		expect(screen.getByRole('progressbar')).toBeTruthy();
	});

	it('zeigt einen Ladefehler mit dem Grund und nur „Neu prüfen“ als Weg zurück', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(500, { error: 'Datenbank nicht erreichbar' })
		);
		const screen = render(Betriebsbereitschaft);

		expect(await screen.findByText('Betriebsbereitschaft nicht geladen')).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain('Datenbank nicht erreichbar');
		expect(screen.queryByRole('button', { name: 'Erneut versuchen' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Neu prüfen' })).toBeTruthy();
	});
});

// Die Leitfrage steht schon in der Liste und im Kopf der Kategorie; die Ansicht beginnt wie „Fehler
// im Log“ mit dem Stand neben dem Knopf.
describe('Betriebsbereitschaft: Kopfzeile', () => {
	it('nennt den Stand neben „Neu prüfen“ und wiederholt die Leitfrage nicht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, {
				gesamt: 'warnung',
				befunde: [{ bereich: 'Auslagerung', stufe: 'warnung', befund: 'Kein Ziel außer Haus' }]
			})
		);
		const screen = render(Betriebsbereitschaft);
		const stand = await screen.findByText('1 Punkt offen');
		const knopf = screen.getByRole('button', { name: /Neu prüfen/ });
		expect(stand.parentElement).toBe(knopf.parentElement);
		expect(screen.queryByText(/Was ist eingerichtet/)).toBeNull();
	});
});
