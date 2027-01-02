import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, within, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import SchulbuchBestand from './SchulbuchBestand.svelte';

const BESTAND = {
	anzahl_titel: 3,
	exemplare: 1234,
	verliehen: 1100,
	verfuegbar: 120,
	uebrige: 14,
	faecher: [
		{
			titel: 'Deutsch',
			exemplare: 1,
			zeilen: [
				{
					id: 'd',
					title: 'Lesebuch',
					isbn: '9783060000011',
					jahrgangVon: 5,
					jahrgangBis: 5,
					gesamt: 1,
					verliehen: 0,
					verfuegbar: 1
				}
			]
		},
		{
			titel: 'Mathematik',
			exemplare: 1233,
			zeilen: [
				{
					id: 'm',
					title: 'Zahlen',
					isbn: '9783060000028',
					jahrgangVon: 7,
					jahrgangBis: 10,
					gesamt: 1203,
					verliehen: 1090,
					verfuegbar: 104,
					auflagenBestand: [
						{ id: 'neu', auflage: '6. Aufl.', erscheinungsjahr: 2024, gesamt_bestand: 1200 },
						{ id: 'alt', auflage: '5. Aufl.', erscheinungsjahr: 2018, gesamt_bestand: 3 }
					]
				},
				{ id: 'f', title: 'Formeln', isbn: '', gesamt: 30, verliehen: 10, verfuegbar: 16 }
			]
		}
	],
	aussonderungen: {
		titel: 'Aussonderungen seit dem 16.09.2026',
		exemplare: 2,
		zeilen: [
			{
				datum: '2026-12-22T10:00:00+01:00',
				titel: 'Erdkunde alt',
				signatur: 'Erd 5',
				grund_text: 'Alter Bestand',
				anzahl: 2,
				barcodes: 'B-1, B-2'
			}
		]
	}
};

/** @param {any} inhalt @param {number} [status] */
const antworte = (inhalt, status = 200) =>
	vi.mocked(apiFetch).mockResolvedValueOnce(new Response(JSON.stringify(inhalt), { status }));
/** @param {HTMLElement} tabelle */
const zeilen = (tabelle) =>
	within(tabelle)
		.getAllByRole('row')
		.slice(1)
		.map((z) =>
			within(z)
				.getAllByRole('cell')
				.map((c) => c.textContent?.replace(/\s+/g, ' ').trim())
		);

describe('SchulbuchBestand', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('zeigt die Summe, je Fach seine Bücher und darunter die Aussonderungen', async () => {
		antworte(BESTAND);
		render(SchulbuchBestand);
		expect(
			await screen.findByText(
				'3 Titel mit 1.234 Exemplaren: 1.100 verliehen, 120 verfügbar, 14 gesperrt, reserviert oder im Abholfach'
			)
		).toBeTruthy();
		expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual([
			'Deutsch · 1 Exemplar',
			'Mathematik · 1.233 Exemplare',
			'Aussonderungen seit dem 16.09.2026 · 2 Exemplare'
		]);
		expect(zeilen(screen.getByRole('table', { name: 'Schulbuch-Bestand, Deutsch' }))).toEqual([
			['Lesebuch', '9783060000011', '5', '1', '0', '1']
		]);
		expect(zeilen(screen.getByRole('table', { name: 'Schulbuch-Bestand, Mathematik' }))).toEqual([
			[
				'Zahlen Bestand aus 2 Auflagen: 1.200 Exemplare der 6. Aufl. · 2024, 3 Exemplare der 5. Aufl. · 2018',
				'9783060000028',
				'7–10',
				'1.203',
				'1.090',
				'104'
			],
			['Formeln', '', '', '30', '10', '16']
		]);
		const weg = screen.getByRole('table', {
			name: 'Schulbuch-Bestand, Aussonderungen seit dem 16.09.2026'
		});
		expect(zeilen(weg)).toEqual([
			['22.12.2026', 'Erdkunde alt', 'Erd 5', 'Alter Bestand', '2', 'B-1, B-2']
		]);
	});

	it('beginnt in der Ordnung des Blatts; ein Spaltenkopf ordnet alle Fächer, ein zweiter Klick dreht um', async () => {
		const buch = (/** @type {any} */ b) => ({
			isbn: '',
			gesamt: 1,
			verliehen: 0,
			verfuegbar: 1,
			...b
		});
		antworte({
			...BESTAND,
			faecher: [
				{
					titel: 'Deutsch',
					exemplare: 9,
					zeilen: [
						buch({ id: '1', title: 'Wörter', jahrgangVon: 5, jahrgangBis: 5, verfuegbar: 4 }),
						buch({ id: '2', title: 'Ähren 10', jahrgangVon: 7, jahrgangBis: 7, verfuegbar: 2 }),
						buch({ id: '3', title: 'Ähren 9', verfuegbar: 4 })
					]
				},
				{
					titel: 'Mathe',
					exemplare: 2,
					zeilen: [
						buch({ id: '4', title: 'Zahlen', jahrgangVon: 5, jahrgangBis: 6, verfuegbar: 9 }),
						buch({ id: '5', title: 'Brüche', jahrgangVon: 6, jahrgangBis: 6, verfuegbar: 1 })
					]
				}
			]
		});
		render(SchulbuchBestand);
		const deutsch = await screen.findByRole('table', { name: 'Schulbuch-Bestand, Deutsch' });
		const mathe = screen.getByRole('table', { name: 'Schulbuch-Bestand, Mathe' });
		const titel = () => [deutsch, mathe].map((t) => zeilen(t).map((z) => z[0]));
		const klick = (/** @type {string} */ name) =>
			fireEvent.click(within(deutsch).getByRole('button', { name }));
		expect(titel()).toEqual([
			['Wörter', 'Ähren 10', 'Ähren 9'],
			['Zahlen', 'Brüche']
		]);
		expect(within(mathe).getByRole('columnheader', { name: /Jahrgang/ }).ariaSort).toBe(
			'ascending'
		);

		await klick('Nach Titel sortieren');
		expect(titel()).toEqual([
			['Ähren 9', 'Ähren 10', 'Wörter'],
			['Brüche', 'Zahlen']
		]);
		await klick('Nach Verfügbar sortieren');
		await klick('Nach Verfügbar absteigend sortieren');
		expect(titel()).toEqual([
			['Wörter', 'Ähren 9', 'Ähren 10'],
			['Zahlen', 'Brüche']
		]);
	});

	it('nennt gesperrte Exemplare nur, wenn es welche gibt, und sagt, wenn nichts abging', async () => {
		antworte({
			...BESTAND,
			uebrige: 0,
			aussonderungen: { titel: 'Aussonderungen seit dem 16.09.2026', exemplare: 0, zeilen: [] }
		});
		render(SchulbuchBestand);
		expect(
			await screen.findByText('3 Titel mit 1.234 Exemplaren: 1.100 verliehen, 120 verfügbar')
		).toBeTruthy();
		expect(screen.getByText('In dieser Zeit wurde kein Schulbuch ausgesondert')).toBeTruthy();
	});

	it('sagt ohne Schulbücher nur das', async () => {
		antworte({
			anzahl_titel: 0,
			exemplare: 0,
			verliehen: 0,
			verfuegbar: 0,
			uebrige: 0,
			faecher: [],
			aussonderungen: { titel: 'Aussonderungen seit dem 16.09.2026', exemplare: 0, zeilen: [] }
		});
		render(SchulbuchBestand);
		expect(await screen.findByText('Keine Schulbücher im Bestand')).toBeTruthy();
		expect(screen.queryByText(/0 Titel/)).toBeNull();
	});

	it('nennt den Fehler des Servers und lädt auf „Erneut versuchen“ neu', async () => {
		antworte({ error: 'Der Schulbuch-Bestand konnte nicht gelesen werden' }, 500);
		antworte(BESTAND);
		render(SchulbuchBestand);
		expect(
			await screen.findByText('Der Schulbuch-Bestand konnte nicht gelesen werden')
		).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: /Erneut versuchen/ }));
		expect(await screen.findByText('Deutsch · 1 Exemplar')).toBeTruthy();
	});
});
