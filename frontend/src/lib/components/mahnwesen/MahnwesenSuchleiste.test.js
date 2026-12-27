import { describe, it, expect, vi, afterEach } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/svelte';
import MahnwesenSuchleiste from './MahnwesenSuchleiste.svelte';
import { apiFetch } from '../../apiFetch.js';
import { bescheideStore } from '../../stores/bescheide.svelte.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

const ehemalige = { klasse: 'Ehemalige', ehemalige: true, schueler: [] };

// Die Klassen der Oberstufe beginnen mit einem Buchstaben: Nach dem Alphabet stünden die Ehemaligen
// zwischen E2 und Q1. Eine offene Forderung haben sie oft ohne ein überfälliges Buch; dann nennt sie
// die Mahnliste nicht.
describe('Mahnwesen: Klassenfilter der Seite', () => {
	afterEach(() => (bescheideStore.ausstehend = []));

	it.each([
		['in Mahnliste und Forderungen', [{ klasse: 'Q1', schueler: [] }, ehemalige]],
		['nur in den Forderungen', [{ klasse: 'Q1', schueler: [] }]]
	])('nennt die Ehemaligen einmal und am Ende: %s', async (_, klassen) => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ klassen }) })
		);
		await mahnwesenStore.lade();
		bescheideStore.ausstehend = ['Ehemalige', 'E2', '07B'].map((klasse) => ({ klasse }));
		render(MahnwesenSuchleiste, { onMahnlauf: () => {}, darfMahnen: true });

		await fireEvent.click(screen.getByLabelText('Nach Klasse filtern'));
		const zeilen = screen.getAllByRole('option').map((o) => o.textContent?.trim());
		expect(zeilen).toEqual(['Alle Klassen', '07B', 'E2', 'Q1', 'Ehemalige']);
	});
});
