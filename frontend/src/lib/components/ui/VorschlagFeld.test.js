import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import VorschlagFeld from './VorschlagFeld.svelte';
import * as geometrie from './selectGeometrie.js';

vi.mock('./selectGeometrie.js', { spy: true });

// Ein Textfeld mit Vorschlägen aus dem Bestand (Signatur, Standort, Ziel beim Zusammenführen).
// Geprüft wird, was die Liste des Browsers vorher von allein leistete: freie Eingabe, Enter an
// das Formular, Escape zuerst an die Liste, ein Klick in die Liste ohne Fokusverlust. Dazu, was
// sie nicht konnte: keine Liste bei leerem Feld ohne Wunsch, der Zusatz rechts im Eintrag.
// „Wsd“ steht vorn: Nur so zeigt sich, dass vorn Passendes beim Tippen nach vorn rückt.
const vorschlaege = [
	{ wert: 'Wsd', zusatz: '1 Titel' },
	{ wert: 'Sd', zusatz: '21 Titel' },
	{ wert: 'Sdk 2', zusatz: '4 Titel' },
	{ wert: 'Pg', zusatz: '464 Titel' }
];

/** @param {Record<string, any>} [props] */
function feld(props = {}) {
	const screen = render(VorschlagFeld, {
		value: '',
		vorschlaege,
		'aria-label': 'Signatur',
		...props
	});
	const eingabe = /** @type {HTMLInputElement} */ (screen.getByRole('combobox'));
	return { screen, eingabe };
}

/** @param {import('@testing-library/svelte').RenderResult<any>} screen */
const zeilen = (screen) =>
	screen.queryAllByRole('option').map((o) => o.textContent?.replace(/\s+/g, ' ').trim());

/** @param {HTMLInputElement} eingabe @param {string} text */
const tippe = (eingabe, text) => fireEvent.input(eingabe, { target: { value: text } });

describe('VorschlagFeld', () => {
	it('zeigt bei leerem Feld keine Liste, beim Tippen die passenden Werte, die vorn passenden zuerst', async () => {
		const { screen, eingabe } = feld();
		await fireEvent.focus(eingabe);
		expect(screen.queryByRole('listbox'), 'kein Aufklappen beim Hineinklicken').toBeNull();

		await tippe(eingabe, 'sd');
		expect(zeilen(screen)).toEqual(['Sd 21 Titel', 'Sdk 2 4 Titel', 'Wsd 1 Titel']);
		expect(eingabe.getAttribute('aria-expanded')).toBe('true');
		expect(eingabe.getAttribute('aria-controls')).toBe(screen.getByRole('listbox').id);
	});

	it('übernimmt mit Pfeil abwärts und Enter den markierten Wert und schließt die Liste', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 's');
		await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
		await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
		const aktiv = eingabe.getAttribute('aria-activedescendant');
		expect(document.getElementById(/** @type {string} */ (aktiv))?.textContent).toContain('Sdk 2');

		const weiter = await fireEvent.keyDown(eingabe, { key: 'Enter' });
		expect(weiter, 'das Enter gehört der Liste, nicht dem Formular').toBe(false);
		expect(eingabe.value).toBe('Sdk 2');
		expect(screen.queryByRole('listbox')).toBeNull();
	});

	it('lässt Enter ohne markierten Vorschlag an das Formular gehen und behält den getippten Text', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 'S');
		expect(screen.getByRole('listbox'), 'die Liste ist offen, nur nichts markiert').toBeTruthy();
		expect(await fireEvent.keyDown(eingabe, { key: 'Enter' })).toBe(true);
		expect(eingabe.value).toBe('S');
	});

	it('schließt mit Escape nur die Liste; das zweite Escape gehört dem Dialog', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 's');
		expect(await fireEvent.keyDown(eingabe, { key: 'Escape' })).toBe(false);
		expect(screen.queryByRole('listbox')).toBeNull();
		expect(await fireEvent.keyDown(eingabe, { key: 'Escape' })).toBe(true);
	});

	it('zeigt über den Pfeil im Feld alle Werte; ein Klick übernimmt, und der Fokus bleibt im Feld', async () => {
		const { screen, eingabe } = feld();
		eingabe.focus();
		await fireEvent.click(screen.getByRole('button', { name: 'Vorschläge zeigen' }));
		expect(zeilen(screen)).toHaveLength(4);

		const pg = screen.getByRole('option', { name: /Pg/ });
		expect(await fireEvent.mouseDown(pg), 'sonst verlöre das Feld den Fokus').toBe(false);
		await fireEvent.click(pg);
		expect(eingabe.value).toBe('Pg');
		expect(document.activeElement).toBe(eingabe);
		expect(screen.queryByRole('listbox')).toBeNull();
	});

	it('hebt die Markierung auf, wenn neue Vorschläge ankommen', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 's');
		await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
		expect(eingabe.getAttribute('aria-activedescendant')).toBeTruthy();

		await screen.rerender({ vorschlaege: [{ wert: 'Sz' }, ...vorschlaege] });
		expect(
			eingabe.getAttribute('aria-activedescendant'),
			'sonst zeigte sie auf eine andere Zeile'
		).toBeNull();
		expect(await fireEvent.keyDown(eingabe, { key: 'Enter' })).toBe(true);
	});

	it('schließt die Liste mit Tab, ohne die Taste zu verhindern', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 's');
		expect(await fireEvent.keyDown(eingabe, { key: 'Tab' })).toBe(true);
		expect(screen.queryByRole('listbox')).toBeNull();
	});

	it('ruft das oninput des Aufrufers weiter auf, etwa für die Suche am Server', async () => {
		const oninput = vi.fn();
		const { eingabe } = feld({ oninput });
		await tippe(eingabe, 'W');
		expect(oninput).toHaveBeenCalledTimes(1);
	});

	it('zeigt ohne Vorschläge keinen Pfeil und keine Liste', async () => {
		const { screen, eingabe } = feld({ vorschlaege: [] });
		expect(screen.queryByRole('button', { name: 'Vorschläge zeigen' })).toBeNull();
		await tippe(eingabe, 's');
		expect(screen.queryByRole('listbox')).toBeNull();
		expect(eingabe.getAttribute('aria-expanded')).toBe('false');
	});

	// ChipFeld macht aus einer Wahl sofort einen Chip und übernimmt mit Enter und Komma selbst.
	it('meldet eine Wahl an onwaehlen, mit Klick wie mit Enter', async () => {
		const onwaehlen = vi.fn();
		const { screen, eingabe } = feld({ onwaehlen });
		await tippe(eingabe, 'sd');
		await fireEvent.click(screen.getByRole('option', { name: /Sdk 2/ }));
		await tippe(eingabe, 'p');
		await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
		await fireEvent.keyDown(eingabe, { key: 'Enter' });
		expect(onwaehlen.mock.calls).toEqual([['Sdk 2'], ['Pg']]);
	});

	it('gibt dem onkeydown des Aufrufers nur Tasten, die die Liste nicht verbraucht hat', async () => {
		/** @type {string[]} */
		const bekommen = [];
		const { eingabe } = feld({
			onkeydown: (/** @type {KeyboardEvent} */ e) => bekommen.push(e.key)
		});
		await tippe(eingabe, 's');
		await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
		await fireEvent.keyDown(eingabe, { key: 'Enter' });
		await fireEvent.keyDown(eingabe, { key: 'Enter' });
		await tippe(eingabe, 's');
		await fireEvent.keyDown(eingabe, { key: 'Escape' });
		await fireEvent.keyDown(eingabe, { key: ',' });
		expect(bekommen, 'Pfeil, Wahl und Escape gehören der Liste').toEqual(['Enter', ',']);
	});

	it('schließt die Liste, wenn der Aufrufer das Feld leert', async () => {
		const { screen, eingabe } = feld();
		await tippe(eingabe, 's');
		expect(screen.getByRole('listbox')).toBeTruthy();
		await screen.rerender({ value: '' });
		expect(screen.queryByRole('listbox')).toBeNull();
	});

	// Die letzte Zeile legt an, was getippt ist (SignaturWahl). Sie ist kein Wert: Gewählt ruft sie
	// den Aufrufer, und im Feld steht weiter der getippte Text.
	describe('mit einer Zeile, die anlegt', () => {
		const anlegen = { text: '„S“ anlegen', tat: vi.fn() };
		beforeEach(() => {
			anlegen.tat.mockReset();
		});

		it('steht am Ende und ruft beim Klick den Aufrufer, ohne das Feld zu ändern', async () => {
			const onwaehlen = vi.fn();
			const { screen, eingabe } = feld({ neu: anlegen, onwaehlen });
			await tippe(eingabe, 's');
			expect(zeilen(screen)).toEqual([
				'Sd 21 Titel',
				'Sdk 2 4 Titel',
				'Wsd 1 Titel',
				'„S“ anlegen'
			]);

			await fireEvent.click(screen.getByRole('option', { name: '„S“ anlegen' }));
			expect(anlegen.tat).toHaveBeenCalledTimes(1);
			expect(onwaehlen).not.toHaveBeenCalled();
			expect(eingabe.value).toBe('s');
			expect(screen.queryByRole('listbox')).toBeNull();
		});

		it('ist mit Pfeil aufwärts und Enter zu erreichen; Enter ohne Markierung geht ans Formular', async () => {
			const { eingabe } = feld({ neu: anlegen });
			await tippe(eingabe, 's');
			expect(await fireEvent.keyDown(eingabe, { key: 'Enter' })).toBe(true);
			expect(anlegen.tat).not.toHaveBeenCalled();

			await fireEvent.keyDown(eingabe, { key: 'ArrowUp' });
			expect(await fireEvent.keyDown(eingabe, { key: 'Enter' })).toBe(false);
			expect(anlegen.tat).toHaveBeenCalledTimes(1);
		});

		it('steht auch ohne einen passenden Vorschlag da, dann ohne Trennlinie', async () => {
			const { screen, eingabe } = feld({ neu: anlegen });
			await tippe(eingabe, 'xyz');
			expect(zeilen(screen)).toEqual(['„S“ anlegen']);
			expect(screen.queryByRole('presentation')).toBeNull();

			await tippe(eingabe, 's');
			expect(screen.getByRole('presentation').textContent).toContain('„S“ anlegen');
			// Das Plus steht nur an ihr.
			expect(
				screen.getAllByRole('option').map((o) => !!o.querySelector('[data-icon="add"]'))
			).toEqual([false, false, false, true]);
		});

		// Die Trennlinie gehört zur Höhe, nach der sich die Lage der Liste richtet.
		it('rechnet die Trennlinie in die Höhe der Liste ein', async () => {
			const box = vi.spyOn(geometrie, 'berechneBox');
			const { eingabe } = feld({ neu: anlegen });
			await tippe(eingabe, 's');
			expect(box).toHaveBeenLastCalledWith(eingabe, 4, true);
			await tippe(eingabe, 'xyz');
			expect(box).toHaveBeenLastCalledWith(eingabe, 1, false);
		});

		it('zeigt zu ihr keine Vorschau', async () => {
			vi.useFakeTimers();
			try {
				const vorschau = createRawSnippet((/** @type {() => string} */ wert) => ({
					render: () => `<p data-testid="vorschau">${wert()}</p>`
				}));
				const { screen, eingabe } = feld({ neu: anlegen, vorschau });
				await tippe(eingabe, 's');
				await fireEvent.keyDown(eingabe, { key: 'ArrowUp' });
				await vi.advanceTimersByTimeAsync(500);
				expect(screen.queryByTestId('vorschau')).toBeNull();
			} finally {
				vi.useRealTimers();
			}
		});
	});

	// Die Vorschau (Cover unter einer Signatur) geht auf wie ein Untermenü in material-web: nach
	// 400 ms, für Maus und Pfeiltasten. Ein anderer Eintrag nimmt die alte sofort weg.
	it('zeigt die Vorschau zum markierten Wert nach 400 ms, ein neuer Eintrag nimmt sie sofort weg', async () => {
		vi.useFakeTimers();
		try {
			const vorschau = createRawSnippet((/** @type {() => string} */ wert) => ({
				render: () => `<p data-testid="vorschau">${wert()}</p>`
			}));
			const { screen, eingabe } = feld({ vorschau });
			const gezeigt = () => screen.queryByTestId('vorschau')?.textContent ?? null;
			await tippe(eingabe, 's');
			await fireEvent.pointerEnter(screen.getByRole('option', { name: /Sdk 2/ }));
			await vi.advanceTimersByTimeAsync(399);
			expect(gezeigt(), 'vor der Wartezeit').toBeNull();
			await vi.advanceTimersByTimeAsync(1);
			expect(gezeigt()).toBe('Sdk 2');
			await fireEvent.keyDown(eingabe, { key: 'ArrowDown' });
			expect(gezeigt(), 'der alte Eintrag verschwindet sofort').toBeNull();
			await vi.advanceTimersByTimeAsync(400);
			expect(gezeigt()).toBe('Wsd');
			await fireEvent.keyDown(eingabe, { key: 'Escape' });
			expect(gezeigt(), 'mit der Liste geht die Vorschau').toBeNull();
		} finally {
			vi.useRealTimers();
		}
	});
});
