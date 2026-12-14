import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import Bestandstabelle from './Bestandstabelle.svelte';
import { appState, beginneKatalogVorn, vergissGesuchtes } from '$lib/store.svelte.js';

// Die Auswahl für Massenaktionen darf nur enthalten, was in der Liste steht
// (Rasterdurchgang 06.09.2026).
//
// Vorher überlebte sie jeden Such- und Filterwechsel: „Alle auswählen" bei 312 Titeln,
// dann „Mathe" tippen — vier Zeilen sichtbar, keine angehakt, und die Werkzeugleiste
// sagte weiter „Löschen (312)". Die Rückfrage nannte dieselbe Zahl, gelöscht worden wären
// die 312 unsichtbaren Titel. Derselbe Weg führt über „Zum Klassensatz hinzufügen".
const buch = (/** @type {string} */ id, /** @type {string} */ titel) => ({
	id,
	titel,
	autor: 'Autor',
	isbn: '',
	verfuegbar: 1,
	gesamt: 1,
	exemplare: []
});

/** @param {any[]} books */
function zeige(books, onDelete = vi.fn()) {
	return render(Bestandstabelle, {
		titelListe: books,
		laedt: false,
		onOpenDetail: vi.fn(),
		onCreateNew: vi.fn(),
		onDelete,
		onAssignClass: vi.fn(),
		onRetryCovers: vi.fn()
	});
}

describe('Bestandstabelle: Auswahl und Massenaktion', () => {
	it('nimmt beim Filtern die unsichtbaren Zeilen aus der Auswahl', async () => {
		const geloescht = vi.fn();
		const { rerender, getByLabelText, getByRole, getByText } = zeige(
			[buch('1', 'Mathe 5'), buch('2', 'Deutsch 5'), buch('3', 'Physik 7')],
			geloescht
		);
		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		expect(getByText('3 ausgewählt')).toBeTruthy();

		// Suche eingegrenzt: nur noch ein Titel in der Liste.
		await rerender({ titelListe: [buch('1', 'Mathe 5')] });

		// Die Auswahlleiste zählt jetzt nur noch die sichtbare Zeile …
		expect(
			getByText('1 ausgewählt'),
			'die Leiste zählt weiter die unsichtbaren Zeilen'
		).toBeTruthy();
		// … und wer löscht, trifft auch nur sie.
		await fireEvent.click(getByRole('button', { name: 'Löschen' }));
		expect(geloescht.mock.calls[0][0], 'die Massenaktion traf unsichtbare Zeilen').toEqual(['1']);
	});

	// docs/sweeps.md, „Unsichtbar markiert“: Eine neue Suche leert die Markierung, auch was danach
	// noch in der Liste steht. Nachgeladen bleibt sie (oben).
	it('leert die Markierung mit einer neuen Suche', async () => {
		const { getByLabelText, getByText, queryByText } = zeige([
			buch('1', 'Mathe 5'),
			buch('2', 'Deutsch 5')
		]);
		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		expect(getByText('2 ausgewählt')).toBeTruthy();

		await fireEvent.input(getByLabelText('Titel durchsuchen'), { target: { value: 'Mathe' } });
		expect(queryByText('2 ausgewählt')).toBeNull();
		appState.searchQuery = '';
	});
});

// „Löschen (n)" nahm die Markierung schon beim Klick weg: Nach einer Ablehnung des Servers, nach
// „Abbrechen" in der Rückfrage und nach einem Doppelklick, dessen zweiter Klick die Rückfrage
// schloss, musste jeder Titel neu markiert werden, in Chromium, Firefox und WebKit (OFFEN.md
// 5.106). Wie bei den Exemplaren der Buchakte bleibt markiert, was nicht gelöscht ist.
describe('Bestandstabelle: Löschen der markierten Titel', () => {
	const zwei = () => [buch('1', 'Mathe 5'), buch('2', 'Deutsch 5')];

	it('lässt die Titel markiert, wenn das Löschen nicht gelang', async () => {
		const { getByLabelText, getByRole, getByText } = zeige(
			zwei(),
			vi.fn(async () => {})
		);
		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));

		await fireEvent.click(getByRole('button', { name: 'Löschen' }));
		await new Promise((weiter) => setTimeout(weiter));

		expect(getByText('2 ausgewählt'), 'die Markierung ging mit dem Klick').toBeTruthy();
	});

	it('nimmt die gelöschten Titel aus der Markierung', async () => {
		const { getByLabelText, getByRole, queryByRole, rerender } = zeige(
			zwei(),
			vi.fn(async () => {})
		);
		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		await fireEvent.click(getByRole('button', { name: 'Löschen' }));

		await rerender({ titelListe: [] });

		expect(queryByRole('button', { name: 'Löschen' })).toBeNull();
	});

	it('schickt keinen zweiten Auftrag, solange der erste läuft', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		const onDelete = vi.fn(() => new Promise((weiter) => (fertig = () => weiter(undefined))));
		const { getByLabelText, getByRole } = zeige(zwei(), onDelete);
		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		const knopf = /** @type {HTMLButtonElement} */ (getByRole('button', { name: 'Löschen' }));

		await fireEvent.click(knopf);
		await fireEvent.click(knopf);

		expect(onDelete, 'ein zweiter Auftrag vor der Antwort').toHaveBeenCalledTimes(1);
		expect(knopf.disabled, 'gesperrt, solange das Löschen läuft').toBe(true);
		fertig();
		await vi.waitFor(() => expect(knopf.disabled).toBe(false));
	});
});

// Die Aktionen für markierte Titel stehen unten in der Auswahlleiste wie in Leserdatei und Buchakte:
// Wer markiert, rollt durch die Liste, und oben wären sie nach wenigen Zeilen aus dem Bild.
describe('Bestandstabelle: Auswahlleiste', () => {
	const LEISTE = { name: 'Aktionen für die ausgewählten Titel' };

	it('zeigt die Aktionen der Auswahl unten, lässt die Zeile oben stehen und hebt sie mit dem X auf', async () => {
		const { getByLabelText, getByRole, queryByRole } = zeige([
			buch('1', 'Mathe 5'),
			buch('2', 'Deutsch 5')
		]);
		expect(queryByRole('region', LEISTE)).toBeNull();

		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		const leiste = getByRole('region', LEISTE);
		const knoepfe = [...leiste.querySelectorAll('button')].map((b) =>
			(b.getAttribute('aria-label') ?? b.textContent ?? '').trim()
		);
		expect(knoepfe).toEqual(['Zum Klassensatz hinzufügen', 'Löschen', 'Auswahl aufheben']);
		expect(leiste.textContent).toContain('2 ausgewählt');
		// Umrandet: In der Leiste trägt nur „Löschen“ eine Fläche (docs/sweeps.md, Toolbars).
		expect(getByRole('button', { name: 'Zum Klassensatz hinzufügen' }).className).toContain(
			'border-outline-variant'
		);
		for (const name of ['Titel anlegen', 'Cover herunterladen'])
			expect(leiste.contains(getByRole('button', { name })), `${name} bleibt oben`).toBe(false);

		await fireEvent.click(getByRole('button', { name: 'Auswahl aufheben' }));
		expect(queryByRole('region', LEISTE)).toBeNull();
		expect(/** @type {HTMLInputElement} */ (getByLabelText('Alle Bücher auswählen')).checked).toBe(
			false
		);
	});
});

// Wie im Katalog: „Weitere Bücher laden“ gilt der Liste, in der es jemand gedrückt hat.
describe('Bestandstabelle: Zahl der gezeigten Titel', () => {
	afterEach(() => {
		beginneKatalogVorn();
		vergissGesuchtes();
	});

	it('zeigt nach einer neuen Suche und in der anderen Sicht wieder die ersten fünfzig', async () => {
		const viele = Array.from({ length: 120 }, (_, i) => buch(String(i), `Band ${i}`));
		const { container, getByRole, getByLabelText } = zeige(viele);
		const weitere = () => fireEvent.click(getByRole('button', { name: /^Weitere Bücher laden/ }));
		const zahl = () => container.querySelectorAll('tbody tr').length;

		await weitere();
		expect(zahl()).toBe(100);
		await fireEvent.input(getByLabelText('Titel durchsuchen'), { target: { value: 'Band' } });
		expect(zahl(), 'neue Suche').toBe(50);

		await weitere();
		await fireEvent.click(getByRole('button', { name: 'Ohne Exemplare' }));
		expect(zahl(), 'andere Sicht').toBe(50);
	});
});

// Die Köpfe „Titel“ und „Zuletzt geliehen“ ordnen die Liste, wie in der Leserdatei. Welche Reihenfolge
// entsteht, prüft titelSortierung.test.js.
describe('Bestandstabelle: Ordnen nach einer Spalte', () => {
	afterEach(beginneKatalogVorn);

	const zeilen = (/** @type {HTMLElement} */ container) =>
		[...container.querySelectorAll('tbody tr')].map((z) => z.querySelector('button')?.textContent);
	const titel = (/** @type {string} */ title, /** @type {string} */ letzteAusleihe) => ({
		...buch(title, title),
		title,
		letzteAusleihe
	});

	it('holt mit „Zuletzt geliehen“ die älteste Ausleihe nach oben, auch aus dem Teil unter „Weitere Bücher laden“', async () => {
		const viele = Array.from({ length: 60 }, (_, i) =>
			titel(`Band ${i}`, `${2025 - Math.floor(i / 12)}-01-0${(i % 9) + 1}`)
		);
		viele.push(titel('Zuletzt in der Liste', '2001-01-01'));
		const { container, getByRole } = zeige(viele);
		expect(zeilen(container)[0]?.trim()).toBe('Band 0');

		await fireEvent.click(getByRole('button', { name: 'Nach Zuletzt geliehen sortieren' }));
		expect(zeilen(container)[0]?.trim()).toBe('Zuletzt in der Liste');
		expect(getByRole('columnheader', { name: /Zuletzt geliehen/ }).getAttribute('aria-sort')).toBe(
			'ascending'
		);

		await fireEvent.click(
			getByRole('button', { name: 'Nach Zuletzt geliehen absteigend sortieren' })
		);
		expect(zeilen(container)[0]?.trim()).toBe('Band 8');
	});

	it('behält die Ordnung, wenn die Maske die Tabelle abbaut, und beginnt nach dem Verlassen vorn', async () => {
		const zwei = [titel('A', '2024-01-01'), titel('B', '2003-01-01')];
		const erste = zeige(zwei);
		await fireEvent.click(erste.getByRole('button', { name: 'Nach Zuletzt geliehen sortieren' }));
		erste.unmount();
		expect(zeilen(zeige(zwei).container).map((t) => t?.trim())).toEqual(['B', 'A']);

		beginneKatalogVorn();
		expect(appState.titelSortierung).toEqual({ spalte: '', absteigend: false });
	});
});
