import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(),
	apiPost: vi.fn()
}));

import { tick } from 'svelte';
import { bescheideStore } from '../../stores/bescheide.svelte.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';
import BescheideTabelle from './BescheideTabelle.svelte';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';

// Die Stufe zwischen Mahnliste und Bescheid: „Verlust melden" beendet die Ausleihe, das
// Kind fällt aus der Mahnliste — und stand bis zum 15.09.2026 nirgends mehr. Der Reiter
// „Schadensersatz" gibt ihr eine Zeile mit dem einen nächsten Schritt.
describe('BescheideTabelle', () => {
	it('zeigt die Forderung ohne Brief mit „Bescheid erstellen" und ruft den Dialog für das Kind', async () => {
		bescheideStore.ausstehend = [
			{
				schueler_id: 's1',
				schueler_name: 'Mira Muster',
				klasse: '07B',
				anzahl: 2,
				summe: 20,
				seit: '2026-09-01T00:00:00Z',
				land: true
			}
		];
		bescheideStore.liste = [];
		const onBescheid = vi.fn();
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid });

		expect(screen.getByText('Bescheid noch nicht erstellt')).toBeTruthy();
		expect(screen.getByText(/2 Forderungen/)).toBeTruthy();
		await screen.getByRole('button', { name: 'Bescheid erstellen' }).click();
		expect(onBescheid).toHaveBeenCalledWith('s1');
	});

	it('bietet für ein Bücherei-Buch keinen Bescheid an', () => {
		bescheideStore.ausstehend = [
			{
				schueler_id: 's2',
				schueler_name: 'Ben Beispiel',
				klasse: '',
				anzahl: 1,
				summe: 5,
				seit: '2026-09-01T00:00:00Z',
				land: false
			}
		];
		bescheideStore.liste = [];
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });
		expect(screen.getByText('Kein Bescheid des Landes')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Bescheid erstellen' })).toBeNull();
	});

	it('lässt erledigte Briefe weg und zeigt „Übergeben" nur nach Fristablauf', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [
			{
				id: 'a',
				referenznummer: 'R-1',
				status: 'offen',
				frist_abgelaufen: true,
				frist_bis: '2026-08-01',
				brief_datum: '2026-07-01',
				gesamtbetrag: 10,
				anzahl_positionen: 1,
				schueler_name: 'A'
			},
			{
				id: 'b',
				referenznummer: 'R-2',
				status: 'offen',
				frist_abgelaufen: false,
				frist_bis: '2026-12-01',
				brief_datum: '2026-11-01',
				gesamtbetrag: 10,
				anzahl_positionen: 1,
				schueler_name: 'B'
			},
			{
				id: 'c',
				referenznummer: 'R-3',
				status: 'erledigt',
				frist_bis: '2026-08-01',
				brief_datum: '2026-07-01',
				gesamtbetrag: 10,
				anzahl_positionen: 1,
				schueler_name: 'C'
			}
		];
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });
		expect(screen.getByText('R-1')).toBeTruthy();
		expect(screen.getByText('R-2')).toBeTruthy();
		expect(screen.queryByText('R-3')).toBeNull();
		expect(screen.getAllByRole('button', { name: 'Übergeben' })).toHaveLength(1);
		expect(screen.getByText('Frist läuft')).toBeTruthy();
	});

	// „Keine offenen Schadensersatz-Fälle." stand auch da, solange die Listen nie gekommen waren:
	// beim ersten Laden und wenn es scheiterte.
	it('nennt den Grund statt der Entwarnung, wenn die Listen nie kamen', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [];
		bescheideStore.geladen = false;
		bescheideStore.ladefehler = 'Die Datenbank antwortet nicht';
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });
		expect(screen.getByText('Schadensersatz nicht geladen')).toBeTruthy();
		expect(screen.getByText('Die Datenbank antwortet nicht')).toBeTruthy();
		expect(screen.queryByText('Keine offenen Schadensersatz-Fälle')).toBeNull();
	});

	it('zeigt beim ersten Laden den Ladekreis statt der Entwarnung', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [];
		bescheideStore.geladen = false;
		bescheideStore.ladefehler = '';
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });
		expect(screen.getByRole('progressbar')).toBeTruthy();
		expect(screen.queryByText('Keine offenen Schadensersatz-Fälle')).toBeNull();
	});

	it('sagt nach gelungenem Laden, dass nichts offen ist', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [];
		bescheideStore.geladen = true;
		bescheideStore.ladefehler = '';
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });
		expect(screen.getByText('Keine offenen Schadensersatz-Fälle')).toBeTruthy();
	});

	/** Ein Brief nach Fristablauf, der übergeben werden kann. */
	const faellig = {
		id: 'b9',
		referenznummer: '4711 2026 1234 0009',
		schueler_id: 's9',
		schueler_name: 'Ida Frist',
		klasse: '08G2',
		anzahl_positionen: 1,
		brief_datum: '2026-09-01T00:00:00Z',
		frist_bis: '2026-09-29T00:00:00Z',
		gesamtbetrag: 22,
		status: 'offen',
		frist_abgelaufen: true
	};

	// Verweigerte der Browser den Tab, geschah nichts, und niemand erfuhr, warum.
	it('meldet beim Nachdruck, wenn der Browser den Tab verweigert', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [faellig];
		vi.stubGlobal(
			'open',
			vi.fn(() => null)
		);
		const meldung = vi.spyOn(snackbars, 'addToast');
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });

		screen.getByRole('button', { name: /Nachdruck/ }).click();

		expect(meldung).toHaveBeenCalledWith(PDF_BLOCKIERT, 'warning');
		vi.unstubAllGlobals();
	});

	it('Suche und Klassenfilter der Seite wirken auf Forderungen und Briefe', async () => {
		const forderung = (id, name, klasse) => ({
			schueler_id: id,
			schueler_name: name,
			klasse,
			anzahl: 1,
			summe: 10,
			seit: '2026-09-01T00:00:00Z',
			land: true
		});
		bescheideStore.ausstehend = [
			forderung('s1', 'Mira Muster', '07B'),
			forderung('s2', 'Ole Öztürk', '09A')
		];
		bescheideStore.liste = [{ ...faellig, schueler_name: 'Lea Lang', klasse: '09A' }];
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });

		mahnwesenStore.suche = 'ozturk';
		await tick();
		expect(screen.queryByText('Ole Öztürk')).toBeTruthy();
		expect(screen.queryByText('Mira Muster')).toBeNull();
		expect(screen.queryByText('Lea Lang')).toBeNull();

		mahnwesenStore.suche = '';
		mahnwesenStore.gewaehlteKlasse = '09A';
		await tick();
		expect(screen.queryByText('Mira Muster')).toBeNull();
		expect(screen.queryByText('Lea Lang')).toBeTruthy();
		expect(bescheideStore.klassen).toEqual(['07B', '09A']);

		mahnwesenStore.suche = 'niemand';
		await tick();
		expect(screen.getByText('Keine Treffer für die Klasse oder die Suche')).toBeTruthy();
		mahnwesenStore.suche = '';
		mahnwesenStore.gewaehlteKlasse = '';
	});

	it('sperrt „Übergeben", solange eine Übergabe läuft', () => {
		bescheideStore.ausstehend = [];
		bescheideStore.liste = [faellig];
		bescheideStore.uebergibt = 'b9';
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });

		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: /Übergeben/ })
		);
		expect(knopf.disabled).toBe(true);
		bescheideStore.uebergibt = '';
	});

	// M3 Buttons: gefüllt „ideally for only one action on a page“; die Hauptaktion einer Zeile
	// steht tonal, „Nachdruck“ daneben umrandet.
	it('setzt die Hauptaktion der Zeile tonal, nicht gefüllt', () => {
		bescheideStore.ausstehend = [
			{
				schueler_id: 's1',
				schueler_name: 'Mira Muster',
				klasse: '07B',
				anzahl: 1,
				summe: 10,
				seit: '2026-09-01T00:00:00Z',
				land: true
			}
		];
		bescheideStore.liste = [faellig];
		const screen = render(BescheideTabelle, { darfSchreiben: true, onBescheid: vi.fn() });

		for (const name of ['Bescheid erstellen', 'Übergeben']) {
			const k = screen.getByRole('button', { name }).className;
			expect(k).toContain('bg-secondary-container');
			expect(k).not.toContain('bg-primary');
		}
		expect(screen.getByRole('button', { name: /Nachdruck/ }).className).toContain(
			'border-outline-variant'
		);
	});
});
