import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, within, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';
import MahnwesenTabelle from './MahnwesenTabelle.svelte';
import { apiFetch } from '../../apiFetch.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';

// Nur apiFetch ersetzen, den Rest des Moduls behalten (siehe MahnwesenAktionen.test.js).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

/**
 * Die Spalte „Status" nennt, was hinausging: wie oft und wann zuletzt ein Mahnbrief
 * gedruckt wurde. Vorher stand dort „1. Erinnerung" oder „Mahnung", gerechnet aus den Tagen
 * über der Frist, gleich ob je ein Brief gedruckt wurde.
 */
beforeEach(async () => {
	/** @type {any} */ (apiFetch).mockResolvedValue({
		ok: true,
		json: async () => ({
			klassen: [
				{
					klasse: '07H2',
					schueler: [
						{
							schueler_id: 's1',
							name: 'Ida Zweimal',
							klasse: '07H2',
							medien: [
								{
									ausleihe_id: 'a1',
									titel: 'Band A',
									tage_ueberfaellig: 20,
									mahnstufe: 2,
									letztes_mahndatum: '2026-09-26'
								},
								{ ausleihe_id: 'a2', titel: 'Band B', tage_ueberfaellig: 3, mahnstufe: 0 }
							]
						},
						{
							schueler_id: 's2',
							name: 'Timo Nochnie',
							klasse: '07H2',
							medien: [{ ausleihe_id: 'a3', titel: 'Band C', tage_ueberfaellig: 30, mahnstufe: 0 }]
						}
					]
				}
			]
		})
	});
	await mahnwesenStore.lade();
	if (mahnwesenStore.gefilterteSchueler.length !== 2) throw new Error('Testdaten nicht geladen');
});

describe('MahnwesenTabelle', () => {
	it('nennt je Kind, wie oft und wann zuletzt gemahnt wurde', () => {
		const liste = render(MahnwesenTabelle);

		const ida = within(liste.getByRole('row', { name: /Ida Zweimal/ }));
		expect(ida.getByText('2× gemahnt, zuletzt 26.09.2026')).toBeTruthy();
		expect(ida.getByText('20 Tage überfällig')).toBeTruthy();

		// 30 Tage über der Frist und kein Brief: Die Zeile sagt das, statt „Mahnung" zu nennen.
		const timo = within(liste.getByRole('row', { name: /Timo Nochnie/ }));
		expect(timo.getByText('noch nicht gemahnt')).toBeTruthy();
		expect(timo.getByText('30 Tage überfällig')).toBeTruthy();

		expect(liste.queryByText('Mahnung')).toBeNull();
		expect(liste.queryByText('1. Erinnerung')).toBeNull();
	});

	// Die Liste trägt auch verliehene Geräte; ein Tablet ist kein Buch.
	it('zählt je Kind die überfälligen Ausleihen', () => {
		const liste = render(MahnwesenTabelle);
		expect(liste.getByRole('columnheader', { name: 'Ausleihen' })).toBeTruthy();
		expect(
			within(liste.getByRole('row', { name: /Ida Zweimal/ })).getByText(/2 Ausleihen/)
		).toBeTruthy();
		expect(
			within(liste.getByRole('row', { name: /Timo Nochnie/ })).getByText(/1 Ausleihe\b/)
		).toBeTruthy();
	});
});

// „Auswahl aufheben“ in der Werkzeugzeile leert die Auswahl, die Haken der Tabelle müssen mitgehen.
// Nach einem Klick hielt das Kästchen seinen Haken fest, weil die Seite ihn schon im Klick umschaltet
// (ui/Kaestchen): „Alle auswählen“ blieb angehakt, obwohl nichts mehr ausgewählt war.
describe('MahnwesenTabelle: Haken nach „Auswahl aufheben“', () => {
	it('nimmt den Haken im Kopf und in der Zeile weg', async () => {
		const liste = render(MahnwesenTabelle);
		const kopf = /** @type {HTMLInputElement} */ (
			liste.getByLabelText('Alle überfälligen Schüler auswählen')
		);
		try {
			await fireEvent.click(kopf);
			expect(mahnwesenStore.gewaehlteKennungen.size).toBe(2);
			mahnwesenStore.waehleKeine();
			await tick();
			expect(kopf.checked, 'der Kopf blieb angehakt').toBe(false);

			const zeile = /** @type {HTMLInputElement} */ (liste.getByLabelText('Ida Zweimal auswählen'));
			await fireEvent.click(zeile);
			expect(zeile.checked).toBe(true);
			mahnwesenStore.waehleKeine();
			await tick();
			expect(zeile.checked, 'die Zeile blieb angehakt').toBe(false);
		} finally {
			mahnwesenStore.waehleKeine();
		}
	});

	// Über einer Suche ohne Treffer wählte der Kopf keine Zeile, behielt aber seinen Haken, auch
	// nachdem die Suche wieder Zeilen zeigte. Gesperrt nimmt der Browser keinen Klick an (jsdom
	// schaltet ihn bei fireEvent trotzdem um, deshalb prüft der Test die Sperre).
	it('ist über einer Suche ohne Treffer gesperrt', async () => {
		const liste = render(MahnwesenTabelle);
		const kopf = /** @type {HTMLInputElement} */ (
			liste.getByLabelText('Alle überfälligen Schüler auswählen')
		);
		try {
			mahnwesenStore.suche = 'niemand';
			await tick();
			expect(kopf.disabled).toBe(true);
			mahnwesenStore.suche = '';
			await tick();
			expect(kopf.disabled).toBe(false);
			expect(kopf.checked, 'der Kopf blieb angehakt').toBe(false);
		} finally {
			mahnwesenStore.suche = '';
			mahnwesenStore.waehleKeine();
		}
	});
});

// Die Frist endet mit dem Tag: Am Tag danach steht das Buch in der Liste, mit null vollen Tagen.
describe('MahnwesenTabelle: die Frist lief gestern ab', () => {
	it('heißt „seit heute überfällig“, nicht „heute fällig“', async () => {
		/** @type {any} */ (apiFetch).mockResolvedValueOnce({
			ok: true,
			json: async () => ({
				klassen: [
					{
						klasse: '07H2',
						schueler: [0, 1].map((tage) => ({
							schueler_id: `t${tage}`,
							name: `Frist ${tage}`,
							klasse: '07H2',
							medien: [{ ausleihe_id: `t${tage}`, titel: 'Band', tage_ueberfaellig: tage }]
						}))
					}
				]
			})
		});
		await mahnwesenStore.lade();
		const liste = render(MahnwesenTabelle);
		const zeile = (/** @type {RegExp} */ name) => within(liste.getByRole('row', { name }));
		expect(zeile(/Frist 0/).getByText('seit heute überfällig')).toBeTruthy();
		expect(zeile(/Frist 1/).getByText('1 Tag überfällig')).toBeTruthy();
	});
});
