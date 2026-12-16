import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { apiFetch } from '../../lib/apiFetch.js';
import { beginneKatalogVorn } from '$lib/store.svelte.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';

vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const ALT = { id: 'b1', title: 'Green Line 3', isbn: '978-3-06-013076-4', author: 'Cornelsen' };
const NEU = { id: 'b2', title: 'Mathe live 7', isbn: '978-3-12-720070-3', author: 'Klett' };

// Der Server kennt das Exemplar B-9001 als eines von „Mathe live 7“.
function exemplarGehoertZuNeu() {
	vi.mocked(apiFetch).mockImplementation(
		async (url) =>
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					treffer: String(url).includes('B-9001') ? { titel_id: 'b2', barcode: 'B-9001' } : null
				})
			})
	);
}

async function scanne(/** @type {string} */ code) {
	const feld = await screen.findByLabelText(/Suchen nach Titel/);
	await fireEvent.input(feld, { target: { value: code } });
}

// Ein Titel, der nach dem Öffnen der Seite dazukam, fehlt der geladenen Liste. Gehört ein
// gescanntes Exemplar zu ihm, holt die Seite die Liste neu, statt einen Knopf dafür zu nennen.
describe('Medienkatalog: Exemplar eines Titels, der nach dem Laden dazukam', () => {
	beforeEach(() => {
		vergissTitelListen();
		beginneKatalogVorn();
		vi.mocked(holeBuecherListe).mockReset();
		exemplarGehoertZuNeu();
	});

	it('lädt die Liste neu und zeigt den Titel', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValueOnce([ALT]).mockResolvedValue([ALT, NEU]);
		render(Katalogseite);
		await screen.findByRole('heading', { level: 2, name: 'Green Line 3' });

		await scanne('B-9001');

		expect(await screen.findByText('Exemplar B-9001 gehört zu „Mathe live 7“')).toBeTruthy();
		expect(holeBuecherListe).toHaveBeenCalledTimes(2);
		expect(screen.queryByText(/in dieser Liste fehlt/)).toBeNull();
	});

	// Der Satz gilt erst, wenn die neu geholte Liste den Titel auch nicht hat.
	it('sagt nicht „fehlt in dieser Liste“, solange die Liste neu kommt', async () => {
		/** @type {(liste: any[]) => void} */
		let liefere = () => {};
		vi.mocked(holeBuecherListe)
			.mockResolvedValueOnce([ALT])
			.mockReturnValueOnce(new Promise((r) => (liefere = r)));
		render(Katalogseite);
		await screen.findByRole('heading', { level: 2, name: 'Green Line 3' });

		await scanne('B-9001');
		await vi.waitFor(() => expect(holeBuecherListe).toHaveBeenCalledTimes(2));
		expect(screen.queryByText(/in dieser Liste fehlt/)).toBeNull();

		liefere([ALT]);
		expect(
			await screen.findByText('Exemplar B-9001 gehört zu einem Titel, der in dieser Liste fehlt')
		).toBeTruthy();
	});

	it('fragt je Titel einmal und nennt ihn danach als fehlend', async () => {
		vi.mocked(holeBuecherListe).mockResolvedValue([ALT]);
		render(Katalogseite);
		await screen.findByRole('heading', { level: 2, name: 'Green Line 3' });

		await scanne('B-9001');
		expect(
			await screen.findByText('Exemplar B-9001 gehört zu einem Titel, der in dieser Liste fehlt')
		).toBeTruthy();
		await scanne('Green');
		await scanne('B-9001');
		await screen.findByText('Exemplar B-9001 gehört zu einem Titel, der in dieser Liste fehlt');

		expect(holeBuecherListe).toHaveBeenCalledTimes(2);
	});
});
