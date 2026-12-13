import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import Statistik from './Statistik.svelte';
import { apiFetch } from '../../apiFetch.js';
import {
	appState,
	beginneBerichteVorn,
	beginneKatalogVorn
} from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

beforeEach(() => beginneBerichteVorn());

/** @param {string[]} permissions */
const meldeAn = (permissions) => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
};

/**
 * Eine Statistik ohne Ausleihen und ohne Ladenhüter.
 * @param {string[]} nichtGelesen
 * @param {object} [listen] popular_titles und shelf_warmers, wenn es doch etwas gibt
 */
function antworte(nichtGelesen, listen = {}) {
	vi.mocked(apiFetch).mockImplementation(
		async (url) =>
			/** @type {any} */ ({
				ok: true,
				json: async () =>
					String(url).startsWith('/api/dashboard/summary')
						? { total_overdue: 0, overdue_buckets: [] }
						: {
								popular_titles: [],
								shelf_warmers: [],
								monats_trend: [],
								loss_stats: { gesamt_bestand: 0, verlorene_exemplare: 0, verlust_quote: 0 },
								nicht_gelesen: nichtGelesen,
								...listen
							}
			})
	);
}

const KRABAT = {
	id: 'sw1',
	titel: 'Krabat',
	autor: 'Preußler',
	isbn: '',
	letzte_aus: 'Nie ausgeliehen'
};

describe('Statistik', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	// Renner und Ladenhüter sind Zeilen derselben Art: Beide zeigen vor dem Titel das gespeicherte Cover.
	it('zeigt das Cover auch in der Zeile eines Ladenhüters', async () => {
		antworte([], { shelf_warmers: [{ ...KRABAT, cover_url: '/uploads/covers/k.jpg' }] });
		const screen = render(Statistik);
		await screen.findByText('Gesamtbestand');
		await fireEvent.click(screen.getByRole('button', { name: 'Ladenhüter' }));
		const zeile = (await screen.findByText('Krabat')).closest('tr');
		expect(zeile?.querySelector('img')?.getAttribute('src')).toContain('k.jpg');
	});

	// Die Gegenprobe zum Test darunter: Ein leerer Bestand zeigt die Leerzustände.
	it('zeigt bei leerem Bestand die Leerzustände', async () => {
		antworte([]);
		const screen = render(Statistik);
		expect(await screen.findByText('Gesamtbestand')).toBeTruthy();
		expect(screen.getByText('Noch keine Ausleih-Aktivität im letzten Jahr')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Ladenhüter' }));
		expect(screen.getByText(/Keine Ladenhüter/)).toBeTruthy();
	});

	// Ein Abschnitt, den der Server nicht lesen konnte, ist kein leerer Bestand: Statt vier
	// Nullen und „Keine Ladenhüter" in Grün steht dort, was nicht geladen wurde.
	it('zeigt statt des Leerzustands, welcher Abschnitt nicht geladen wurde', async () => {
		antworte(['renner', 'ladenhueter', 'kennzahlen', 'monats_trend']);
		const screen = render(Statistik);
		expect(await screen.findByText('Kennzahlen nicht geladen')).toBeTruthy();
		expect(screen.queryByText('Gesamtbestand')).toBeNull();
		expect(screen.getByText('Aktivität nicht geladen')).toBeTruthy();
		expect(screen.queryByText(/Noch keine Ausleih-Aktivität/)).toBeNull();
		expect(screen.getByText('Renner nicht geladen')).toBeTruthy();
		expect(screen.queryByText(/Noch keine Ausleihen registriert/)).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Ladenhüter' }));
		expect(screen.getByText('Ladenhüter nicht geladen')).toBeTruthy();
		expect(screen.queryByText(/Keine Ladenhüter/)).toBeNull();
	});
});

// Der gewählte Zeitraum geht als Parameter an den Server; „Alle" schickt keinen.
describe('Statistik: Zeitraum', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('fragt den gewählten Zeitraum ab', async () => {
		antworte([]);
		const screen = render(Statistik);
		await screen.findByText('Gesamtbestand');
		const kennzahlen = () =>
			vi
				.mocked(apiFetch)
				.mock.calls.map(([url]) => String(url))
				.filter((url) => !url.startsWith('/api/dashboard/summary'));
		expect(kennzahlen().at(-1)).not.toContain('zeitraum=');

		await fireEvent.click(screen.getByRole('button', { name: 'Monat' }));

		await waitFor(() => expect(kennzahlen().at(-1)).toContain('zeitraum=monat'));
	});
});

// „Alle anzeigen" öffnete die Detailseite ohne Zeitraum und Bestand; sie zeigte den Gesamtbestand
// aller Zeiten unter dem Satz „im gewählten Zeitraum". Die Kachel der Überfälligen teilte eine
// Zahl der ganzen Schule durch die gefilterten laufenden Ausleihen.
describe('Statistik: Auswahl geht mit', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('gibt Zeitraum und Bestand an „Alle anzeigen" weiter', async () => {
		antworte([]);
		const screen = render(Statistik);
		await screen.findByText('Gesamtbestand');
		await fireEvent.click(screen.getByRole('button', { name: 'LMF' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Monat' }));
		await fireEvent.click(await screen.findByText('Alle anzeigen'));
		expect(appState.statistikAuswahl).toMatchObject({ zeitraum: 'monat', medientyp: 'lmf' });
		expect(uiStore.activeTab).toBe('stats_detail');
	});

	it('fragt die Überfälligen mit dem Bestandsfilter ab', async () => {
		antworte([]);
		const screen = render(Statistik);
		await screen.findByText('Gesamtbestand');
		const uebersicht = () =>
			vi
				.mocked(apiFetch)
				.mock.calls.map(([url]) => String(url))
				.filter((url) => url.startsWith('/api/dashboard/summary'));
		expect(uebersicht().at(-1)).toBe('/api/dashboard/summary');

		await fireEvent.click(screen.getByRole('button', { name: 'Freihand' }));

		await waitFor(() => expect(uebersicht().at(-1)).toBe('/api/dashboard/summary?type=freihand'));
	});
});

// Vom Ladenhüter zum Aussondern: Die Titel-Verwaltung zeigt alle, nach „Zuletzt geliehen“ geordnet,
// und ein Klick auf den Titel öffnet die Buchakte. Beides verlangt view_books, die Statistik nicht.
describe('Statistik: Weg zum Buch', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		antworte([], {
			popular_titles: [{ id: 'r1', titel: 'Momo', autor: 'Ende', count: 9 }],
			shelf_warmers: [KRABAT]
		});
		beginneKatalogVorn();
		Object.assign(appState, { searchQuery: 'Wetter', bestandsAnsicht: 'ohne', activeBookId: null });
		uiStore.activeTab = 'berichte';
		meldeAn(['view_stats', 'view_books']);
	});
	afterEach(() => {
		beginneKatalogVorn();
		Object.assign(appState, { searchQuery: '', bestandsAnsicht: 'mit', activeBookId: null });
		uiStore.activeTab = 'kiosk';
		authStore.currentUser = vorher;
	});

	it.each([
		['Gesamt', ''],
		['LMF', 'Lernmittel'],
		['Freihand', '']
	])(
		'„Alle anzeigen“ öffnet die Ladenhüter in der Titel-Verwaltung (Bestand %s)',
		async (bestand, suche) => {
			const screen = render(Statistik);
			await fireEvent.click(screen.getByRole('button', { name: bestand }));
			await fireEvent.click(await screen.findByRole('button', { name: 'Ladenhüter' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Alle anzeigen' }));
			expect(uiStore.activeTab).toBe('media_catalog');
			expect(appState).toMatchObject({
				katalogReiter: 'admin',
				bestandsAnsicht: 'mit',
				searchQuery: suche,
				titelSortierung: { spalte: 'geliehen', absteigend: false }
			});
		}
	);

	it.each([
		['Renner', 'Momo', 'r1'],
		['Ladenhüter', 'Krabat', 'sw1']
	])('ein Klick auf den Titel öffnet die Buchakte (%s)', async (sicht, titel, id) => {
		const screen = render(Statistik);
		await fireEvent.click(await screen.findByRole('button', { name: sicht }));
		await fireEvent.click(screen.getByRole('button', { name: titel }));
		expect([uiStore.activeTab, appState.activeBookId]).toEqual(['book_detail', id]);
	});

	it('ohne view_books steht der Titel als Text, und den Ladenhütern fehlt der Knopf', async () => {
		meldeAn(['view_stats']);
		const screen = render(Statistik);
		expect((await screen.findByText('Momo')).closest('button')).toBeNull();
		expect(screen.getByRole('button', { name: 'Alle anzeigen' })).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Ladenhüter' }));
		expect(screen.getByText('Krabat').closest('button')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Alle anzeigen' })).toBeNull();
	});

	// Aus der Buchakte zurück wird die Seite neu aufgebaut und steht, wie sie war.
	it('steht nach dem Weg zurück auf derselben Auswahl', async () => {
		const davor = render(Statistik);
		await fireEvent.click(davor.getByRole('button', { name: 'Monat' }));
		await fireEvent.click(await davor.findByRole('button', { name: 'Ladenhüter' }));
		davor.unmount();

		const danach = render(Statistik);
		expect(await danach.findByText('Krabat')).toBeTruthy();
		const gedrueckt = danach
			.getAllByRole('button', { pressed: true })
			.map((knopf) => knopf.textContent?.trim());
		expect(gedrueckt).toEqual(['Gesamt', 'Monat', 'Ladenhüter']);
	});
});
