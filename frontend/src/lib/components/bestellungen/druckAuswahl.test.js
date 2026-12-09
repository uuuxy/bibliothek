import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import KlassensatzReservierungen from './KlassensatzReservierungen.svelte';
import AnliegenListe from './AnliegenListe.svelte';
import { apiFetch } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { FENSTER_BLOCKIERT } from '../../utils/listenDruck.js';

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

function druckfenster() {
	const fenster = {
		document: { open: vi.fn(), write: vi.fn(), close: vi.fn() },
		focus: vi.fn(),
		print: vi.fn()
	};
	vi.spyOn(window, 'open').mockReturnValue(/** @type {any} */ (fenster));
	return fenster;
}

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockReset();
	vi.mocked(snackbars.addToast).mockReset();
});
afterEach(() => {
	vi.restoreAllMocks();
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
		const fenster = druckfenster();
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		await fireEvent.click(
			screen.getByRole('checkbox', { name: 'Fokus Physik 8 für Klasse 08B auswählen' })
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		const html = fenster.document.write.mock.calls[0][0];
		expect(html.match(/<section>/g)).toHaveLength(1);
		expect(html).toContain('<h1>Klasse 08B</h1>');
		expect(html).not.toContain('Natura 7');
		expect(fenster.print).toHaveBeenCalledTimes(1);
		expect(screen.queryByRole('button', { name: 'Zettel drucken' })).toBeNull();
	});

	it('lässt die Markierung stehen, wenn der Browser kein Fenster öffnet', async () => {
		vi.spyOn(window, 'open').mockReturnValue(null);
		const screen = zeige(KlassensatzReservierungen, RESERVIERUNGEN);
		await screen.findByText('Natura 7');
		await fireEvent.click(
			screen.getByRole('checkbox', { name: 'Natura 7 für Klasse 07A auswählen' })
		);

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		expect(snackbars.addToast).toHaveBeenCalledWith(FENSTER_BLOCKIERT, 'warning');
		expect(screen.getByText('1 ausgewählt')).toBeTruthy();
	});
});

describe('Meldungen: Zettel für markierte', () => {
	it('druckt die markierten, oben die Klasse oder, ohne Klasse, wer gemeldet hat', async () => {
		const fenster = druckfenster();
		const screen = zeige(AnliegenListe, MELDUNGEN);
		await screen.findByText('Atlas');
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Atlas für Klasse 05C auswählen' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Duden auswählen' }));

		await fireEvent.click(screen.getByRole('button', { name: 'Zettel drucken' }));

		const html = fenster.document.write.mock.calls[0][0];
		expect(html.match(/<section>/g)).toHaveLength(2);
		expect(html).toContain('<h1>Klasse 05C</h1>');
		expect(html).toContain('<h1>Herr Beispiel</h1>');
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
