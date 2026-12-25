import { describe, it, expect, vi, afterEach } from 'vitest';
import { fireEvent, render, waitFor, within } from '@testing-library/svelte';
import FehlbestandBericht from './FehlbestandBericht.svelte';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { druckeListe } from '../../utils/listenDruck.js';

const PROPS = {
	etikett: 'Lehrbuchsammlung',
	onSchliessen: () => {},
	onGefunden: async () => {},
	onEndgueltigLoeschen: async () => ''
};
const OFFEN = {
	exemplar_id: 'e-1',
	barcode_id: '10004200',
	signatur: 'Ma 7.1',
	titel: 'Elemente der Mathematik 7',
	autor: 'Griesel, Heinz'
};
const GEFUNDEN = {
	exemplar_id: 'e-2',
	barcode_id: '10004201',
	signatur: 'Bel SCH',
	titel: 'Der Vorleser',
	autor: 'Schlink, Bernhard',
	gefunden_am: '2026-10-05T09:00:00+02:00'
};
// Ohne exemplar_id: Das Exemplar ist schon endgültig gelöscht, zu suchen gibt es nichts mehr.
const GELOESCHT = { barcode_id: '10004202', signatur: 'Ek 0.1', titel: 'Diercke Weltatlas' };

vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn(async () => true)
}));

afterEach(() => {
	vi.restoreAllMocks();
});

describe('FehlbestandBericht', () => {
	it('druckt mit „Liste drucken" die Exemplare, die noch fehlen', async () => {
		const bericht = render(FehlbestandBericht, {
			...PROPS,
			eintraege: [OFFEN, GEFUNDEN, GELOESCHT]
		});

		await fireEvent.click(bericht.getByRole('button', { name: 'Liste drucken' }));

		// Gefundenes und endgültig Gelöschtes steht nur als Zahl auf dem Blatt.
		expect(druckeListe).toHaveBeenCalledWith(
			expect.objectContaining({
				titel: 'Fehlbestand',
				nebenzeile: expect.stringMatching(
					/^Lehrbuchsammlung · als Verlust gebucht: 3 · bereits geklärt: 2 · noch offen: 1/
				),
				zeilen: [{ zellen: ['Ma 7.1', OFFEN.titel, OFFEN.autor, '10004200'] }]
			})
		);
	});

	// Der Kopf sagt in einem Satz, was gebucht und was davon geklärt ist; die Reihenfolge der Liste
	// erklärt die Hilfe.
	it('nennt unter der Überschrift Verluste und Geklärte in einem Satz', () => {
		const satz = (/** @type {object[]} */ eintraege) =>
			render(FehlbestandBericht, { ...PROPS, eintraege })
				.getAllByRole('heading', { name: /Fehlbestand/ })
				.at(-1)
				?.nextElementSibling?.textContent?.replace(/\s+/g, ' ')
				.trim();

		expect(satz([OFFEN, GEFUNDEN, GELOESCHT])).toBe(
			'3 Exemplare wurden als Verlust gebucht, 2 davon bereits geklärt'
		);
		expect(satz([OFFEN])).toBe('1 Exemplar wurde als Verlust gebucht');
	});

	it('sperrt „Liste drucken", wenn nichts mehr zu suchen ist', () => {
		const bericht = render(FehlbestandBericht, { ...PROPS, eintraege: [GEFUNDEN, GELOESCHT] });
		expect(bericht.getByRole('button', { name: 'Liste drucken' })).toHaveProperty('disabled', true);
	});

	// Scheitert das Verbuchen, meldet useFehlbestand es und lässt den Eintrag offen. Der Haken des
	// Klicks darf dann nicht stehen bleiben: Er zeigte ein Buch als gefunden, das weiter fehlt.
	it('nimmt den Haken zurück, wenn der Fund nicht verbucht wurde', async () => {
		/** @type {() => void} */
		let antworte = () => {};
		const onGefunden = vi.fn(() => new Promise((fertig) => (antworte = () => fertig([]))));
		const bericht = render(FehlbestandBericht, { ...PROPS, onGefunden, eintraege: [OFFEN] });
		const haken = /** @type {HTMLInputElement} */ (
			bericht.getByRole('checkbox', { name: /als gefunden markieren/ })
		);

		await fireEvent.click(haken);
		expect(onGefunden).toHaveBeenCalledWith('e-1');
		expect(haken.checked).toBe(true);

		antworte();
		await vi.waitFor(() => expect(haken.disabled).toBe(false));
		expect(haken.checked).toBe(false);
	});

	// Jede Zeile hält Haken und Sperre, bis ihre eigene Antwort da ist.
	it('lässt beim zweiten Klick auf eine andere Zeile den Haken der ersten stehen', async () => {
		/** @type {Record<string, () => void>} */
		const antworte = {};
		const onGefunden = vi.fn(
			(/** @type {string} */ id) => new Promise((fertig) => (antworte[id] = () => fertig([])))
		);
		const ZWEITES = { ...OFFEN, exemplar_id: 'e-2', barcode_id: '10004201', titel: 'Fokus Physik' };
		const bericht = render(FehlbestandBericht, {
			...PROPS,
			onGefunden,
			eintraege: [OFFEN, ZWEITES]
		});
		const [erster, zweiter] = /** @type {HTMLInputElement[]} */ (
			bericht.getAllByRole('checkbox', { name: /als gefunden markieren/ })
		);

		await fireEvent.click(erster);
		await fireEvent.click(zweiter);
		expect([erster.checked, erster.disabled, zweiter.checked]).toEqual([true, true, true]);

		antworte['e-1']();
		await vi.waitFor(() => expect(erster.disabled).toBe(false));
		expect([zweiter.checked, zweiter.disabled]).toEqual([true, true]);
	});

	// M3 Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“ Die Rückfrage bleibt stehen.
	it('nennt ein gescheitertes endgültiges Löschen im Dialog „Nicht gelöscht“', async () => {
		bestaetigungStore.antworten(null);
		const onEndgueltigLoeschen = vi.fn(async () => 'Das Exemplar hat eine offene Forderung');
		const k = render(FehlbestandBericht, {
			props: { ...PROPS, eintraege: [OFFEN], onEndgueltigLoeschen }
		});
		await fireEvent.click(k.getByRole('button', { name: '1 endgültig löschen' }));
		const frage = k.getByRole('dialog', { name: 'Endgültig löschen?' });
		await fireEvent.click(within(frage).getByRole('button', { name: '1 endgültig löschen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gelöscht'));
		expect(bestaetigungStore.anfrage?.text).toBe('Das Exemplar hat eine offene Forderung');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(k.getByRole('dialog', { name: 'Endgültig löschen?' })).toBeTruthy();
		expect(onEndgueltigLoeschen).toHaveBeenCalledWith(['e-1']);
		bestaetigungStore.antworten(null);
	});
});

// Vorgabe ist die Reihenfolge des Regals, wie der Server sie schickt; der Pfeil steht an „Signatur“.
// „Gefunden“ zeigt zuerst, was noch fehlt. Der Ausdruck bleibt beim Regal.
describe('FehlbestandBericht: Sortieren', () => {
	it('ordnet nach Titel und Stand und kehrt zum Regal zurück', async () => {
		const seite = render(FehlbestandBericht, { ...PROPS, eintraege: [GEFUNDEN, GELOESCHT, OFFEN] });
		const titel = () =>
			[...seite.container.querySelectorAll('tbody tr')].map(
				(z) => [GEFUNDEN, GELOESCHT, OFFEN].find((e) => z.textContent?.includes(e.titel))?.titel
			);
		/** @param {string} name */
		const klicke = (name) => fireEvent.click(seite.getByRole('button', { name }));
		const regal = ['Der Vorleser', 'Diercke Weltatlas', 'Elemente der Mathematik 7'];

		expect(titel()).toEqual(regal);
		expect(seite.getByRole('columnheader', { name: /Signatur/ }).getAttribute('aria-sort')).toBe(
			'ascending'
		);
		await klicke('Nach Gefunden sortieren');
		expect(titel()).toEqual(['Elemente der Mathematik 7', 'Der Vorleser', 'Diercke Weltatlas']);
		await klicke('Nach Titel sortieren');
		expect(titel()).toEqual(regal);
		await klicke('Nach Titel absteigend sortieren');
		expect(titel()).toEqual([...regal].reverse());
		await klicke('Nach Signatur sortieren');
		expect(titel()).toEqual(regal);
		expect(seite.queryByRole('button', { name: /Nach Barcode/ })).toBeNull();
	});
});
