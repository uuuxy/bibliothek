import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor, within } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn(async () => ({ status: 'success', message: 'ok', ordered_qty: 3 }))
}));

import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { warenkorb } from '../../stores/warenkorb.svelte.js';
import { apiGet, apiPost } from '../../apiFetch.js';
import { formatEuro } from '../../utils/format.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import BestellZusammenfassung from './BestellZusammenfassung.svelte';
import BestaetigungsDialog from '../ui/BestaetigungsDialog.svelte';
import Warenkorb from './Warenkorb.svelte';
import { flushSync } from 'svelte';

const HAUPT = {
	id: 's1',
	name: 'Haupt',
	email: '',
	customerNumber: 'K1',
	ist_hauptlieferant: true
};
const ANDERER = { id: 's2', name: 'Anderer', email: '', customerNumber: 'K2' };
const BUCH = /** @type {any} */ ({
	id: 't1',
	titel: 'Faust',
	isbn: '',
	menge: 2,
	preis: 0,
	preis_vorschlag: 0,
	mittel: 'land'
});

describe('Bestellung: der eine Haken „Barcodes mitschicken“', () => {
	beforeEach(() => {
		bestellStore.suppliers = [HAUPT, ANDERER];
		bestellStore.selectedSupplierId = 's1';
		warenkorb.positionen = [BUCH];
	});
	afterEach(() => {
		warenkorb.positionen = [];
		bestellStore.suppliers = [];
		bestellStore.selectedSupplierId = '';
	});

	const haken = () =>
		/** @type {HTMLInputElement} */ (
			screen.getByRole('checkbox', { name: 'Barcodes mitschicken' })
		);

	it('folgt dem Lieferanten, lässt sich von Hand setzen, und jedes Buch zeigt es', async () => {
		render(BestellZusammenfassung);
		render(Warenkorb);
		expect(haken().checked).toBe(true);
		expect(screen.queryByText('2 Barcodes')).not.toBeNull();

		flushSync(() => (bestellStore.selectedSupplierId = 's2'));
		expect(haken().checked).toBe(false);
		expect(screen.queryByText('2 Barcodes')).toBeNull();

		await fireEvent.click(haken());
		expect(haken().checked).toBe(true);
		expect(bestellStore.attachBarcodes).toBe(true);
		expect(screen.queryByText('2 Barcodes')).not.toBeNull();
	});
});

// Ein gemischter Warenkorb wird je Topf eine Bestellung: Jeder Topf nennt den Satz des Lieferanten
// und die Summe danach, je Zeile gerundet (3 × 24,95 € bei 12 % sind 65,87 €, nicht 3 × 21,96 €); das
// Gesamt zählt diese Summen, und der Händler bekommt je Topf eine Mail.
describe('Bestellung: je Topf der Nachlass des Lieferanten', () => {
	beforeEach(() => {
		bestellStore.suppliers = [
			{ ...HAUPT, nachlass_je_topf: { land: 12, schultraeger: 10, spende: 10 } }
		];
		bestellStore.selectedSupplierId = 's1';
		bestellStore.preiseErfassen = true;
		warenkorb.positionen = [
			{ ...BUCH, menge: 3, preis: 24.95 },
			{ ...BUCH, id: 't2', titel: 'Momo', menge: 2, preis: 14, mittel: 'spende' }
		];
	});
	afterEach(() => {
		warenkorb.positionen = [];
		bestellStore.suppliers = [];
		bestellStore.selectedSupplierId = '';
	});

	it('nennt je Topf Satz und Summe danach, das Gesamt und die zwei Mails', () => {
		render(BestellZusammenfassung);
		render(Warenkorb);

		expect(screen.getByText('3 Exemplare · abzüglich 12 % Nachlass · 65,87 €')).toBeTruthy();
		expect(screen.getByText('2 Exemplare · abzüglich 10 % Nachlass · 25,20 €')).toBeTruthy();
		expect(screen.getByText('3 Exemplare · abzüglich 12 % Nachlass')).toBeTruthy();
		expect(screen.getByText('65,87 €')).toBeTruthy();
		expect(screen.getByText('25,20 €')).toBeTruthy();
		expect(screen.getByText('91,07 €')).toBeTruthy();
		expect(screen.getByText('Haupt bekommt zwei Mails, je Topf eine')).toBeTruthy();
	});
});

// Die Rückfrage lässt sich abschalten; der Hinweis steht deshalb auch unter dem Gesamt.
describe('Bestellung: Titel ohne Preis', () => {
	beforeEach(() => {
		bestellStore.suppliers = [HAUPT];
		bestellStore.selectedSupplierId = 's1';
		warenkorb.positionen = [
			{ ...BUCH, preis: 24.95 },
			{ ...BUCH, id: 't2', titel: 'Momo' }
		];
	});
	afterEach(() => {
		warenkorb.positionen = [];
		bestellStore.suppliers = [];
		bestellStore.selectedSupplierId = '';
		bestellStore.preiseErfassen = true;
	});

	it.each([
		[true, 1],
		[false, 0]
	])('Preise erfassen: %s', (erfassen, zeilen) => {
		bestellStore.preiseErfassen = erfassen;
		render(BestellZusammenfassung);
		expect(screen.queryAllByText('1 Titel ohne Preis')).toHaveLength(zeilen);
	});
});

// Die Mail an den Händler lässt sich nicht zurückholen: Erst fragt ein Fenster mit Lieferant,
// Exemplaren, Summe und der Adresse, an die die Mail geht. „Abbrechen“ schickt nichts, und hat ein
// anderer Rechner den geteilten Warenkorb geändert, solange das Fenster offen war, auch nicht.
describe('Bestellung auslösen: erst die Rückfrage', () => {
	/** @type {any[]} */
	let beimServer = [];
	beforeEach(() => {
		bestellStore.suppliers = [
			{
				...HAUPT,
				email: 'bestellung@haupt.example',
				nachlass_je_topf: { land: 12, schultraeger: 10, spende: 10 }
			}
		];
		bestellStore.selectedSupplierId = 's1';
		bestellStore.preiseErfassen = true;
		warenkorb.positionen = [{ ...BUCH, menge: 3, preis: 24.95 }];
		vi.mocked(apiPost).mockClear();
		// Der Server führt dieselben Lieferanten, bis ein Test sie dort ändert.
		beimServer = bestellStore.suppliers.map((l) => ({ ...l }));
		vi.mocked(apiGet).mockImplementation(async (url) =>
			url === '/api/lieferanten' ? beimServer : []
		);
	});
	afterEach(() => {
		vi.mocked(apiGet).mockImplementation(async () => []);
		warenkorb.positionen = [];
		bestellStore.suppliers = [];
		bestellStore.selectedSupplierId = '';
		bestellStore.rueckfrage = true;
	});

	const gesendet = () => vi.mocked(apiPost).mock.calls.some(([url]) => url === '/api/bestellungen');
	/** Die Zeilen des Fensters als [Bezeichnung, Wert]. @param {HTMLElement} dialog */
	const zeilen = (dialog) =>
		[...dialog.querySelectorAll('dt')].map((dt) => [
			dt.textContent,
			dt.nextElementSibling?.textContent
		]);
	async function oeffne() {
		render(BestellZusammenfassung);
		render(BestaetigungsDialog);
		await fireEvent.click(screen.getByRole('button', { name: /Bestellung(?:en)? auslösen/ }));
		return screen.findByRole('dialog');
	}

	it('nennt in Zeilen Adresse, Topf, Exemplare und Summe; „Abbrechen“ schickt nichts', async () => {
		const dialog = await oeffne();
		expect(within(dialog).getByRole('heading').textContent).toBe('Bestellung an Haupt senden?');
		expect(zeilen(dialog)).toEqual([
			['An', 'bestellung@haupt.example'],
			['Topf', 'Lernmittelfreiheit'],
			['Umfang', '3 Exemplare'],
			['Summe', formatEuro(65.87)]
		]);
		const abbrechen = within(dialog).getByRole('button', { name: 'Abbrechen' });
		await waitFor(() => expect(document.activeElement).toBe(abbrechen));

		await fireEvent.click(abbrechen);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(gesendet()).toBe(false);
	});

	it('„Bestellung senden“ schickt sie an den gewählten Lieferanten', async () => {
		const dialog = await oeffne();
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Bestellung senden' }));
		await waitFor(() => expect(gesendet()).toBe(true));
		expect(apiPost).toHaveBeenCalledWith(
			'/api/bestellungen',
			expect.objectContaining({ supplier_id: 's1', mittel: 'land' }),
			expect.anything()
		);
	});

	it('geht nicht hinaus, wenn sich der Warenkorb geändert hat, während das Fenster offen war', async () => {
		const toast = vi.spyOn(snackbars, 'addToast');
		const dialog = await oeffne();
		flushSync(() => (warenkorb.positionen = [{ ...BUCH, menge: 4, preis: 24.95 }]));

		await fireEvent.click(within(dialog).getByRole('button', { name: 'Bestellung senden' }));
		await waitFor(() =>
			expect(toast).toHaveBeenCalledWith(
				'Nicht gesendet, der Warenkorb hat sich inzwischen geändert',
				'warning'
			)
		);
		expect(gesendet()).toBe(false);
		toast.mockRestore();
	});

	// Ohne Preise bleiben dabei Exemplare und Zahl der Mails gleich; den getauschten Titel nennt das
	// Fenster auch mit Preisen nicht.
	it.each([
		['den Topf wechselt', { mittel: 'schultraeger' }],
		['ein Buch gegen ein anderes tauscht', { id: 't2', titel: 'Momo' }]
	])('geht nicht hinaus, wenn ein anderer Rechner %s', async (_, aenderung) => {
		bestellStore.preiseErfassen = false;
		const toast = vi.spyOn(snackbars, 'addToast');
		const dialog = await oeffne();
		flushSync(() => (warenkorb.positionen = [{ ...BUCH, menge: 3, ...aenderung }]));

		await fireEvent.click(within(dialog).getByRole('button', { name: 'Bestellung senden' }));
		await waitFor(() =>
			expect(toast).toHaveBeenCalledWith(
				'Nicht gesendet, der Warenkorb hat sich inzwischen geändert',
				'warning'
			)
		);
		expect(gesendet()).toBe(false);
		toast.mockRestore();
	});

	// Die Lieferanten lädt die Seite beim Öffnen. Ändert ein anderer Platz danach die Adresse, nennt
	// das Fenster die alte, und der Server schickte an die neue. Am Hauptlieferanten hängt der Haken
	// „Barcodes mitschicken“.
	it.each([
		['die Adresse ändert', () => [{ ...beimServer[0], email: 'neu@haupt.example' }]],
		['den Lieferanten löscht', () => [ANDERER]],
		['den Hauptlieferanten abwählt', () => [{ ...beimServer[0], ist_hauptlieferant: false }]]
	])('geht nicht hinaus, wenn ein anderer Rechner %s', async (_, danach) => {
		const toast = vi.spyOn(snackbars, 'addToast');
		const dialog = await oeffne();
		beimServer = danach();

		await fireEvent.click(within(dialog).getByRole('button', { name: 'Bestellung senden' }));
		await waitFor(() =>
			expect(toast).toHaveBeenCalledWith(
				'Nicht gesendet, der Lieferant hat sich inzwischen geändert',
				'warning'
			)
		);
		expect(gesendet()).toBe(false);
		toast.mockRestore();
	});

	// Ein Signal lädt den Warenkorb neu, auch wenn sich an der Bestellung nichts geändert hat.
	it('geht hinaus, wenn der Warenkorb nur neu geladen wurde', async () => {
		const dialog = await oeffne();
		flushSync(
			() => (warenkorb.positionen = [{ ...BUCH, menge: 3, preis: 24.95, verlag: 'Neu geladen' }])
		);

		await fireEvent.click(within(dialog).getByRole('button', { name: 'Bestellung senden' }));
		await waitFor(() => expect(gesendet()).toBe(true));
	});

	it('sagt es auch, wenn ein anderer Rechner inzwischen alles bestellt hat', async () => {
		const toast = vi.spyOn(snackbars, 'addToast');
		const dialog = await oeffne();
		const senden = within(dialog).getByRole('button', { name: 'Bestellung senden' });
		flushSync(() => (warenkorb.positionen = []));

		await fireEvent.click(senden);
		await waitFor(() =>
			expect(toast).toHaveBeenCalledWith(
				'Nicht gesendet, der Warenkorb hat sich inzwischen geändert',
				'warning'
			)
		);
		expect(gesendet()).toBe(false);
		toast.mockRestore();
	});

	it('nennt bei zwei Töpfen die zwei Mails und je Topf Exemplare und Summe', async () => {
		warenkorb.positionen = [
			{ ...BUCH, menge: 3, preis: 24.95 },
			{ ...BUCH, id: 't2', titel: 'Momo', menge: 2, preis: 14, mittel: 'spende' }
		];
		const dialog = await oeffne();
		expect(within(dialog).getByRole('heading').textContent).toBe('Bestellungen an Haupt senden?');
		expect(within(dialog).getByText('Zwei Mails, je Topf eine')).toBeTruthy();
		expect(zeilen(dialog)).toEqual([
			['An', 'bestellung@haupt.example'],
			['Lernmittelfreiheit', `3 Exemplare · ${formatEuro(65.87)}`],
			['Spende', `2 Exemplare · ${formatEuro(25.2)}`]
		]);
		expect(within(dialog).getByRole('button', { name: 'Bestellungen senden' })).toBeTruthy();
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Abbrechen' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});

	// Einstellungen › Bestellwesen, „Vor dem Senden fragen“: Die Bestellseite liest den Schalter aus
	// ihrer Konfiguration, ohne Eintrag fragt sie.
	it('ohne Rückfrage aus den Einstellungen sendet der Knopf sofort', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce({ bestellrueckfrage_aktiv: false });
		expect(await bestellStore.loadKonfiguration()).toBe(true);
		expect(bestellStore.rueckfrage).toBe(false);
		render(BestellZusammenfassung);
		render(BestaetigungsDialog);
		await fireEvent.click(screen.getByRole('button', { name: /Bestellung auslösen/ }));
		await waitFor(() => expect(gesendet()).toBe(true));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('fragt, wenn der Schalter zuletzt aus war und der nächste Abruf scheitert', async () => {
		bestellStore.rueckfrage = false;
		vi.mocked(apiGet).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		expect(await bestellStore.loadKonfiguration()).toBe(false);
		expect(bestellStore.rueckfrage).toBe(true);
	});

	it('fragt, wenn die Konfiguration den Schalter nicht nennt', async () => {
		bestellStore.rueckfrage = false;
		vi.mocked(apiGet).mockResolvedValueOnce({});
		expect(await bestellStore.loadKonfiguration()).toBe(true);
		expect(bestellStore.rueckfrage).toBe(true);
	});
});
