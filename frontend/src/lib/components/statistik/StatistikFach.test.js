import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, screen as seite } from '@testing-library/svelte';
import StatistikAnalysen from './StatistikAnalysen.svelte';
import StatistikDetail from './StatistikDetail.svelte';
import { apiFetch } from '../../apiFetch.js';
import { appState, beginneBerichteVorn } from '../../../inventur/lib/store.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { druckeListe } from '../../utils/listenDruck.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn(async () => true)
}));

// Weder nach dem Namen noch nach der Quote geordnet: So fällt ein Druck in der Folge der Antwort auf.
const FAECHER = [
	{ fach: 'Mathematik', exemplare: 10, ausleihen: 15 },
	{ fach: '', exemplare: 5, ausleihen: 1 },
	{ fach: 'Deutsch', exemplare: 40, ausleihen: 20 }
];
const TITEL = [
	{
		id: 't1',
		titel: 'Bio Band 2',
		autor: 'Autorin 2',
		systematik: 'Bio 2',
		exemplare: 3,
		count: 14,
		signaturen: [{ signatur: 'KS 11', gesamt: 2 }]
	},
	{ id: 't2', titel: 'Bio Band 4', autor: 'Autorin 4', systematik: 'Bio 4', exemplare: 1, count: 0 }
];

/** Die gedruckte Liste mit ihren Zeilen. @returns {any} */
const gedruckt = () => vi.mocked(druckeListe).mock.lastCall?.[0];
beforeEach(() => {
	beginneBerichteVorn();
	uiStore.activeTab = 'berichte';
	vi.mocked(druckeListe).mockClear();
});

/** @param {object} antwort */
const antworte = (antwort) =>
	vi
		.mocked(apiFetch)
		.mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => antwort }));
const zeigeKarte = () => {
	appState.statistikAuswahl.analyse = 'faecher';
	render(StatistikAnalysen, { props: { faecher: FAECHER, nichtGeladen: () => false } });
};
/** @param {string | null} fach */
const zeigeFach = (fach) => {
	appState.fachSeite = { fach, gezeigt: 50 };
	render(StatistikDetail);
};
const adresse = () => String(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]);

// Wie Googles Search Console: Ein Klick auf eine Zeile der Tabelle filtert nach ihr.
describe('Fächer in der Karte: Klick und Druck', () => {
	it('öffnet mit einem Klick auf ein Fach die Seite seiner Titel, ohne Fach mit ""', async () => {
		zeigeKarte();
		await fireEvent.click(seite.getByRole('button', { name: 'Mathematik' }));
		expect(appState.fachSeite).toEqual({ fach: 'Mathematik', gezeigt: 50 });
		expect(uiStore.activeTab).toBe('stats_detail');
		await fireEvent.click(seite.getByRole('button', { name: 'Ohne Fach' }));
		expect(appState.fachSeite.fach).toBe('');
	});

	it('druckt über das Symbol die Fächer in der Ordnung der Tabelle', async () => {
		zeigeKarte();
		await fireEvent.click(seite.getByRole('button', { name: 'Nach Fach sortieren' }));
		await fireEvent.click(seite.getByRole('button', { name: 'Liste drucken' }));
		expect(druckeListe).toHaveBeenCalledOnce();
		expect(gedruckt().zeilen.map((/** @type {any} */ z) => z.zellen[0])).toEqual([
			'Deutsch',
			'Mathematik',
			'Ohne Fach'
		]);
		expect(gedruckt().nebenzeile).toBe(
			'Exemplare im Bestand, Alter ab Erscheinungsjahr und Ausleihen, alle Zeiträume'
		);
	});

	it('zeigt das Symbol nur bei den Fächern', () => {
		render(StatistikAnalysen, { props: { faecher: FAECHER, nichtGeladen: () => false } });
		expect(seite.queryByRole('button', { name: 'Liste drucken' })).toBeNull();
		expect(seite.getByRole('button', { name: 'Alle anzeigen' })).toBeTruthy();
	});
});

describe('Seite eines Fachs', () => {
	it('lädt die Titel des Fachs und nennt Exemplare und „Nie“', async () => {
		antworte({ fach_titel: TITEL });
		zeigeFach('Biologie');
		await seite.findByText('Bio Band 2');
		expect(adresse()).toBe('/api/statistiken?limit=100&fach=Biologie');
		expect(seite.getByRole('heading', { level: 1, name: 'Biologie' })).toBeTruthy();
		expect(
			seite.getByText('Titel des Fachs nach Anzahl der Ausleihen, alle Zeiträume')
		).toBeTruthy();
		expect(seite.getByText(/3 Exemplare/)).toBeTruthy();
		// Wie die Kachel im Medienkatalog: alle Signaturen der Exemplare, die häufigste zuerst.
		expect(seite.getByText('KS 11 · Bio 2')).toBeTruthy();
		expect(seite.getByText('14×')).toBeTruthy();
		expect(seite.getByText('Nie')).toBeTruthy();
		expect(seite.queryByLabelText('Nach Fach filtern')).toBeNull();
	});

	it('zählt in einem Zeitraum 0× statt „Nie“', async () => {
		antworte({ fach_titel: TITEL });
		appState.statistikAuswahl.zeitraum = 'monat';
		zeigeFach('Biologie');
		await seite.findByText('Bio Band 4');
		expect(adresse()).toBe('/api/statistiken?limit=100&zeitraum=monat&fach=Biologie');
		expect(seite.queryByText('Nie')).toBeNull();
		expect(seite.getByText('0×')).toBeTruthy();
	});

	// Ausleihen, die mit ihren Exemplaren gelöscht wurden, zählt die Seite nicht mehr; „Nie“ hieße
	// dann etwas Falsches, wie bei den Ladenhütern (letzte_ausleihe_geloeschter).
	it('nennt einen Titel mit gelöschten Ausleihen 0× statt „Nie“', async () => {
		antworte({ fach_titel: [{ ...TITEL[1], frueher_geliehen: true }] });
		zeigeFach('Biologie');
		await seite.findByText('Bio Band 4');
		expect(seite.queryByText('Nie')).toBeNull();
		expect(seite.getByText('0×')).toBeTruthy();
	});

	it('zeigt die Titel ohne Fach unter „Ohne Fach“', async () => {
		antworte({ fach_titel: TITEL });
		zeigeFach('');
		await seite.findByText('Bio Band 2');
		expect(adresse()).toBe('/api/statistiken?limit=100&fach=');
		expect(seite.getByRole('heading', { level: 1, name: 'Ohne Fach' })).toBeTruthy();
		expect(
			seite.getByText('Titel ohne Fach nach Anzahl der Ausleihen, alle Zeiträume')
		).toBeTruthy();
	});

	it('zeigt zuerst 50 Titel und druckt alle', async () => {
		const viele = Array.from({ length: 60 }, (_, i) => ({
			id: `t${i}`,
			titel: `Titel ${i + 1}`,
			autor: 'A',
			exemplare: 1,
			count: 60 - i
		}));
		antworte({ fach_titel: viele });
		zeigeFach('Biologie');
		await seite.findByText('Titel 1');
		expect(seite.queryByText('Titel 51')).toBeNull();

		await fireEvent.click(seite.getByRole('button', { name: 'Liste drucken' }));
		expect(gedruckt().titel).toBe('Biologie');
		expect(gedruckt().zeilen).toHaveLength(60);

		await fireEvent.click(seite.getByRole('button', { name: 'Mehr laden, noch 10 Zeilen übrig' }));
		expect(seite.getByText('Titel 60')).toBeTruthy();
	});

	it('druckt die Treffer der Suche und nennt das Suchwort', async () => {
		antworte({ fach_titel: TITEL });
		zeigeFach('Biologie');
		await seite.findByText('Bio Band 2');
		await fireEvent.input(seite.getByLabelText('Titel oder Autor suchen'), {
			target: { value: 'Band 4' }
		});
		await fireEvent.click(seite.getByRole('button', { name: 'Liste drucken' }));
		expect(gedruckt().zeilen).toHaveLength(1);
		expect(gedruckt().nebenzeile).toContain('Suche: Band 4');
	});

	it('nennt den Lesefehler statt eines leeren Fachs', async () => {
		antworte({ fach_titel: [], nicht_gelesen: ['fach_titel'] });
		zeigeFach('Biologie');
		expect(await seite.findByText('Statistik nicht geladen')).toBeTruthy();
		expect(seite.queryByText('Noch keine Daten vorhanden')).toBeNull();
	});
});
