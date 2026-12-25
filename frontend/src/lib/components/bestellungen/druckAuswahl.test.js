import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';
import KlassensatzReservierungen from './KlassensatzReservierungen.svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { druckeZettel } from '../../utils/listenDruck.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	FRIST_MAILVERSAND_MS: 1000,
	leseApiFehler: vi.fn()
}));
// Die Leiste meldet sich bei den Meldungen an, damit sie ihr ausweichen (ui/AuswahlLeiste).
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn(), ausweichen: new Map() }
}));
vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn(async () => true),
	druckeZettel: vi.fn(async () => true)
}));

// Markierte Einträge druckt die Leiste als Zettel, je Eintrag ein Blatt für den zurückgelegten
// Stapel. Die ganze Liste druckt weiter „Liste drucken".

const RESERVIERUNGEN = [
	{ id: 'r1', titel_name: 'Natura 7', klasse: '07A', anzahl: 25, verfuegbar: 30, erledigt: false },
	{
		id: 'r2',
		titel_name: 'Fokus Physik 8',
		klasse: '08B',
		anzahl: 28,
		verfuegbar: 28,
		erledigt: false
	}
];
const MELDUNGEN = [
	{ id: 'a1', art: 'meldung', titel_text: 'Atlas', klasse: '05C', von: 'Frau Muster' },
	{ id: 'a2', art: 'wunsch', titel_text: 'Duden', klasse: '', von: 'Herr Beispiel' }
];

/** @param {any} Liste @param {any[]} eintraege */
function zeige(Liste, eintraege) {
	vi.mocked(apiFetch).mockResolvedValue(
		/** @type {any} */ ({ ok: true, status: 200, json: async () => eintraege })
	);
	return render(Liste);
}

/** Die zuletzt gedruckten Zettel. */
const gedruckt = () => vi.mocked(druckeZettel).mock.lastCall?.[0];

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockReset();
	vi.mocked(druckeZettel).mockClear();
});

describe('Klassensatz-Reservierungen: Zettel für markierte', () => {
	it('zeigt die Leiste erst, wenn eine Reservierung markiert ist', async () => {
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		expect(screen.queryByRole('button', { name: 'Zettel drucken' })).toBeNull();

		await fireEvent.click(
			screen.getByRole('checkbox', { name: 'Natura 7 für Klasse 07A auswählen' })
		);

		// M3 Lists: „The selected state applies to the entire list item."
		const kaestchen = screen.getByRole('checkbox', { name: 'Natura 7 für Klasse 07A auswählen' });
		expect(kaestchen.closest('li')?.className).toContain('bg-secondary-container');
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Zettel drucken' })).toBeTruthy();
	});

	it('druckt nur die markierten, je eins ein Blatt, und hebt die Markierung danach auf', async () => {
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		await fireEvent.click(
			screen.getByRole('checkbox', { name: 'Fokus Physik 8 für Klasse 08B auswählen' })
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		expect(gedruckt()).toEqual([
			{ fuer: 'Klasse 08B', titel: 'Fokus Physik 8', zeilen: ['28 Exemplare', '', ''] }
		]);
		await waitFor(() =>
			expect(screen.queryByRole('button', { name: 'Zettel drucken' })).toBeNull()
		);
	});

	it('lässt die Markierung stehen, wenn kein Blatt kommt', async () => {
		vi.mocked(druckeZettel).mockResolvedValueOnce(false);
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		await fireEvent.click(
			screen.getByRole('checkbox', { name: 'Natura 7 für Klasse 07A auswählen' })
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		await tick();
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
	});

	// Der Server braucht einen Moment; was währenddessen dazukommt, ist noch nicht gedruckt.
	it('hebt nur die Markierung der gedruckten auf', async () => {
		/** @type {(offen: boolean) => void} */
		let antworte = () => {};
		vi.mocked(druckeZettel).mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		const kaestchen = (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (screen.getByRole('checkbox', { name }));
		await fireEvent.click(kaestchen('Natura 7 für Klasse 07A auswählen'));
		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));
		await fireEvent.click(kaestchen('Fokus Physik 8 für Klasse 08B auswählen'));

		antworte(true);
		await waitFor(() => expect(kaestchen('Natura 7 für Klasse 07A auswählen').checked).toBe(false));
		expect(kaestchen('Fokus Physik 8 für Klasse 08B auswählen').checked).toBe(true);
	});
});

describe('Meldungen: Zettel für markierte', () => {
	it('druckt die markierten, oben die Klasse oder, ohne Klasse, wer gemeldet hat', async () => {
		const screen = zeige(AnliegenListe, MELDUNGEN);
		await screen.findByText('Atlas');
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Atlas für Klasse 05C auswählen' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Duden auswählen' }));

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		expect(gedruckt()?.map((z) => z.fuer)).toEqual(['Klasse 05C', 'Herr Beispiel']);
	});
});

// Mit einer Auswahl steht nur ein Druckknopf da, wie in Gmail und im Mahnwesen. „Liste drucken"
// behält seinen Platz (invisible), damit die Liste beim ersten Haken nicht springt.
describe('„Liste drucken" weicht der Auswahl', () => {
	it.each([
		[
			'Klassensatz-Reservierungen',
			KlassensatzReservierungen,
			RESERVIERUNGEN,
			'Natura 7',
			'Natura 7 für Klasse 07A auswählen'
		],
		['Meldungen', AnliegenListe, MELDUNGEN, 'Atlas', 'Atlas für Klasse 05C auswählen']
	])('%s: nur ohne Auswahl sichtbar', async (_, Liste, eintraege, titel, kaestchen) => {
		const screen = zeige(Liste, eintraege);
		await screen.findByText(titel);
		const liste = screen.getByRole('button', { name: 'Liste drucken' });
		expect(liste.classList.contains('invisible')).toBe(false);

		await fireEvent.click(screen.getByRole('checkbox', { name: kaestchen }));
		expect(liste.classList.contains('invisible')).toBe(true);

		await fireEvent.click(screen.getByRole('button', { name: 'Auswahl aufheben' }));
		expect(liste.classList.contains('invisible')).toBe(false);
	});
});
