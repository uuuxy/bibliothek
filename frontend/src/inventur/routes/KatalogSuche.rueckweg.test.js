import { describe, it, expect, vi, beforeEach } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { appState, beginneKatalogVorn, vergissGesuchtes } from '$lib/store.svelte.js';
import { authStore } from '../../lib/stores/authStore.svelte.js';
import { erstelleTitelListe, vergissTitelListen } from '$lib/titelListe.svelte.js';

vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => Response.json({ treffer: null }))
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const reihe = (/** @type {string} */ titel, /** @type {number} */ anzahl) =>
	Array.from({ length: anzahl }, (_, i) => ({ id: `${titel}${i}`, title: `${titel} ${i}` }));
const KATALOG = [...reihe('Wetterbuch', 120), ...reihe('Sternenbuch', 70)];

const suchfeld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText(/Suchen nach Titel/));
const suche = (/** @type {string} */ wort) =>
	fireEvent.input(suchfeld(), { target: { value: wort } });
const kacheln = (/** @type {string} */ titel) =>
	screen.queryAllByRole('checkbox', { name: new RegExp(`^${titel} \\d+ auswählen$`) }).length;
const mehrLaden = () => fireEvent.click(screen.getByRole('button', { name: /^Mehr laden/ }));

async function oeffne() {
	render(Katalogseite);
	await waitFor(() => expect(kacheln('Wetterbuch')).toBeGreaterThan(0));
}

// Die Buchakte baut die Seite ab. Ohne Suchwort und Zahl der Kacheln gäbe es die Stelle nicht mehr,
// an die rollstandBehalten zurückrollt.
describe('Suche & Filter: zurück aus der Buchakte', () => {
	beforeEach(() => {
		vergissTitelListen();
		beginneKatalogVorn();
		vi.mocked(holeBuecherListe).mockReset();
		vi.mocked(holeBuecherListe).mockResolvedValue(KATALOG);
	});

	it('steht das Suchwort noch da, mit so vielen Kacheln wie vorher', async () => {
		await oeffne();
		await suche('Wetterbuch');
		await mehrLaden();
		expect(kacheln('Wetterbuch')).toBe(100);

		cleanup();
		await oeffne();
		expect(suchfeld().value).toBe('Wetterbuch');
		expect([kacheln('Wetterbuch'), kacheln('Sternenbuch')]).toEqual([100, 0]);
	});

	it('beginnt nach einem anderen Bildschirm vorn', async () => {
		await oeffne();
		await suche('Wetterbuch');
		await mehrLaden();

		cleanup();
		beginneKatalogVorn();
		await oeffne();
		expect(suchfeld().value).toBe('');
		expect(kacheln('Wetterbuch')).toBe(50);
	});

	it('eine neue Suche zeigt wieder die ersten fünfzig', async () => {
		await oeffne();
		await suche('Wetterbuch');
		await mehrLaden();
		await suche('Sternenbuch');
		expect(kacheln('Sternenbuch')).toBe(50);
	});

	it('der Stift öffnet die Maske und merkt sich, dass sie aus der Suche kam', async () => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin' });
		vergissGesuchtes();
		await oeffne();
		await suche('Wetterbuch');

		await fireEvent.click(screen.getAllByRole('button', { name: 'Buch schnell bearbeiten' })[0]);

		expect(appState.maskeAus).toEqual({ reiter: 'catalog', ausAkte: false, akte: null });
		expect([appState.katalogReiter, appState.bookToEdit?.id]).toEqual(['admin', 'Wetterbuch0']);
		authStore.currentUser = null;
	});

	it('die Liste behält ihre Länge, wenn sie im Hintergrund neu kommt', async () => {
		await oeffne();
		await mehrLaden();
		expect(kacheln('Wetterbuch')).toBe(100);

		vi.mocked(holeBuecherListe).mockResolvedValue(KATALOG.slice(1));
		await erstelleTitelListe(() => 'mit').lade();
		await waitFor(() => expect(screen.queryByText('Wetterbuch 0')).toBeNull());
		expect(kacheln('Wetterbuch')).toBe(100);
	});
});
