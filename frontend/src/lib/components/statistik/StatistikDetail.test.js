import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { cleanup, render, fireEvent } from '@testing-library/svelte';
import StatistikDetail from './StatistikDetail.svelte';
import { apiFetch } from '../../apiFetch.js';
import { appState, beginneBerichteVorn } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

const RENNER = [
	{ id: 't1', titel: 'Brücke nach Terabithia', autor: 'Paterson', count: 12 },
	{ id: 't2', titel: 'Momo', autor: 'Ende', count: 9, cover_url: '/covers/momo.webp' }
];

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => ({ popular_titles: RENNER }) })
	);
	beginneBerichteVorn();
});

// Die Detailseite lud immer ohne Zeitraum und Bestand und sagte trotzdem „im gewählten
// Zeitraum". Jetzt lädt sie die Auswahl der Übersicht und nennt sie.
describe('Statistik-Detailseite: Auswahl der Übersicht', () => {
	it('lädt Zeitraum und Bestand und nennt sie unter der Überschrift', async () => {
		Object.assign(appState.statistikAuswahl, { zeitraum: 'monat', medientyp: 'lmf' });
		const screen = render(StatistikDetail);
		await screen.findByText('Brücke nach Terabithia');
		expect(String(vi.mocked(apiFetch).mock.calls.at(-1)?.[0])).toBe(
			'/api/statistiken?limit=100&zeitraum=monat&type=lmf'
		);
		expect(
			screen.getByText('Nach Anzahl der Ausleihen in den letzten 30 Tagen, nur Lernmittel')
		).toBeTruthy();
	});

	it('nennt ohne Auswahl alle Zeiträume und den ganzen Bestand (direkter Aufruf)', async () => {
		const screen = render(StatistikDetail);
		await screen.findByText('Brücke nach Terabithia');
		expect(String(vi.mocked(apiFetch).mock.calls.at(-1)?.[0])).toBe('/api/statistiken?limit=100');
		expect(screen.getByText('Nach Anzahl der Ausleihen, alle Zeiträume')).toBeTruthy();
	});
});

describe('Statistik-Detailseite', () => {
	// Die Buchakte eines Titels baut die Seite ab.
	it('behält Suchwort und Filter bis zum Weg zurück aus der Buchakte', async () => {
		const hin = render(StatistikDetail);
		await hin.findByText('Momo');
		await fireEvent.input(hin.getByLabelText('Titel oder Autor suchen'), {
			target: { value: 'Paterson' }
		});
		expect(hin.queryByText('Momo')).toBeNull();

		cleanup();
		const zurueck = render(StatistikDetail);
		await zurueck.findByText('Brücke nach Terabithia');
		expect(zurueck.queryByText('Momo')).toBeNull();
		expect(zurueck.getByLabelText('Titel oder Autor suchen')).toHaveProperty('value', 'Paterson');
	});

	// Wer in der Buchakte den letzten Titel eines Fachs löscht oder umträgt, kommt auf eine Liste
	// ohne dieses Fach zurück: Das Feld zeigte „Bitte wählen“, und die Liste blieb leer.
	it('hebt einen Filter auf, den die neue Liste nicht mehr kennt', async () => {
		const titel = RENNER.map((t) => ({ ...t, fachbereich: 'Deutsch', systematik: 'Kri' }));
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ popular_titles: titel }) })
		);
		Object.assign(appState.rennerFilter, { fach: 'Musik', systematik: 'Kri' });
		const screen = render(StatistikDetail);
		expect(await screen.findByText('Momo')).toBeTruthy();
		expect(appState.rennerFilter).toMatchObject({ fach: 'alle', systematik: 'Kri' });
	});

	it('behält den Filter, wenn die Liste nicht kam', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ popular_titles: [], nicht_gelesen: ['renner'] })
			})
		);
		appState.rennerFilter.fach = 'Musik';
		const screen = render(StatistikDetail);
		await screen.findByText('Statistik nicht geladen');
		expect(appState.rennerFilter.fach).toBe('Musik');
	});

	it('nennt je Titel Zahl und Autor', async () => {
		const screen = render(StatistikDetail);
		expect(await screen.findByText('Brücke nach Terabithia')).toBeTruthy();
		expect(screen.getByText('12×')).toBeTruthy();
		expect(screen.getByText('2 von 2 Einträgen')).toBeTruthy();
	});

	// Ohne Cover steht die Initiale wie in der Übersicht und in den übrigen Listen
	// (ui/BuchCover), nicht ein Buch-Emoji.
	it('zeigt ohne Cover die Initiale statt eines Emojis', async () => {
		const screen = render(StatistikDetail);
		const zeile = (await screen.findByText('Brücke nach Terabithia')).closest('li');
		expect(zeile?.textContent).not.toContain('📖');
		expect(zeile?.firstElementChild?.textContent?.trim()).toBe('B');
		expect(screen.container.querySelector('li img[src*="momo"]')).toBeTruthy();
	});

	// Eine Liste, die der Server nicht lesen konnte, kommt leer an und ist kein leerer Bestand.
	it('zeigt den Ladefehler, wenn der Server die Liste nicht lesen konnte', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({ popular_titles: [], nicht_gelesen: ['renner'] })
			})
		);
		const screen = render(StatistikDetail);
		expect(await screen.findByText('Statistik nicht geladen')).toBeTruthy();
		expect(screen.queryByText('Noch keine Daten vorhanden')).toBeNull();
		expect(screen.queryByText('0 von 0 Einträgen')).toBeNull();
	});
});

// Wie in der Übersicht: Der Titel öffnet die Buchakte, wenn das Konto sie öffnen darf.
describe('Statistik-Detailseite: Weg zum Buch', () => {
	const vorher = authStore.currentUser;
	afterEach(() => {
		authStore.currentUser = vorher;
		appState.activeBookId = null;
		uiStore.activeTab = 'kiosk';
	});

	it.each([
		[
			['view_stats', 'view_books'],
			['book_detail', 't2']
		],
		[['view_stats'], ['stats_detail', null]]
	])('mit %j führt der Klick auf den Titel nach %j', async (permissions, ziel) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		uiStore.activeTab = 'stats_detail';
		const screen = render(StatistikDetail);
		await fireEvent.click(await screen.findByText('Momo'));
		expect([uiStore.activeTab, appState.activeBookId]).toEqual(ziel);
	});
});

// Die Suche auf der Seite filtert die geladene Liste nach Titel oder Autor.
describe('Statistik-Detailseite: Suche', () => {
	it('zeigt nur die Titel, die zum Suchwort passen', async () => {
		const screen = render(StatistikDetail);
		await screen.findByText('Momo');

		await fireEvent.input(screen.getByLabelText('Titel oder Autor suchen'), {
			target: { value: 'pater' }
		});

		expect(screen.getByText('Brücke nach Terabithia')).toBeTruthy();
		expect(screen.queryByText('Momo')).toBeNull();
	});

	// Dieselbe Regel wie die übrigen Listen (passtZurSuche): Umlaut ausgeschrieben, Wörter in
	// beliebiger Folge über Titel und Autor.
	it('findet mit ausgeschriebenem Umlaut und Wörtern in anderer Folge', async () => {
		const screen = render(StatistikDetail);
		await screen.findByText('Momo');

		await fireEvent.input(screen.getByLabelText('Titel oder Autor suchen'), {
			target: { value: 'Paterson Bruecke' }
		});

		expect(screen.getByText('Brücke nach Terabithia')).toBeTruthy();
		expect(screen.queryByText('Momo')).toBeNull();
	});
});

// Die Statistiken sind ein Reiter von „Berichte“: Der Pfeil führt dorthin zurück und auf diesen
// Reiter, nicht auf das Zugangsbuch, mit dem die Seite sonst beginnt.
describe('Statistik-Detailseite: Rückweg', () => {
	it('führt auf „Berichte“ mit dem Reiter Statistiken', async () => {
		uiStore.activeTab = 'stats_detail';
		const screen = render(StatistikDetail);
		await fireEvent.click(screen.getByRole('button', { name: 'Zurück zur Statistik' }));
		expect(uiStore.activeTab).toBe('berichte');
		expect(appState.berichteReiter).toBe('statistiken');
	});
});
