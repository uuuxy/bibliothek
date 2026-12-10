import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import Bestandstabelle from './Bestandstabelle.svelte';
import { appState } from '$lib/store.svelte.js';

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

		// Die Werkzeugzeile zählt jetzt nur noch die sichtbare Zeile …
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

// Mit dem ersten Kästchen tauscht die Werkzeugzeile wie im Mahnwesen (docs/sweeps.md, Toolbars):
// „Titel anlegen“ und „Cover herunterladen“ wirken nicht auf die Auswahl und machen ihren Aktionen
// Platz, das X hebt sie auf.
describe('Bestandstabelle: Werkzeugzeile bei Auswahl', () => {
	it('tauscht die Knöpfe gegen die Aktionen der Auswahl und hebt sie mit dem X auf', async () => {
		const { getByLabelText, getByRole, queryByRole, getByText } = zeige([
			buch('1', 'Mathe 5'),
			buch('2', 'Deutsch 5')
		]);
		expect(getByRole('button', { name: 'Titel anlegen' })).toBeTruthy();
		expect(queryByRole('button', { name: 'Löschen' })).toBeNull();

		await fireEvent.click(getByLabelText('Alle Bücher auswählen'));
		expect(getByText('2 ausgewählt')).toBeTruthy();
		// Umrandet: In der Werkzeugzeile trägt nur „Löschen“ eine Fläche (docs/sweeps.md, Toolbars).
		expect(getByRole('button', { name: 'Zum Klassensatz hinzufügen' }).className).toContain(
			'border-outline-variant'
		);
		expect(getByRole('button', { name: 'Löschen' })).toBeTruthy();
		expect(queryByRole('button', { name: 'Titel anlegen' })).toBeNull();
		expect(queryByRole('button', { name: 'Cover herunterladen' })).toBeNull();

		await fireEvent.click(getByRole('button', { name: 'Auswahl aufheben' }));
		expect(queryByRole('button', { name: 'Löschen' })).toBeNull();
		expect(getByRole('button', { name: 'Titel anlegen' })).toBeTruthy();
		expect(/** @type {HTMLInputElement} */ (getByLabelText('Alle Bücher auswählen')).checked).toBe(
			false
		);
	});
});
