import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

const leitung = vi.hoisted(() => ({
	/** @type {Map<string, Set<() => void>>} */
	hoerer: new Map(),
	/** @param {string} name */
	sende(name) {
		for (const holeNeu of this.hoerer.get(name) ?? []) holeNeu();
	}
}));
vi.mock('../../liveEvents.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => void} */ holeNeu) => {
		if (!leitung.hoerer.has(name)) leitung.hoerer.set(name, new Set());
		leitung.hoerer.get(name)?.add(holeNeu);
		return () => leitung.hoerer.get(name)?.delete(holeNeu);
	}
}));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(),
	apiPut: vi.fn()
}));

import { apiGet, apiPut } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import BestellDetail from './BestellDetail.svelte';

const holen = vi.mocked(apiGet);
const WARTET = {
	id: 'b1',
	lieferant_name: 'Musterbuch',
	lieferant_email: 'musterbuch@example.invalid',
	bestelldatum: '2026-10-01T08:00:00Z',
	mittel: 'land',
	anzahl_exemplare: 2,
	gesamtbetrag: 0,
	mit_bestaetigung: true,
	link_aktiv: true,
	link_gueltig_bis: '2026-10-22T21:59:59Z',
	positionen: [],
	exemplare: []
};
const BESTAETIGT = {
	...WARTET,
	bestaetigt_am: '2026-10-12T10:00:00Z',
	bestaetigt_durch: 'lieferant'
};
const QUITTUNG = 'Der Lieferant hat die Bestellung bestätigt';

async function geoeffnet() {
	const screen = render(BestellDetail, { bestellungId: 'b1', onBack: vi.fn() });
	await screen.findByText('Warten auf den Händler');
	return screen;
}

// Link erzeugen und Nachtragen verlangen am Server create_orders; wer nur ansehen darf, sieht den Stand.
describe('BestellDetail: die Knöpfe der Bestätigung', () => {
	const KNOEPFE = ['Neuen Link erzeugen', 'Kleine Etiketten', 'Große Etiketten'];
	it.each([
		['mit dem Recht zu bestellen stehen sie da', ['view_orders', 'create_orders'], KNOEPFE],
		['ohne es fehlen sie', ['view_orders'], []]
	])('%s', async (_name, permissions, erwartet) => {
		holen.mockResolvedValue(WARTET);
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		const screen = await geoeffnet();
		expect(
			screen.getByText(/Der Bestätigungs-Link gilt bis zum 22\.10\.2026\. Sobald/)
		).toBeTruthy();
		expect(KNOEPFE.filter((name) => screen.queryByRole('button', { name }))).toEqual(erwartet);
		expect(!!screen.queryByText(/Hier nachtragen/)).toBe(erwartet.length > 0);
	});
});

// Die geöffnete Bestellung holt ihren Stand neu, wenn ein Händler bestätigt. Dabei steht vielleicht
// gerade ein Link da, der nur einmal zu sehen ist, oder ein getippter Grund: Beides überlebt das.
describe('BestellDetail: der Stand kommt, während die Bestellung offen ist', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		leitung.hoerer.clear();
		holen.mockResolvedValue(WARTET);
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	});

	it('wechselt zur Quittung, ohne die Ansicht neu aufzubauen', async () => {
		const screen = await geoeffnet();

		holen.mockResolvedValue(BESTAETIGT);
		leitung.sende('bestellstand');

		expect(screen.queryByRole('progressbar')).toBeNull();
		expect(await screen.findByText(QUITTUNG)).toBeTruthy();
		expect(screen.queryByText('Warten auf den Händler')).toBeNull();
	});

	it('ein eben erzeugter Link bleibt stehen', async () => {
		vi.mocked(apiPut).mockResolvedValue({ link: 'https://schule.example/bestellung/neu' });
		const screen = await geoeffnet();
		await fireEvent.click(screen.getByRole('button', { name: 'Neuen Link erzeugen' }));
		const feld = /** @type {HTMLInputElement} */ (
			await screen.findByLabelText('Bestätigungs-Link')
		);
		const anfragen = holen.mock.calls.length;

		// Eine andere Bestellung ist bestätigt worden; diese hier wartet weiter.
		leitung.sende('bestellstand');

		await waitFor(() => expect(holen.mock.calls).toHaveLength(anfragen + 1));
		await Promise.resolve();
		expect(/** @type {HTMLInputElement} */ (screen.getByLabelText('Bestätigungs-Link')).value).toBe(
			'https://schule.example/bestellung/neu'
		);
		expect(screen.getByLabelText('Bestätigungs-Link')).toBe(feld);
	});

	it('der getippte Grund im Dialog „Topf ändern" bleibt', async () => {
		const screen = await geoeffnet();
		await fireEvent.click(screen.getByRole('button', { name: 'Topf ändern' }));
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Grund der Korrektur/));
		await fireEvent.input(grund, { target: { value: 'falsch gekennzeichnet' } });
		const anfragen = holen.mock.calls.length;

		holen.mockResolvedValue(BESTAETIGT);
		leitung.sende('bestellstand');

		expect(await screen.findByText(QUITTUNG)).toBeTruthy();
		expect(holen.mock.calls).toHaveLength(anfragen + 1);
		expect(grund.value).toBe('falsch gekennzeichnet');
	});

	// Kommt beim Nachladen ein anderer Topf, weil ein anderer Platz ihn geändert hat, liefe eine
	// Vorbelegung, die den Topf mitliest, noch einmal und nähme den getippten Grund mit.
	it('der getippte Grund bleibt auch, wenn das Nachladen einen anderen Topf bringt', async () => {
		const screen = await geoeffnet();
		await fireEvent.click(screen.getByRole('button', { name: 'Topf ändern' }));
		const grund = /** @type {HTMLInputElement} */ (screen.getByLabelText(/Grund der Korrektur/));
		await fireEvent.input(grund, { target: { value: 'falsch gekennzeichnet' } });

		holen.mockResolvedValue({ ...BESTAETIGT, mittel: 'schultraeger' });
		leitung.sende('bestellstand');

		expect(await screen.findByText(QUITTUNG)).toBeTruthy();
		expect(grund.value).toBe('falsch gekennzeichnet');
	});

	// Ein Signal und das Laden nach einer eigenen Aktion können sich überholen.
	it('eine ältere Antwort überschreibt die neuere nicht', async () => {
		const screen = await geoeffnet();

		/** @type {(wert: any) => void} */
		let aeltereAntwort = () => {};
		holen.mockReturnValueOnce(new Promise((fertig) => (aeltereAntwort = fertig)));
		leitung.sende('bestellstand');
		holen.mockResolvedValueOnce(BESTAETIGT);
		leitung.sende('bestellstand');
		await screen.findByText(QUITTUNG);

		aeltereAntwort(WARTET);
		await new Promise((fertig) => setTimeout(fertig));

		expect(screen.getByText(QUITTUNG)).toBeTruthy();
	});

	// Kommt das Signal, während die Bestellung noch zum ersten Mal lädt, zählt nur die jüngere Anfrage:
	// Die ältere darf weder den Ladezustand beenden noch mit ihrem Fehler den Inhalt verdecken.
	it('beim ersten Laden entscheidet die jüngere Anfrage', async () => {
		/** @type {(grund: Error) => void} */
		let aeltereScheitert = () => {};
		/** @type {(wert: any) => void} */
		let juengereAntwort = () => {};
		holen.mockReturnValueOnce(new Promise((_, nein) => (aeltereScheitert = nein)));
		holen.mockReturnValueOnce(new Promise((fertig) => (juengereAntwort = fertig)));
		const screen = render(BestellDetail, { bestellungId: 'b1', onBack: vi.fn() });
		leitung.sende('bestellstand');

		aeltereScheitert(new Error('Server nicht erreichbar'));
		await new Promise((fertig) => setTimeout(fertig));
		expect(screen.getByRole('progressbar')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();

		juengereAntwort(WARTET);
		expect(await screen.findByText('Warten auf den Händler')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('scheitert das Auffrischen, bleibt die Ansicht stehen', async () => {
		const screen = await geoeffnet();

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		leitung.sende('bestellstand');
		await new Promise((fertig) => setTimeout(fertig));

		expect(screen.getByText('Warten auf den Händler')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});

	// Der Kasten verschwindet samt dem Knopf, auf dem der Fokus steht. M3, Flow: „Focus is particularly
	// important when an element is activated by the user or the user changes context."
	it('bestätigt der Händler, rückt der Fokus aus dem Kasten auf die Quittung', async () => {
		const screen = await geoeffnet();
		screen.getByRole('button', { name: 'Kleine Etiketten' }).focus();

		holen.mockResolvedValue(BESTAETIGT);
		leitung.sende('bestellstand');

		const quittung = await screen.findByText(QUITTUNG);
		const region = quittung.closest('[role="status"]');
		await waitFor(() => expect(region?.contains(document.activeElement)).toBe(true));
	});

	// Der eigene Nachtrag sperrt den Knopf, und die Browser nehmen ihm dabei den Fokus (jsdom nicht).
	it('nach dem eigenen Nachtrag steht der Fokus auf der Quittung', async () => {
		const screen = await geoeffnet();
		screen.getByRole('button', { name: 'Kleine Etiketten' }).focus();
		vi.mocked(apiPut).mockImplementation(async () => {
			/** @type {HTMLElement} */ (document.activeElement).blur();
			holen.mockResolvedValue({ ...BESTAETIGT, bestaetigt_durch: 'bibliothek' });
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Kleine Etiketten' }));

		const quittung = await screen.findByText('Bestätigung in der Bibliothek nachgetragen');
		const region = quittung.closest('[role="status"]');
		await waitFor(() => expect(region?.contains(document.activeElement)).toBe(true));
	});

	// Kommt das Signal der Leitung, während die Bestellung nach dem Nachtrag neu lädt, gilt die jüngere
	// Anfrage, und die eigene kommt ohne die Quittung zurück. Der Fokus wartet auf die jüngere.
	it('überholt das Signal das Laden nach dem Nachtrag, steht der Fokus auf der Quittung', async () => {
		const nachgetragen = { ...BESTAETIGT, bestaetigt_durch: 'bibliothek' };
		const screen = await geoeffnet();
		screen.getByRole('button', { name: 'Kleine Etiketten' }).focus();
		/** @type {(wert: any) => void} */
		let eigeneAntwort = () => {};
		/** @type {(wert: any) => void} */
		let antwortAufsSignal = () => {};
		holen.mockReturnValueOnce(new Promise((fertig) => (eigeneAntwort = fertig)));
		holen.mockReturnValueOnce(new Promise((fertig) => (antwortAufsSignal = fertig)));
		vi.mocked(apiPut).mockImplementation(async () => {
			/** @type {HTMLElement} */ (document.activeElement).blur();
		});
		const anfragen = holen.mock.calls.length;

		await fireEvent.click(screen.getByRole('button', { name: 'Kleine Etiketten' }));
		await waitFor(() => expect(holen.mock.calls).toHaveLength(anfragen + 1));
		leitung.sende('bestellstand');
		eigeneAntwort(nachgetragen);
		await new Promise((fertig) => setTimeout(fertig));
		antwortAufsSignal(nachgetragen);

		const quittung = await screen.findByText('Bestätigung in der Bibliothek nachgetragen');
		const region = quittung.closest('[role="status"]');
		await waitFor(() => expect(region?.contains(document.activeElement)).toBe(true));
	});

	it('steht der Fokus woanders, bleibt er dort', async () => {
		const screen = await geoeffnet();
		const zurueck = screen.getByRole('button', { name: 'Zurück zur Bestellhistorie' });
		zurueck.focus();

		holen.mockResolvedValue(BESTAETIGT);
		leitung.sende('bestellstand');
		await screen.findByText(QUITTUNG);

		expect(document.activeElement).toBe(zurueck);
	});

	// Der Block zur gescheiterten Mail verschwindet, wenn der Händler bestätigt, und ohne ihn hat der
	// Fokus keinen Nachfolger: Er rückt auf den Anfang des Inhalts statt vor die Navigation.
	it('verschwindet der Block zur gescheiterten Mail, rückt der Fokus auf den Inhalt', async () => {
		const anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
		try {
			holen.mockResolvedValue({ ...WARTET, mail_gescheitert_am: '2026-10-12T10:00:00Z' });
			const screen = await geoeffnet();
			screen.getByRole('button', { name: 'Erneut senden' }).focus();

			holen.mockResolvedValue(WARTET);
			leitung.sende('bestellstand');

			await waitFor(() =>
				expect(screen.queryByRole('button', { name: 'Erneut senden' })).toBeNull()
			);
			await waitFor(() => expect(document.activeElement).toBe(anfang));
		} finally {
			anfang.remove();
		}
	});

	// Danach holt die Leitung nach (liveEvents.js); die Ansicht sagt ihr, ob die Antwort kam.
	it('meldet der Leitung, ob die Antwort kam', async () => {
		await geoeffnet();
		const holeNeu = () => [...(leitung.hoerer.get('bestellstand') ?? [])][0]();

		expect(await holeNeu()).toBe(true);

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		expect(await holeNeu()).toBe(false);
	});

	it('hört nach dem Schließen nicht mehr zu', async () => {
		const screen = await geoeffnet();
		expect(leitung.hoerer.get('bestellstand')?.size).toBe(1);

		screen.unmount();

		expect(leitung.hoerer.get('bestellstand')?.size).toBe(0);
	});
});

// Beide Knöpfe führen auf eine andere Seite. Ohne deren Recht sprang der Klick zur Theke.
describe('BestellDetail: ein Sprung steht nur mit dem Recht der Seite da', () => {
	it.each([
		[['view_orders'], []],
		[['view_orders', 'edit_copies'], ['1 Etikett für Titel A nachdrucken']],
		[['view_orders', 'view_books'], ['Buchakte von Titel A öffnen']]
	])('mit %j', async (permissions, erwartet) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		holen.mockResolvedValue({
			...WARTET,
			positionen: [
				{
					id: 'p1',
					titel_id: 't1',
					titel_name: 'Titel A',
					menge: 1,
					einzelpreis: 0,
					gesamtpreis: 0,
					etiketten_offen: 1
				}
			]
		});
		const screen = await geoeffnet();

		expect(screen.getByText('Titel A')).toBeTruthy();
		const alle = ['1 Etikett für Titel A nachdrucken', 'Buchakte von Titel A öffnen'];
		expect(alle.filter((name) => screen.queryByRole('button', { name }))).toEqual(erwartet);
	});
});
