import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, screen, waitFor } from '@testing-library/svelte';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../lib/components/buchakte/titelLoeschen.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	loescheTitelMitRueckfrage: vi.fn()
}));

import { apiFetch } from '../../../lib/apiFetch.js';
import { serverAntwort } from '../../../lib/serverAntwort.js';
import { loescheTitelMitRueckfrage } from '../../../lib/components/buchakte/titelLoeschen.js';
import { authStore } from '../../../lib/stores/authStore.svelte.js';
import { snackbars } from '../../../lib/stores/snackbars.svelte.js';
import { uiStore } from '../../../lib/stores/uiStore.svelte.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import {
	appState,
	beginneKatalogVorn,
	oeffneMaske,
	vergissGesuchtes,
	vergissTitel
} from '$lib/store.svelte.js';
import TitelVerwaltung from './TitelVerwaltung.svelte';

// Die Maske geht auch vom Stift in „Suche & Filter“ und aus der Buchakte auf. Geht sie zu, über das
// Kreuz, nach dem Speichern oder nach dem Löschen, steht wieder da, woher sie kam. Die Maske aus der
// eigenen Liste lässt die Titel-Verwaltung stehen.

const MATHE = {
	id: 'a',
	title: 'Mathe 9',
	isbn: '',
	author: 'Autor',
	subject: 'Mathematik',
	medientyp: 'Buch',
	istLernmittel: false,
	signatur: 'Ma 9',
	coverUrl: '',
	stock: 1,
	standorte: [],
	schlagworte: [],
	gesamt: 1,
	verfuegbar: 1,
	imZulauf: 0
};

/** Der Server kennt nur Mathe 9. @param {boolean} [titelFehlt] das Holen des Titels scheitert */
function server(titelFehlt = false) {
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const pfad = String(url);
		if (pfad.startsWith('/api/books/vorhanden')) return serverAntwort(200, { vorhanden: null });
		if (/^\/api\/books(\?|$)/.test(pfad)) return serverAntwort(200, [MATHE]);
		if (pfad === '/api/books/a') {
			return titelFehlt
				? serverAntwort(500, { error: 'Ein interner Serverfehler ist aufgetreten' })
				: serverAntwort(200, MATHE);
		}
		return serverAntwort(200, []);
	});
}

const klicke = (/** @type {string} */ name) =>
	fireEvent.click(screen.getByRole('button', { name }));
const maskeOffen = () => screen.findByRole('heading', { name: 'Titel bearbeiten' });
const wo = () => [uiStore.activeTab, appState.katalogReiter, appState.activeBookId];

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin' });
	vergissTitelListen();
	vergissGesuchtes();
	beginneKatalogVorn();
	appState.adminAuthenticated = true;
	uiStore.verlasseOhneRueckfrage('media_catalog');
	uiStore.buchakteAus = 'kiosk';
	vi.mocked(apiFetch).mockReset();
	vi.mocked(loescheTitelMitRueckfrage).mockReset();
	for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
	server();
});
afterEach(() => (authStore.currentUser = null));

describe('TitelVerwaltung: die Maske führt zurück, woher sie kam', () => {
	it('vom Stift in „Suche & Filter“: das Kreuz führt in die Suche', async () => {
		oeffneMaske(MATHE);
		render(TitelVerwaltung);
		await maskeOffen();

		await klicke('Schließen');

		expect(wo()).toEqual(['media_catalog', 'catalog', null]);
		expect(appState.maskeAus).toBeNull();
	});

	it('aus der Buchakte: nach dem Speichern steht wieder die Akte da', async () => {
		oeffneMaske(MATHE, 'a');
		render(TitelVerwaltung);
		await maskeOffen();

		await klicke('Speichern');

		await waitFor(() => expect(wo()).toEqual(['book_detail', 'catalog', 'a']));
		expect(vi.mocked(apiFetch).mock.calls.map(([url, o]) => `${o?.method} ${url}`)).toContain(
			'PUT /api/books/a'
		);
	});

	it('aus der Buchakte gelöscht: dorthin, wohin der Pfeil der Akte führte', async () => {
		vi.mocked(loescheTitelMitRueckfrage).mockImplementation(async (ids) => {
			vergissTitel(ids);
			return { geloescht: ids, geblieben: [] };
		});
		oeffneMaske(MATHE, 'a');
		render(TitelVerwaltung);
		await maskeOffen();

		await klicke('Titel löschen');

		await waitFor(() => expect(wo()).toEqual(['kiosk', 'catalog', null]));
	});

	it('kommt der Titel nicht, steht mit der Meldung wieder da, woher die Maske aufging', async () => {
		server(true);
		oeffneMaske(MATHE, 'a');
		render(TitelVerwaltung);

		await waitFor(() => expect(wo()).toEqual(['book_detail', 'catalog', 'a']));
		expect(snackbars.toasts.map((t) => t.message)).toContain(
			'Buch konnte nicht vollständig geladen werden, Bearbeiten abgebrochen'
		);
	});

	it('aus der eigenen Liste bleibt die Titel-Verwaltung stehen', async () => {
		appState.katalogReiter = 'admin';
		render(TitelVerwaltung);
		await fireEvent.click(await screen.findByText('Mathe 9'));
		await maskeOffen();

		await klicke('Schließen');

		expect(wo()).toEqual(['media_catalog', 'admin', null]);
		expect(await screen.findByText('Mathe 9')).toBeTruthy();
	});

	it('wer die Seite anders verlässt, nimmt den Weg nicht mit', async () => {
		oeffneMaske(MATHE, 'a');
		const { unmount } = render(TitelVerwaltung);
		await maskeOffen();

		unmount();

		expect(appState.maskeAus).toBeNull();
	});
});
