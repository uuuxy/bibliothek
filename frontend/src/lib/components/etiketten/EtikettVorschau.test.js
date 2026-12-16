import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { flushSync } from 'svelte';

vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn() }
}));

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// pdf.js zeichnet in jsdom nicht; gemessen wird, welchen Bogen die Vorschau vom Server holt.
vi.mock('./pdfSeite.js', () => ({ ersteSeiteAlsBild: vi.fn() }));

import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { ersteSeiteAlsBild } from './pdfSeite.js';
import { etikettenStore } from '../../stores/etiketten.svelte.js';
import { druckeinstellungen } from '../../stores/etikettenDruckeinstellungen.svelte.js';
import EtikettVorschau from './EtikettVorschau.svelte';

const PDF = new Uint8Array([37, 80, 68, 70]).buffer;

/** Antworten nach Adresse: die Exemplare des Titels und das Druck-PDF. @param {number} anzahl */
function server(anzahl, pdfAntwort = () => ({ ok: true, arrayBuffer: async () => PDF })) {
	vi.mocked(apiFetch).mockImplementation(async (adresse) => {
		if (String(adresse).endsWith('/exemplare')) {
			return /** @type {any} */ ({
				ok: true,
				json: async () =>
					Array.from({ length: anzahl }, (_, i) => ({ barcode_id: `B-${1000 + i}` }))
			});
		}
		return /** @type {any} */ (pdfAntwort());
	});
}

/** Die Rümpfe der Aufträge an /api/print/labels. */
const auftraege = () =>
	vi
		.mocked(apiFetch)
		.mock.calls.filter(([adresse]) => adresse === '/api/print/labels')
		.map(([, optionen]) => JSON.parse(String(optionen?.body)));

/** @param {number} anzahl */
async function waehleTitelMit(anzahl) {
	await etikettenStore.waehleTitel({ id: `t${anzahl}`, titel: 'Titel', autor: 'Autorin' });
	flushSync();
}

beforeEach(() => {
	vi.clearAllMocks();
	vi.mocked(ersteSeiteAlsBild).mockResolvedValue(new Blob(['png']));
	URL.createObjectURL = vi.fn(() => 'blob:vorschau');
	URL.revokeObjectURL = vi.fn();
	stelleEinstellungenZurueck();
});

afterEach(stelleEinstellungenZurueck);

function stelleEinstellungenZurueck() {
	druckeinstellungen.formatId = 'zweckform_l4760';
	druckeinstellungen.aufdruck = 'code39';
	druckeinstellungen.startFeld = 1;
	druckeinstellungen.signaturSchrift = 14;
}

// Die Vorschau ist das Druck-PDF des Servers: derselbe Auftrag wie beim Drucken, nur für den
// ersten Bogen. Eine eigene Zeichnung im Browser fehlten Schulname, Jahr und Vermerk.
describe('Druck-Center: Die Vorschau zeigt das Druck-PDF', () => {
	it('holt den ersten Bogen vom Server und zeigt seine erste Seite', async () => {
		server(2);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(2);

		const blatt = await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		expect(blatt.getAttribute('src')).toBe('blob:vorschau');
		expect(auftraege()).toEqual([
			{
				formatId: 'zweckform_l4760',
				startPosition: 1,
				isQR: false,
				alsSignatur: false,
				mitSignatur: false,
				signaturSchrift: 14,
				// Die Vorschau ist kein Druck: Der Server hält kein nächstes freies Feld fest.
				merken: false,
				items: [
					{ BarcodeID: 'B-1000', Titel: 'Titel', Autor: 'Autorin' },
					{ BarcodeID: 'B-1001', Titel: 'Titel', Autor: 'Autorin' }
				]
			}
		]);
		expect(ersteSeiteAlsBild).toHaveBeenCalledWith(PDF, expect.any(Number));
	});

	it('schickt Format, Code und Startposition mit und nur die Etiketten des ersten Bogens', async () => {
		server(60);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(60);
		druckeinstellungen.formatId = 'standard_52';
		druckeinstellungen.aufdruck = 'qr';
		druckeinstellungen.startFeld = 3;
		flushSync();

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		const auftrag = auftraege().at(-1);
		expect([auftrag.formatId, auftrag.isQR, auftrag.startPosition]).toEqual([
			'standard_52',
			true,
			3
		]);
		// 52 Felder, zwei davon schon abgezogen.
		expect(auftrag.items).toHaveLength(50);
		expect(screen.getByText('Bogen 1 von 2 · 60 Etiketten')).toBeTruthy();
	});

	// Die Vorschau zeigt die Signaturen auf dem gewählten Bogen, wie der Druck sie bringt.
	it('schickt die Signatur für den Buchrücken mit dem gewählten Bogen', async () => {
		server(5);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(5);
		druckeinstellungen.formatId = 'herma_4610';
		druckeinstellungen.aufdruck = 'signatur';
		flushSync();

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		const auftrag = auftraege().at(-1);
		expect([auftrag.formatId, auftrag.alsSignatur, auftrag.isQR]).toEqual([
			'herma_4610',
			true,
			false
		]);
	});

	// Im kombinierten Druck belegt ein Exemplar zwei Felder: Auf den ersten Bogen (40 Felder ab
	// Feld 37) kommen nur noch zwei Exemplare, das zweite Paar reicht auf den zweiten Bogen.
	it('schickt Code und Signatur mit der Schriftgröße und zählt zwei Felder je Exemplar', async () => {
		server(5);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(5);
		druckeinstellungen.formatId = 'herma_4610';
		druckeinstellungen.aufdruck = 'qr+signatur';
		druckeinstellungen.signaturSchrift = 18;
		druckeinstellungen.startFeld = 37;
		flushSync();

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		const auftrag = auftraege().at(-1);
		expect(auftrag).toMatchObject({ isQR: true, alsSignatur: false, mitSignatur: true });
		expect([auftrag.signaturSchrift, auftrag.items.length]).toEqual([18, 2]);
		expect(screen.getByText('Bogen 1 von 2 · 10 Etiketten')).toBeTruthy();
	});

	// Das Eingabefeld nimmt auch eine Zahl hinter dem letzten Feld an. Ohne Grenze blieb der erste
	// Bogen im Browser leer, und der Server setzte die Etiketten an eine andere Stelle.
	it('setzt eine Startposition hinter dem letzten Feld auf das letzte Feld', async () => {
		server(5);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(5);
		druckeinstellungen.startFeld = 30;
		flushSync();

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		const auftrag = auftraege().at(-1);
		expect([auftrag.startPosition, auftrag.items.length]).toEqual([21, 1]);
	});

	it('fragt bei schnellen Änderungen einmal, nach der letzten', async () => {
		server(5);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(5);
		for (const feld of [2, 3, 4]) {
			druckeinstellungen.startFeld = feld;
			flushSync();
		}

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		expect(auftraege().map((a) => a.startPosition)).toEqual([4]);
	});

	it('nennt den Grund einer Ablehnung und bietet keinen neuen Versuch an', async () => {
		const grund = 'Ohne Signatur am Titel gibt es kein Signatur-Etikett: B-1000';
		server(2, () => serverAntwort(400, { error: grund }));
		const screen = render(EtikettVorschau);
		await waehleTitelMit(2);

		expect(await screen.findByText('Vorschau nicht geladen')).toBeTruthy();
		expect(screen.getByText(grund)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Erneut versuchen' })).toBeNull();
	});

	it('bietet nach einer Störung einen neuen Versuch an, ohne Netz wie bei 503', async () => {
		const antworten = [
			() => {
				throw new TypeError('Failed to fetch');
			},
			() => serverAntwort(503, { error: 'Dienst nicht verfügbar' }),
			() => ({ ok: true, arrayBuffer: async () => PDF })
		];
		server(2, () => /** @type {() => any} */ (antworten.shift())());
		const screen = render(EtikettVorschau);
		await waehleTitelMit(2);

		expect(await screen.findByText('Failed to fetch')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByText('Dienst nicht verfügbar')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await screen.findByAltText('Erster Bogen, wie er gedruckt wird')).toBeTruthy();
		expect(auftraege()).toHaveLength(3);
	});

	it('zeigt bei einem einzigen Bogen keine Zeile darunter', async () => {
		server(21);
		const screen = render(EtikettVorschau);
		await waehleTitelMit(21);

		await screen.findByAltText('Erster Bogen, wie er gedruckt wird');
		expect(screen.queryByText(/^Bogen 1 von/)).toBeNull();
	});

	// Die übersprungenen Felder eines angefangenen Bogens sind keine Etiketten.
	it('sagt „Keine Etiketten gewählt“ auch auf einem angefangenen Bogen', async () => {
		server(0);
		druckeinstellungen.startFeld = 8;
		const screen = render(EtikettVorschau);
		await waehleTitelMit(0);

		expect(await screen.findByText('Keine Etiketten gewählt')).toBeTruthy();
		expect(auftraege()).toHaveLength(0);
	});
});
