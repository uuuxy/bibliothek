import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within, screen as seite } from '@testing-library/svelte';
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

// Der Zeitraum gilt für Renner und Fächer. Über den Kennzahlen stehend läse sich „Verluste &
// Schäden“ unter „Monat“ wie der Verlust dieses Monats.
describe('Statistik: Der Zeitraum steht bei den Listen, für die er gilt', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('steht bei Rennern und Fächern, nicht bei den Ladenhütern', async () => {
		antworte([]);
		const screen = render(Statistik);
		const karte = /** @type {HTMLElement} */ (
			(await screen.findByText('Bestands-Analysen')).closest('div.p-5')
		);
		const zeitraum = () => within(karte).queryByRole('group', { name: 'Zeitraum filtern' });
		expect(screen.getAllByRole('group', { name: 'Zeitraum filtern' })).toEqual([zeitraum()]);
		await fireEvent.click(screen.getByRole('button', { name: 'Fächer' }));
		expect(zeitraum()).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Ladenhüter' }));
		expect(zeitraum()).toBeNull();
	});

	it('nennt an „Verluste & Schäden“ den Beginn', async () => {
		antworte([]);
		const screen = render(Statistik);
		const kachel = (await screen.findByText('Verluste & Schäden')).closest('div')?.parentElement;
		expect(kachel?.textContent).toContain('seit Beginn');
	});

	it.each([
		[1, 12.5, /% Quote · 12,50\s€ Wiederbeschaffungswert$/],
		[1, 0, /% Quote$/],
		[0, 0, /% Quote · 0,00\s€ Wiederbeschaffungswert$/]
	])(
		'nennt bei %i Verlusten den Wert %d nur, wenn er bekannt ist',
		async (verluste, wert, ende) => {
			antworte([], {
				loss_stats: { gesamt_bestand: 47, verlorene_exemplare: verluste, verlust_quote: 2 },
				wiederbeschaffungswert_defekt: wert
			});
			const screen = render(Statistik);
			expect((await screen.findByText(/seit Beginn/)).textContent?.trim()).toMatch(ende);
		}
	);

	// Der Schalter steht in der Karte, die er neu lädt: Baute die Seite sich ab, verlöre er den Fokus.
	it('lässt Kennzahlen und Schalter beim Wechsel des Zeitraums stehen', async () => {
		antworte([], { filter_type: 'alle' });
		const screen = render(Statistik);
		const kachel = await screen.findByText('Gesamtbestand');
		const monat = screen.getByRole('button', { name: 'Monat' });

		vi.mocked(apiFetch).mockImplementation(() => new Promise(() => {}));
		await fireEvent.click(monat);
		expect(screen.getByText('Gesamtbestand')).toBe(kachel);
		expect(screen.getByRole('button', { name: 'Monat' })).toBe(monat);
		expect(screen.container.querySelector('[aria-busy="true"]')).toBeTruthy();

		await fireEvent.click(screen.getByRole('button', { name: 'Lernmittel' }));
		expect(screen.queryByText('Gesamtbestand')).toBeNull();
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
		await fireEvent.click(screen.getByRole('button', { name: 'Lernmittel' }));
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

		await fireEvent.click(screen.getByRole('button', { name: 'Bibliothek' }));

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
		['Lernmittel', 'Lernmittel'],
		['Bibliothek', '']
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
		await fireEvent.click(await davor.findByRole('button', { name: 'Monat' }));
		await fireEvent.click(await davor.findByRole('button', { name: 'Fächer' }));
		davor.unmount();

		const danach = render(Statistik);
		expect(await danach.findByText('Noch keine Bücher im Bestand')).toBeTruthy();
		const gedrueckt = danach
			.getAllByRole('button', { pressed: true })
			.map((knopf) => knopf.textContent?.trim());
		expect(gedrueckt).toEqual(['Gesamt', 'Monat', 'Fächer']);
	});
});

// Die Fächer: je Fach die Exemplare im Bestand, ihr Alter, die Ausleihen und die Ausleihen je
// Exemplar, die gefragtesten zuerst. Ein Fach ohne Exemplar im Bestand hat keine Quote und steht am Ende.
describe('Statistik: Fächer', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	const FAECHER = [
		{ fach: 'Deutsch', exemplare: 40, alter: 12, ausleihen: 20 },
		{ fach: 'Mathematik', exemplare: 10, alter: 0, ausleihen: 15 },
		{ fach: 'Biologie', exemplare: 0, alter: null, ausleihen: 3 },
		{ fach: 'Kunst', exemplare: 8, alter: 31, ausleihen: 0 },
		{ fach: '', exemplare: 5, alter: null, ausleihen: 1 }
	];
	// Die Seite steht im document.body; `seite` fragt dort, mit den Typen der Testing Library.
	const tabelle = () =>
		within(seite.getByRole('table', { name: 'Fächer: Exemplare, Alter und Ausleihen je Fach' }));
	const zeilen = () =>
		tabelle()
			.getAllByRole('row')
			.slice(1)
			.map((z) => [...z.querySelectorAll('td')].map((td) => td.textContent?.trim()));
	const zeigeFaecher = async () => {
		await seite.findByText('Gesamtbestand');
		await fireEvent.click(seite.getByRole('button', { name: 'Fächer' }));
	};

	it('ordnet nach Ausleihen je Exemplar und nennt die Titel ohne Fach', async () => {
		antworte([], { faecher: FAECHER });
		render(Statistik);
		await zeigeFaecher();
		expect(zeilen()).toEqual([
			['Mathematik', '10', '0', '15', '1,5'],
			['Deutsch', '40', '12', '20', '0,5'],
			['Ohne Fach', '5', '–', '1', '0,2'],
			['Kunst', '8', '31', '0', '0,0'],
			['Biologie', '0', '–', '3', '–']
		]);
		expect(seite.queryByRole('button', { name: 'Alle anzeigen' })).toBeNull();
	});

	it('ordnet nach einem Klick auf den Kopf nach dem Fach', async () => {
		antworte([], { faecher: FAECHER });
		render(Statistik);
		await zeigeFaecher();
		await fireEvent.click(tabelle().getByRole('button', { name: 'Nach Fach sortieren' }));
		expect(zeilen().map((z) => z[0])).toEqual([
			'Biologie',
			'Deutsch',
			'Kunst',
			'Mathematik',
			'Ohne Fach'
		]);
	});

	it('stellt nach zwei Klicks auf „Alter in Jahren“ das älteste Fach nach oben, ohne Jahr ans Ende', async () => {
		antworte([], { faecher: FAECHER });
		render(Statistik);
		await zeigeFaecher();
		const kopf = () => tabelle().getByRole('button', { name: /^Nach Alter in Jahren/ });
		await fireEvent.click(kopf());
		await fireEvent.click(kopf());
		expect(zeilen().map((z) => z[0])).toEqual([
			'Kunst',
			'Deutsch',
			'Mathematik',
			'Biologie',
			'Ohne Fach'
		]);
	});

	it('zeigt den Leerzustand und den Lesefehler', async () => {
		antworte([]);
		const leer = render(Statistik);
		await zeigeFaecher();
		expect(seite.getByText('Noch keine Bücher im Bestand')).toBeTruthy();
		leer.unmount();

		antworte(['faecher']);
		render(Statistik);
		await zeigeFaecher();
		expect(seite.getByText('Fächer nicht geladen')).toBeTruthy();
		expect(seite.queryByText('Noch keine Bücher im Bestand')).toBeNull();
	});
});
