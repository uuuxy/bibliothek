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
