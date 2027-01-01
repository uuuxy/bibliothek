import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiClient: { post: vi.fn(), put: vi.fn(), patch: vi.fn() },
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn(async () => ({})),
	apiDelete: vi.fn(async () => ({}))
}));
vi.mock('./snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn() }
}));

import { apiClient, apiDelete, apiGet, apiPost, FRIST_MAILVERSAND_MS } from '../apiFetch.js';
import { bestellStore } from './bestellStore.svelte.js';
import { serverAntwort } from '../serverAntwort.js';
import { warenkorb } from './warenkorb.svelte.js';
import { snackbars } from './snackbars.svelte.js';

const apiPostMock = vi.mocked(apiPost);

function resetStore() {
	warenkorb.verwirf();
	serverKorb = [];
	bestellStore.suppliers = [];
	bestellStore.selectedSupplierId = '';
	// Ersetzt die Wahl aus dem Test davor: Ohne Lieferant gilt sie für keinen.
	bestellStore.attachBarcodes = false;
	bestellStore.searchQuery = '';
	bestellStore.searchResults = [];
	bestellStore.showDropdown = false;
	bestellStore.dnbAusfall = false;
}

/**
 * Die Antwort der Bestellsuche: die Treffer als Rumpf, der Ausfall der DNB als Kopf.
 * @param {any[]} treffer @param {{ dnbAusfall?: boolean, status?: number }} [lage]
 */
function suchAntwort(treffer, { dnbAusfall = false, status = 200 } = {}) {
	return /** @type {any} */ ({
		ok: status < 400,
		status,
		json: async () => treffer,
		text: async () => JSON.stringify({ error: 'Suche gescheitert' }),
		headers: new Headers(dnbAusfall ? { 'X-DNB-Ausfall': '1' } : {})
	});
}

// Seit dem DNB-Preisvorschlag loest addToCart im Hintergrund eine Suche ueber
// /api/bestellungen/suche aus. Die Zusicherungen sprechen deshalb den Bestell-Endpunkt
// ausdruecklich an, statt sich auf die Aufrufreihenfolge zu verlassen — sonst prueft ein
// Test auf "die Bestellung" und meint in Wahrheit die Preisabfrage.

/** @param {any} mock Wurde eine BESTELLUNG abgesetzt? */
function hatBestellungGesendet(mock) {
	return mock.mock.calls.some((/** @type {any[]} */ args) => args[0] === '/api/bestellungen');
}

/** @param {any} mock Das Payload der abgesetzten BESTELLUNG. */
function bestellPayload(mock) {
	return mock.mock.calls.find((/** @type {any[]} */ args) => args[0] === '/api/bestellungen')?.[1];
}

/**
 * Antwort NUR fuer den Bestell-Endpunkt festlegen. mockResolvedValueOnce waere von der
 * Reihenfolge abhaengig — die Preisabfrage im Hintergrund wuerde sie aufbrauchen.
 * @param {any} antwort @param {boolean} [scheitert]
 */
function bestellAntwort(antwort, scheitert = false) {
	apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ rumpf) => {
		if (url !== '/api/bestellungen') return [];
		if (scheitert) throw antwort;
		// Wie der Server: Die Bestellung nimmt ihre Titel aus dem Warenkorb.
		serverKorb = serverKorb.filter(
			(z) => !rumpf.items.some((/** @type {any} */ i) => i.titel_id === z.id)
		);
		return antwort;
	});
}

/** Der Warenkorb, wie ihn der Server führt. @type {any[]} */
let serverKorb = [];

/** Eine Zeile, wie der Server sie schickt. @param {string} id @param {Record<string, any>} [felder] */
function zeile(id, felder = {}) {
	return {
		id,
		titel: id,
		autor: '',
		isbn: '',
		verlag: '',
		cover_url: '',
		menge: 1,
		preis: 0,
		preis_vorschlag: 0,
		ist_lernmittel: false,
		mittel: 'schultraeger',
		...felder
	};
}

/** Füllt den Warenkorb, wie ihn das Fenster vom Server geladen hätte. @param {...any} zeilen */
function imKorb(...zeilen) {
	serverKorb = zeilen.map((z) => ({ ...z }));
	warenkorb.positionen = zeilen;
}

/** Was addToCart an den Warenkorb geschickt hat. */
const zugaenge = () =>
	apiPostMock.mock.calls.filter((c) => c[0] === '/api/warenkorb').map((c) => c[1]);

/** Die Änderungen, die an den Warenkorb gingen. */
const patches = () => vi.mocked(apiClient.patch).mock.calls.map((c) => [c[0], c[1]]);

// Der Server: Laden liefert seinen Warenkorb und die Lieferanten, die das Fenster schon hat, eine
// Änderung schreibt die genannten Felder. Die Suche antwortet leer: Ein Test darunter lässt sie
// offen, und die CI mischt die Reihenfolge.
beforeEach(() => {
	vi.mocked(apiClient.post).mockReset();
	vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) => {
		if (url === '/api/warenkorb') return serverKorb.map((z) => ({ ...z }));
		if (url === '/api/lieferanten') return bestellStore.suppliers.map((l) => ({ ...l }));
		return [];
	});
	vi.mocked(apiClient.patch).mockImplementation(async (url, aenderung) => {
		const id = String(url).split('/').pop();
		serverKorb = serverKorb.map((z) => (z.id === id ? { ...z, ...aenderung } : z));
		return /** @type {any} */ ({ ok: true, json: async () => serverKorb.map((z) => ({ ...z })) });
	});
});

// Der Warenkorb liegt auf dem Server: addToCart schickt den Zugang, und das Fenster zeigt, was der
// Server antwortet. Zusammenzählen, Topf und Preis einer schon vorhandenen Zeile regelt der Server
// (internal/api/bestellung/warenkorb_pg_test.go).
describe('bestellStore.addToCart', () => {
	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
	});

	it('schickt die titel_id als Schlüssel und zeigt den Warenkorb des Servers', async () => {
		apiPostMock.mockResolvedValueOnce([zeile('t1', { titel: 'Faust' })]);
		await bestellStore.addToCart({ titel_id: 't1', id: 'buch-1', titel: 'Faust', isbn: '978-1' });
		expect(zugaenge()).toEqual([
			{
				titel_id: 't1',
				menge: 1,
				preis_vorschlag: 0,
				mittel: 'schultraeger'
			}
		]);
		expect(bestellStore.cart.map((p) => p.id)).toEqual(['t1']);
	});

	it('nimmt die id, wenn die Zeile keine titel_id trägt (Bestellbedarf)', async () => {
		await bestellStore.addToCart({ id: 't1', titel: 'Faust', isbn: '978-1' }, 3);
		expect(zugaenge()[0]).toMatchObject({ titel_id: 't1', menge: 3 });
	});

	it('schlägt den Topf aus dem Lernmittel-Kennzeichen vor', async () => {
		await bestellStore.addToCart({ id: 'lmf', titel: 'Mathe 7', isbn: '1', ist_lernmittel: true });
		await bestellStore.addToCart({ id: 'bib', titel: 'Panem', isbn: '2' });
		expect(zugaenge().map((z) => z.mittel)).toEqual(['land', 'schultraeger']);
	});

	// Der DNB-Preisvorschlag (MARC21 020 $c) füllt das Preisfeld vor, damit aus "jeden Preis tippen"
	// ein "prüfen und korrigieren" wird.
	it('schickt einen mitgelieferten Vorschlag mit und fragt keinen nach', async () => {
		await bestellStore.addToCart({ id: 'p1', titel: 'Atlas', isbn: '978-9', preis_vorschlag: 27 });
		expect(zugaenge()[0].preis_vorschlag).toBe(27);
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	it('holt den fehlenden Vorschlag nach, nur wenn Preise erfasst werden', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(suchAntwort([{ preis_vorschlag: 12 }]));
		apiPostMock.mockResolvedValueOnce([zeile('pv1')]);
		bestellStore.preiseErfassen = true;
		await bestellStore.addToCart({ id: 'pv1', titel: 'Atlas', isbn: '978-61' });
		expect(patches()).toEqual([['/api/warenkorb/pv1', { preis_vorschlag: 12 }]]);

		bestellStore.preiseErfassen = false;
		await bestellStore.addToCart({ id: 'pv2', titel: 'Atlas', isbn: '978-62' });
		bestellStore.preiseErfassen = true;
		expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(1);
	});

	it('fragt nichts nach, wenn das Hineinlegen scheitert', async () => {
		apiPostMock.mockRejectedValueOnce(
			Object.assign(new Error('Titel nicht gefunden'), { handled: true })
		);
		await bestellStore.addToCart({ id: 'weg', titel: 'Atlas', isbn: '978-63' });
		expect(apiClient.post).not.toHaveBeenCalled();
	});
});

describe('bestellStore Summen', () => {
	beforeEach(resetStore);

	it('berechnet total und totalQty über alle Positionen', () => {
		// Ein Preis, der noch im Eingabefeld steht, kann Text sein.
		imKorb(
			zeile('a', { menge: 2, preis: 10.5 }),
			zeile('b', { menge: 3, preis: /** @type {any} */ ('4.50') })
		);
		expect(bestellStore.totalQty).toBe(5);
		expect(bestellStore.total).toBeCloseTo(2 * 10.5 + 3 * 4.5);
	});

	it('wertet ungültige Preise als 0', () => {
		imKorb(zeile('a', { menge: 2, preis: /** @type {any} */ ('abc') }));
		expect(bestellStore.total).toBe(0);
	});

	// Die Zusammenfassung nennt je Topf eine eigene Summe, und je Topf geht eine eigene
	// Bestellung hinaus.
	it('summiert je Topf Menge und Betrag', () => {
		imKorb(
			zeile('a', { menge: 2, preis: 10.5, mittel: 'land' }),
			zeile('b', { menge: 3, preis: /** @type {any} */ ('4.50'), mittel: 'land' }),
			zeile('c', { menge: 1, preis: 7, mittel: 'spende' })
		);
		const jeTopf = Object.fromEntries(
			bestellStore.gruppen.map((g) => [g.mittel, { menge: g.menge, summe: g.summe }])
		);
		expect(jeTopf.land.menge).toBe(5);
		expect(jeTopf.land.summe).toBeCloseTo(2 * 10.5 + 3 * 4.5);
		expect(jeTopf.spende).toEqual({ menge: 1, summe: 7 });
		expect(jeTopf.schultraeger).toBeUndefined();
	});

	// Gerechnet wie der Server: je Zeile gerundet (nachlass.js), 3 × 24,95 € bei 12 % sind 65,87 €,
	// nicht 3 × 21,96 €. Die Spende rechnet mit dem Satz der Schülerbücherei.
	it('nennt je Topf den Satz des gewählten Lieferanten und die Summe danach', () => {
		bestellStore.suppliers = [
			{
				id: 'h1',
				name: 'Buchhandlung',
				email: 'h@example.invalid',
				customerNumber: 'K1',
				nachlass_je_topf: { land: 12, schultraeger: 10, spende: 10 }
			}
		];
		bestellStore.selectedSupplierId = 'h1';
		imKorb(
			zeile('a', { menge: 3, preis: 24.95, mittel: 'land' }),
			zeile('c', { menge: 2, preis: 14, mittel: 'spende' })
		);
		const jeTopf = Object.fromEntries(
			bestellStore.gruppen.map((g) => [g.mittel, { satz: g.satz, netto: g.netto }])
		);
		expect(jeTopf.land).toEqual({ satz: 12, netto: 65.87 });
		expect(jeTopf.spende).toEqual({ satz: 10, netto: 25.2 });
		expect(bestellStore.total).toBeCloseTo(65.87 + 25.2);
	});
});

describe('bestellStore.submitOrder', () => {
	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
		bestellStore.suppliers = [
			{
				id: 's1',
				name: 'Musterbuch',
				email: 'x@y.z',
				customerNumber: 'K1',
				ist_hauptlieferant: true
			}
		];
		bestellStore.selectedSupplierId = 's1';
	});

	it('sendet nichts ohne Lieferant oder mit leerem Warenkorb', async () => {
		bestellStore.selectedSupplierId = '';
		imKorb(zeile('a'));
		await bestellStore.submitOrder();
		expect(hatBestellungGesendet(apiPost)).toBe(false);

		bestellStore.selectedSupplierId = 's1';
		imKorb();
		await bestellStore.submitOrder();
		expect(hatBestellungGesendet(apiPost)).toBe(false);
	});

	it('nennt die reservierten Barcodes nur, wenn der Server sie meldet', async () => {
		bestellAntwort({ status: 'success', message: 'ok', ordered_qty: 2 });
		imKorb(zeile('t7', { menge: 2 }));
		await bestellStore.submitOrder();
		// Eine Bestellung nennt ihre Zahl selbst; eine Gesamtzahl davor wiederholte sie nur.
		expect(snackbars.addToast).toHaveBeenLastCalledWith(
			'Schülerbücherei: ok. 2 Barcodes reserviert.',
			'success'
		);

		bestellAntwort({ status: 'success', message: 'ok' });
		imKorb(zeile('t8'));
		await bestellStore.submitOrder();
		expect(snackbars.addToast).toHaveBeenLastCalledWith(
			expect.not.stringContaining('reserviert'),
			'success'
		);
	});

	it('baut das Payload korrekt, nimmt das Bestellte heraus und lädt den Warenkorb neu', async () => {
		bestellAntwort({ status: 'success', message: 'ok', ordered_qty: 2 });
		imKorb(zeile('t1', { menge: 2, preis: /** @type {any} */ ('9.90') }));

		await bestellStore.submitOrder();

		expect(apiPost).toHaveBeenCalledWith(
			'/api/bestellungen',
			expect.objectContaining({
				supplier_id: 's1',
				mittel: 'schultraeger',
				items: [{ titel_id: 't1', menge: 2, preis: 9.9, generate_barcodes: true }]
			}),
			// Der Server verschickt nach dem Speichern die Mail: Die Oberfläche wartet länger
			// als die Vorgabe, sonst käme die Antwort „gespeichert, Mail gescheitert" nie an.
			{ timeoutMs: FRIST_MAILVERSAND_MS }
		);
		// Doppelklick-Schutz: ein Idempotenz-Schlüssel geht mit.
		const payload = bestellPayload(apiPostMock);
		expect(typeof payload.idempotency_key).toBe('string');
		expect(payload.idempotency_key.length).toBeGreaterThan(0);
		expect(bestellStore.cart).toEqual([]);
		await warenkorb.abgeschlossen();
		expect(apiGet).toHaveBeenCalledWith('/api/warenkorb');
		expect(apiGet).toHaveBeenCalledWith('/api/bestellungen/zulauf');
	});

	it('bestellt erst, wenn eine Änderung am Warenkorb angekommen ist', async () => {
		bestellAntwort({ status: 'success', message: 'ok' });
		imKorb(zeile('t1'));
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.patch).mockImplementationOnce(
			() => new Promise((fertig) => (antworte = fertig))
		);
		void warenkorb.aendere(bestellStore.cart[0], { menge: 4 });
		const bestellung = bestellStore.submitOrder();
		await new Promise((weiter) => setTimeout(weiter, 0));
		expect(hatBestellungGesendet(apiPost)).toBe(false);

		antworte({ ok: true, json: async () => [zeile('t1', { menge: 4 })] });
		await bestellung;
		expect(bestellPayload(apiPostMock).items[0].menge).toBe(4);
	});

	// Die Rückfrage davor (BestellZusammenfassung) zeigt, was hinausgeht. Ob sie noch stimmt, prüft
	// nochGleich erst, wenn alles angekommen ist, was unterwegs war; stimmt sie nicht, geht nichts.
	it('prüft nochGleich nach den Änderungen am Warenkorb und sendet bei false nichts', async () => {
		bestellAntwort({ status: 'success', message: 'ok' });
		imKorb(zeile('t1'));
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.patch).mockImplementationOnce(
			() => new Promise((fertig) => (antworte = fertig))
		);
		void warenkorb.aendere(bestellStore.cart[0], { menge: 4 });
		const gesehen = /** @type {number[]} */ ([]);
		const bestellung = bestellStore.submitOrder(() => {
			gesehen.push(bestellStore.cart[0].menge);
			return false;
		});
		await new Promise((weiter) => setTimeout(weiter, 0));
		expect(gesehen).toEqual([]);

		antworte({ ok: true, json: async () => [zeile('t1', { menge: 5 })] });
		await bestellung;
		expect(gesehen).toEqual([5]);
		expect(hatBestellungGesendet(apiPost)).toBe(false);
		expect(bestellStore.submitting).toBe(false);
	});

	// Lehnt der Server die Änderung ab, zeigt das Fenster wieder seinen Stand. Bestellt wird erst
	// auf den nächsten Klick: nicht, was eben abgelehnt wurde, und nichts, was niemand gesehen hat.
	it('bestellt nicht, wenn eine Änderung am Warenkorb scheitert', async () => {
		bestellAntwort({ status: 'success', message: 'ok' });
		imKorb(zeile('t1'));
		vi.mocked(apiClient.patch).mockResolvedValueOnce(
			/** @type {any} */ (new Response(JSON.stringify({ error: 'Zu viele' }), { status: 400 }))
		);
		void warenkorb.aendere(bestellStore.cart[0], { menge: 300 });

		await bestellStore.submitOrder();
		expect(hatBestellungGesendet(apiPost)).toBe(false);
		expect(bestellStore.cart.map((z) => z.menge)).toEqual([1]);
		expect(bestellStore.submitting).toBe(false);
	});

	it('behält den Warenkorb bei einem API-Fehler', async () => {
		bestellAntwort(new Error('boom'), true);
		imKorb(zeile('t1'));

		await bestellStore.submitOrder();
		await warenkorb.abgeschlossen();

		expect(bestellStore.cart).toHaveLength(1);
		expect(bestellStore.submitting).toBe(false);
	});
});

// Ein Haken je Bestellung. Vorbelegt ist er beim Hauptlieferanten, der die Bücher selbst beklebt;
// jeder andere bekommt die Etiketten nur, wenn jemand ihn setzt.
describe('bestellStore: „Barcodes mitschicken“', () => {
	const HAUPT = {
		id: 's1',
		name: 'Haupt',
		email: 'h@example.invalid',
		customerNumber: 'K1',
		ist_hauptlieferant: true
	};
	const ANDERER = { id: 's2', name: 'Zwei', email: 'z@example.invalid', customerNumber: 'K2' };
	const DRITTER = { ...ANDERER, id: 's3', name: 'Drei' };

	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
		bestellStore.suppliers = [HAUPT, ANDERER, DRITTER];
		bestellStore.selectedSupplierId = 's1';
	});

	/** Der Haken jedes Buchs in jeder abgesetzten Bestellung. */
	const geschickt = () =>
		apiPostMock.mock.calls
			.filter((/** @type {any[]} */ c) => c[0] === '/api/bestellungen')
			.map((/** @type {any[]} */ c) =>
				c[1].items.map((/** @type {any} */ i) => i.generate_barcodes)
			);

	it('ist beim Hauptlieferanten gesetzt, bei jedem anderen nicht', () => {
		expect(bestellStore.attachBarcodes).toBe(true);
		bestellStore.selectedSupplierId = 's2';
		expect(bestellStore.attachBarcodes).toBe(false);
		bestellStore.selectedSupplierId = '';
		expect(bestellStore.attachBarcodes).toBe(false);
	});

	it('behält eine Wahl von Hand für ihren Lieferanten, auch wenn die Liste neu lädt', () => {
		bestellStore.selectedSupplierId = 's2';
		bestellStore.attachBarcodes = true;
		bestellStore.suppliers = [{ ...HAUPT }, { ...ANDERER }, { ...DRITTER }];
		expect(bestellStore.attachBarcodes).toBe(true);

		bestellStore.selectedSupplierId = 's3';
		expect(bestellStore.attachBarcodes).toBe(false);
		bestellStore.selectedSupplierId = 's2';
		expect(bestellStore.attachBarcodes).toBe(true);
	});

	it.each([true, false])('gilt für jedes Buch der Bestellung: %s', async (an) => {
		bestellAntwort({ status: 'success', message: 'ok' });
		bestellStore.attachBarcodes = an;
		imKorb(zeile('t1'), zeile('t2'));
		await bestellStore.submitOrder();
		expect(geschickt()).toEqual([[an, an]]);
	});

	it('beginnt nach der Bestellung wieder mit der Vorbelegung', async () => {
		bestellAntwort({ status: 'success', message: 'ok' });
		bestellStore.attachBarcodes = false;
		imKorb(zeile('t1'));
		await bestellStore.submitOrder();
		expect(bestellStore.attachBarcodes).toBe(true);
	});

	// Sonst ginge der zweite Versuch mit anderem Inhalt und damit unter neuem Schlüssel hinaus: War nur
	// die Antwort verloren, bestellte er ein zweites Mal.
	it('behält die Wahl, solange eine Bestellung nicht durch ist', async () => {
		bestellAntwort(new Error('boom'), true);
		bestellStore.attachBarcodes = false;
		imKorb(zeile('t1'));
		await bestellStore.submitOrder();
		await warenkorb.abgeschlossen();
		await bestellStore.submitOrder();
		expect(geschickt()).toEqual([[false], [false]]);
	});
});

// Ging die Antwort auf das Anlegen verloren, steht der Lieferant schon am Server. Hieße es „nicht
// angelegt“, legte ein zweiter Versuch ihn noch einmal an.
describe('bestellStore.addSupplier', () => {
	const NEU = { name: 'Neu ', email: 'n@example.invalid', customerNumber: 'K1' };
	const ALT = { id: 'l0', name: 'Neu', email: 'alt@example.invalid', customerNumber: 'K0' };
	beforeEach(() => {
		resetStore();
		vi.mocked(snackbars.addToast).mockClear();
		vi.mocked(apiGet).mockReset();
		bestellStore.suppliers = [ALT];
		vi.mocked(apiClient.post).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
	});

	it('meldet den Erfolg, wenn nur die Antwort verloren ging', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce([ALT, { ...NEU, id: 'l1', name: 'Neu' }]);
		await bestellStore.addSupplier(NEU);
		expect(bestellStore.suppliers.map((s) => s.id)).toEqual(['l0', 'l1']);
		expect(snackbars.addToast).toHaveBeenCalledWith('Lieferant angelegt', 'success');
	});

	// Ein Namensvetter von vorher ist nicht der neue.
	it('wirft mit dem Grund, wenn er nach dem Neuladen nicht dasteht', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce([ALT]);
		await expect(bestellStore.addSupplier(NEU)).rejects.toThrow('Keine Verbindung zum Server');
		expect(snackbars.addToast).not.toHaveBeenCalledWith('Lieferant angelegt', 'success');
	});
});

describe('bestellStore Suche', () => {
	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
		vi.useFakeTimers();
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	it('sucht erst ab 2 Zeichen und debounced 300ms', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(suchAntwort([]));
		bestellStore.searchQuery = 'f';
		bestellStore.handleSearchInput();
		await vi.advanceTimersByTimeAsync(400);
		expect(apiClient.post).not.toHaveBeenCalled();

		bestellStore.searchQuery = 'fa';
		bestellStore.handleSearchInput();
		await vi.advanceTimersByTimeAsync(299);
		expect(apiClient.post).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(apiClient.post).toHaveBeenCalledWith('/api/bestellungen/suche', { query: 'fa' });
	});

	it('verwirft veraltete Antworten (Out-of-Order-Race)', async () => {
		/** @type {(value: any) => void} */
		let resolveFirst = () => {};
		vi.mocked(apiClient.post)
			.mockImplementationOnce(
				() =>
					new Promise((res) => {
						resolveFirst = res;
					})
			)
			.mockImplementationOnce(async () => suchAntwort([{ titel: 'Neu', source: 'local' }]));

		bestellStore.searchQuery = 'alte suche';
		bestellStore.handleSearchInput();
		await vi.advanceTimersByTimeAsync(300); // erste Anfrage läuft, hängt

		bestellStore.searchQuery = 'neue suche';
		bestellStore.handleSearchInput();
		await vi.advanceTimersByTimeAsync(300); // zweite Anfrage kommt sofort zurück

		expect(bestellStore.searchResults).toEqual([{ titel: 'Neu', source: 'local' }]);

		// Jetzt trudelt die ALTE Antwort ein — sie darf nichts überschreiben
		resolveFirst(suchAntwort([{ titel: 'Alt', source: 'local' }], { dnbAusfall: true }));
		await vi.advanceTimersByTimeAsync(1);

		expect(bestellStore.searchResults).toEqual([{ titel: 'Neu', source: 'local' }]);
		expect(bestellStore.showDropdown).toBe(true);
		expect(bestellStore.dnbAusfall).toBe(false);
	});

	// Die DNB antwortet erst nach Sekunden. Wer in der Zeit einen Titel aus der Liste wählt oder das
	// Feld leert, sucht nicht mehr: Die Liste ginge sonst unter dem leeren Feld wieder auf.
	const leereFeld = () => {
		bestellStore.searchQuery = '';
		bestellStore.handleSearchInput();
	};
	it.each([
		['ein Titel gewählt ist', () => bestellStore.resetSearch()],
		['das Feld geleert ist', leereFeld]
	])('öffnet die Liste nicht mehr, wenn %s', async (_n, leere) => {
		/** @type {(antwort: any) => void} */
		let gib = () => {};
		vi.mocked(apiClient.post).mockImplementation(() => new Promise((ja) => (gib = ja)));
		bestellStore.searchQuery = 'faust';
		bestellStore.handleSearchInput();
		await vi.advanceTimersByTimeAsync(300);
		expect(bestellStore.searchLoading).toBe(true);

		leere();
		expect(bestellStore.searchLoading).toBe(false);
		gib(suchAntwort([{ titel: 'Faust', source: 'local' }]));
		await vi.advanceTimersByTimeAsync(1);

		expect(bestellStore.showDropdown).toBe(false);
		expect(bestellStore.searchResults).toEqual([]);
	});

	it('sucht gar nicht erst, wenn gleich nach dem letzten Buchstaben ein Titel gewählt ist', async () => {
		bestellStore.searchQuery = 'faust';
		bestellStore.handleSearchInput();
		bestellStore.resetSearch();
		await vi.advanceTimersByTimeAsync(400);
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	// Ohne Treffer öffnet die Liste und sagt es; mit dem nächsten Tastendruck geht der Satz, denn
	// er gilt der Suche davor. Was gefunden ist, bleibt beim Weitertippen stehen (OFFEN 5.228).
	it.each([
		['ohne Treffer', [], false],
		['mit Treffern', [{ titel: 'Momo', source: 'local' }], true]
	])(
		'öffnet die Liste %s; nach dem nächsten Tastendruck noch offen: %s',
		async (_n, treffer, bleibt) => {
			vi.mocked(apiClient.post).mockResolvedValue(suchAntwort(treffer));
			bestellStore.searchQuery = 'xyz';
			bestellStore.handleSearchInput();
			await vi.advanceTimersByTimeAsync(300);
			expect(bestellStore.showDropdown).toBe(true);

			bestellStore.searchQuery = 'xyzz';
			bestellStore.handleSearchInput();
			expect(bestellStore.showDropdown).toBe(bleibt);
		}
	);

	// Ohne das Merkmal sähe ein Buch, das die DNB kennt, aus wie eines, das sie nicht kennt:
	// Bei null Treffern öffnete die Trefferliste gar nicht.
	it('öffnet die Trefferliste bei einem Ausfall der DNB auch ohne Treffer', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(suchAntwort([], { dnbAusfall: true }));

		await bestellStore.sucheSofort('9783060130764');
		// Das Laden endet mit der jüngsten Antwort; sonst drehte sich der Kreis am Suchfeld weiter.
		expect(bestellStore.searchLoading).toBe(false);

		expect(bestellStore.searchResults).toEqual([]);
		expect(bestellStore.dnbAusfall).toBe(true);
		expect(bestellStore.showDropdown).toBe(true);
	});

	it('nennt keinen Ausfall, wenn die DNB ohne Treffer geantwortet hat', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(suchAntwort([]));

		await bestellStore.sucheSofort('gibt es nicht');

		expect(bestellStore.dnbAusfall).toBe(false);
		expect(bestellStore.showDropdown, 'die Liste sagt „Keine Titel gefunden“').toBe(true);
	});

	it('vergisst den Ausfall mit der nächsten Suche und beim Leeren', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(suchAntwort([], { dnbAusfall: true }));
		await bestellStore.sucheSofort('faust');
		expect(bestellStore.dnbAusfall).toBe(true);

		vi.mocked(apiClient.post).mockResolvedValueOnce(
			suchAntwort([{ titel: 'Faust', source: 'dnb' }])
		);
		await bestellStore.sucheSofort('faust');
		expect(bestellStore.dnbAusfall).toBe(false);

		vi.mocked(apiClient.post).mockResolvedValueOnce(suchAntwort([], { dnbAusfall: true }));
		await bestellStore.sucheSofort('faust');
		bestellStore.resetSearch();
		expect(bestellStore.dnbAusfall).toBe(false);
		expect(bestellStore.showDropdown).toBe(false);
	});

	// Zwei Scans kurz nacheinander: Dem ersten gehört nicht, was gerade in der Liste steht. Ein
	// einzelner Treffer davon ginge sonst als sein Buch ins Fenster (scanTreffer.js, Regel 2).
	it('gibt einem überholten Scan keine Treffer', async () => {
		let antworte = () => {};
		bestellStore.searchResults = [{ titel: 'Momo', source: 'local' }];
		vi.mocked(apiClient.post)
			.mockImplementationOnce(
				() => new Promise((ja) => (antworte = () => ja(suchAntwort([{ titel: 'Faust' }]))))
			)
			.mockImplementationOnce(() => new Promise(() => {}));
		const erster = bestellStore.sucheSofort('978-1');
		void bestellStore.sucheSofort('978-2');
		antworte();
		expect(await erster).toEqual([]);
	});

	it('meldet eine abgewiesene Suche und zeigt keine Treffer', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(suchAntwort([], { status: 500 }));

		await bestellStore.sucheSofort('faust');

		expect(snackbars.addToast).toHaveBeenCalledWith('Suche gescheitert', 'error');
		expect(bestellStore.searchResults).toEqual([]);
		expect(bestellStore.showDropdown).toBe(false);
	});
});

// Der als Standard hinterlegte Lieferant muss auch dann greifen, wenn schon eine
// GÜLTIGE Auswahl steht.
//
// Aus dem Betrieb gemeldet (zweimal): „Ich habe X als Standard angegeben, aber nichts
// ändert sich." Die Ursache lag nicht im Backend — dort stand der Haken richtig — sondern
// hier: loadSuppliers übernahm den Standard nur, wenn die bisherige Auswahl UNGÜLTIG war.
// Nach dem Markieren wurde die Liste neu geladen, die alte Auswahl war weiterhin gültig,
// und der frische Standard blieb wirkungslos. Ein Haken, der nichts tut, ist schlimmer als
// keiner, weil man sich auf ihn verlässt und die Bestellung an den falschen Händler geht.
describe('bestellStore.loadSuppliers — Standard-Lieferant', () => {
	const LISTE = [
		{ id: 's1', name: 'Cornelsen', customerNumber: 'C-1', ist_hauptlieferant: false },
		{ id: 's2', name: 'Westermann', customerNumber: 'W-2', ist_hauptlieferant: true }
	];

	beforeEach(() => {
		resetStore();
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async () => LISTE);
	});

	it('übernimmt den Standard, obwohl die bisherige Auswahl gültig ist', async () => {
		bestellStore.selectedSupplierId = 's1'; // gültig, aber nicht der Standard
		await bestellStore.loadSuppliers();
		expect(bestellStore.selectedSupplierId).toBe('s2');
	});

	it('lässt eine angefangene Bestellung unangetastet', async () => {
		bestellStore.selectedSupplierId = 's1';
		warenkorb.positionen = [/** @type {any} */ ({ id: 'b1', titel: 'Buch', menge: 1, preis: 0 })];
		await bestellStore.loadSuppliers();
		expect(
			bestellStore.selectedSupplierId,
			'Mitten in einer Bestellung darf der Lieferant nicht unter der Hand wechseln'
		).toBe('s1');
	});

	it('greift auch bei leerer Vorauswahl', async () => {
		bestellStore.selectedSupplierId = '';
		await bestellStore.loadSuppliers();
		expect(bestellStore.selectedSupplierId).toBe('s2');
	});

	it('nimmt den ersten, wenn kein Standard hinterlegt ist', async () => {
		vi.mocked(apiGet).mockImplementation(async () =>
			LISTE.map((s) => ({ ...s, ist_hauptlieferant: false }))
		);
		bestellStore.selectedSupplierId = '';
		await bestellStore.loadSuppliers();
		expect(bestellStore.selectedSupplierId).toBe('s1');
	});
});

// Eine Bestellung = ein Topf (Migration 109). Der Titel schlägt den Topf vor, die
// Bestellung darf ihn überstimmen, und ein gemischter Warenkorb wird beim Auslösen zu
// ZWEI Bestellungen an denselben Händler — der Händler richtet Nachlass und Rechnungsweg
// nach dem Topf und kann eine gemischte Bestellung weder rabattieren noch abrechnen.
describe('bestellStore Töpfe (Lernmittelfreiheit / Schülerbücherei)', () => {
	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
		bestellStore.suppliers = [
			{
				id: 's1',
				name: 'Musterbuch',
				email: 'x@y.z',
				customerNumber: 'K1',
				ist_hauptlieferant: true
			}
		];
		bestellStore.selectedSupplierId = 's1';
	});

	/** Alle Bestell-Payloads in Aufrufreihenfolge. */
	function bestellPayloads() {
		return apiPostMock.mock.calls
			.filter((/** @type {any[]} */ args) => args[0] === '/api/bestellungen')
			.map((/** @type {any[]} */ args) => args[1]);
	}

	/** Wie der Server: Eine Bestellung nimmt ihre Titel aus dem Warenkorb. @param {any} rumpf */
	function nimmBestelltes(rumpf) {
		serverKorb = serverKorb.filter(
			(z) => !rumpf.items.some((/** @type {any} */ i) => i.titel_id === z.id)
		);
	}

	it('zeigt nur nicht-leere Gruppen, Lernmittel zuerst', () => {
		imKorb(zeile('bib'));
		expect(bestellStore.gruppen.map((g) => g.mittel)).toEqual(['schultraeger']);
		imKorb(zeile('bib'), zeile('lmf', { menge: 30, mittel: 'land' }));
		expect(bestellStore.gruppen.map((g) => [g.mittel, g.menge])).toEqual([
			['land', 30],
			['schultraeger', 1]
		]);
	});

	it('löst für einen gemischten Warenkorb zwei Bestellungen mit eigenem Schlüssel aus', async () => {
		bestellAntwort({ status: 'success', message: 'ok', ordered_qty: 1 });
		imKorb(zeile('lmf', { menge: 30, mittel: 'land' }), zeile('bib', { menge: 2 }));

		await bestellStore.submitOrder();

		const payloads = bestellPayloads();
		expect(payloads.map((p) => p.mittel)).toEqual(['land', 'schultraeger']);
		expect(payloads[0].items).toEqual([
			{ titel_id: 'lmf', menge: 30, preis: 0, generate_barcodes: true }
		]);
		expect(payloads[1].items).toEqual([
			{ titel_id: 'bib', menge: 2, preis: 0, generate_barcodes: true }
		]);
		expect(payloads[0].supplier_id).toBe('s1');
		expect(payloads[1].supplier_id).toBe('s1');
		// Zwei Bestellungen, zwei Idempotenz-Schlüssel — sonst hielte der Server die
		// zweite für den Doppelklick der ersten.
		expect(payloads[0].idempotency_key).not.toBe(payloads[1].idempotency_key);
		expect(bestellStore.cart).toEqual([]);
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
			[
				'2 Exemplare bestellt. Lernmittelfreiheit: ok. 1 Barcode reserviert. Schülerbücherei: ok. 1 Barcode reserviert.',
				'success'
			]
		]);
	});

	// Eine Spende ist eine eigene Bestellung ohne Topf, auch wenn der Titel ein Buch der
	// Schülerbücherei ist: eigene Gruppe, eigener Vermerk beim Händler.
	it('schickt eine in die Spende verschobene Position als eigene Bestellung', async () => {
		bestellAntwort({ status: 'success', message: 'ok', ordered_qty: 1 });
		imKorb(zeile('bib', { menge: 2 }), zeile('geschenk'));
		await warenkorb.aendere(bestellStore.cart[1], { mittel: 'spende' });
		expect(patches()).toEqual([['/api/warenkorb/geschenk', { mittel: 'spende' }]]);
		expect(bestellStore.gruppen.map((g) => [g.mittel, g.label, g.menge])).toEqual([
			['schultraeger', 'Schülerbücherei', 2],
			['spende', 'Spende', 1]
		]);

		await bestellStore.submitOrder();

		const payloads = bestellPayloads();
		expect(payloads.map((p) => p.mittel)).toEqual(['schultraeger', 'spende']);
		expect(payloads[1].items).toEqual([
			{ titel_id: 'geschenk', menge: 1, preis: 0, generate_barcodes: true }
		]);
	});

	// Was durch ist, verlässt den Warenkorb sofort, auch wenn die Mail der nächsten Bestellung
	// noch hinausgeht.
	it('nimmt eine bestellte Gruppe heraus, während die nächste noch läuft', async () => {
		/** @type {(antwort: any) => void} */
		let zweiteAntwort = () => {};
		apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ body) => {
			if (url !== '/api/bestellungen') return [];
			if (body.mittel === 'schultraeger') return new Promise((fertig) => (zweiteAntwort = fertig));
			nimmBestelltes(body);
			return { status: 'success', message: 'ok' };
		});
		imKorb(zeile('lmf', { mittel: 'land' }), zeile('bib'));

		const bestellung = bestellStore.submitOrder();
		await vi.waitFor(() => expect(bestellPayloads()).toHaveLength(2));
		expect(bestellStore.cart.map((i) => i.id)).toEqual(['bib']);

		zweiteAntwort({ status: 'success', message: 'ok' });
		await bestellung;
	});

	it('behält bei einem Fehler nur die gescheiterte Gruppe im Warenkorb', async () => {
		apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ body) => {
			if (url !== '/api/bestellungen') return [];
			if (body.mittel === 'schultraeger') throw new Error('boom');
			nimmBestelltes(body);
			return { status: 'success', message: 'ok' };
		});
		imKorb(zeile('lmf', { mittel: 'land' }), zeile('bib'));

		await bestellStore.submitOrder();
		await warenkorb.abgeschlossen();

		// Eine zweite Meldung ersetzte die erste: Dann stünde nur „boom“ da, und niemand erführe,
		// dass die Lernmittel bestellt sind.
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
			['Lernmittelfreiheit: ok. Schülerbücherei: boom.', 'error']
		]);
		// Die Lernmittel-Bestellung ist durch und weg; die Bücherei-Position wartet.
		expect(bestellStore.cart.map((i) => i.id)).toEqual(['bib']);
		expect(bestellStore.submitting).toBe(false);
		const ersterSchluessel = bestellPayloads()[1].idempotency_key;

		// Der zweite Versuch schickt DENSELBEN Schlüssel für die gescheiterte Gruppe.
		await bestellStore.submitOrder();
		const payloads = bestellPayloads();
		expect(payloads).toHaveLength(3);
		expect(payloads[2].mittel).toBe('schultraeger');
		expect(payloads[2].idempotency_key).toBe(ersterSchluessel);
	});

	// Je Topf eine Bestellung mit eigener Zahl: Ohne die Summe vorn hielt man die Zahl des ersten
	// Topfs für die ganze Bestellung.
	it('nennt vorn die Gesamtzahl, wenn mehrere Bestellungen hinausgehen', async () => {
		apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ body) => {
			if (url !== '/api/bestellungen') return [];
			nimmBestelltes(body);
			const menge = body.items.reduce(
				(/** @type {number} */ s, /** @type {any} */ i) => s + i.menge,
				0
			);
			return { status: 'success', message: 'ok', ordered_qty: menge };
		});
		imKorb(zeile('lmf', { menge: 12, mittel: 'land' }), zeile('bib', { menge: 18 }));

		await bestellStore.submitOrder();

		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
			[
				'30 Exemplare bestellt. Lernmittelfreiheit: ok. 12 Barcodes reserviert. Schülerbücherei: ok. 18 Barcodes reserviert.',
				'success'
			]
		]);
	});

	it('nennt keine Gesamtzahl, wenn nur eine Bestellung hinausging', async () => {
		apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ body) => {
			if (url !== '/api/bestellungen') return [];
			if (body.mittel === 'schultraeger') throw new Error('boom');
			nimmBestelltes(body);
			return { status: 'success', message: 'ok', ordered_qty: 12 };
		});
		imKorb(zeile('lmf', { menge: 12, mittel: 'land' }), zeile('bib', { menge: 18 }));

		await bestellStore.submitOrder();

		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
			['Lernmittelfreiheit: ok. 12 Barcodes reserviert. Schülerbücherei: boom.', 'error']
		]);
	});

	// Der Schlüssel gehört zum INHALT, nicht zum Topf.
	//
	// Fund vom 16.09.2026: Ging die Antwort verloren und änderte jemand
	// danach den Warenkorb, ging derselbe Schlüssel mit anderem Inhalt raus. Der Server
	// erkennt die Wiederholung und antwortet mit der ALTEN Bestellung — die Änderung war
	// still verschwunden, und die Oberfläche meldete Erfolg. Genau das ist der Grund,
	// warum es überhaupt einen Schlüssel gibt: Er soll eine Verdopplung verhindern, nicht
	// eine Korrektur.
	it('vergibt nach einer Änderung am Warenkorb einen neuen Schlüssel', async () => {
		let antworte = false;
		apiPostMock.mockImplementation(async (/** @type {string} */ url, /** @type {any} */ body) => {
			if (url !== '/api/bestellungen') return [];
			if (!antworte) throw new Error('Antwort ging verloren');
			nimmBestelltes(body);
			return { status: 'success', message: 'ok' };
		});
		imKorb(zeile('bib'));

		await bestellStore.submitOrder();
		await warenkorb.abgeschlossen();
		const ersterSchluessel = bestellPayloads()[0].idempotency_key;
		expect(bestellStore.cart).toHaveLength(1); // gescheitert, bleibt liegen

		// Gleicher Warenkorb, zweiter Versuch: derselbe Schlüssel (Wiederholung).
		await bestellStore.submitOrder();
		await warenkorb.abgeschlossen();
		expect(bestellPayloads()[1].idempotency_key).toBe(ersterSchluessel);

		// Jetzt ändert jemand die Menge — das ist eine ANDERE Bestellung.
		await warenkorb.aendere(bestellStore.cart[0], { menge: 5 });
		antworte = true;
		await bestellStore.submitOrder();

		const payloads = bestellPayloads();
		expect(payloads).toHaveLength(3);
		expect(payloads[2].items[0].menge).toBe(5);
		expect(payloads[2].idempotency_key).not.toBe(ersterSchluessel);
	});
});

// Lehnt der Server einen Lieferanten ab, bleibt sein Fenster mit den Eingaben stehen und zeigt den
// Grund (LieferantDialog.svelte). Dafür muss der Satz des Servers beim Aufrufer ankommen.
describe('bestellStore: Lieferant anlegen und ändern', () => {
	beforeEach(() => {
		resetStore();
		vi.mocked(snackbars.addToast).mockClear();
		vi.mocked(apiClient.put).mockReset();
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiGet).mockImplementation(async () => []);
	});
	const NEU = { name: 'Neu', email: 'neu@example.org', customerNumber: 'K-1' };

	it('gibt den Grund der Ablehnung an den Aufrufer weiter und meldet selbst nichts', async () => {
		const grund = '„neu“ ist keine E-Mail-Adresse';
		vi.mocked(apiClient.post).mockResolvedValueOnce(serverAntwort(400, { error: grund }));
		await expect(bestellStore.addSupplier(NEU)).rejects.toThrow(grund);
		vi.mocked(apiClient.put).mockResolvedValueOnce(serverAntwort(400, { error: grund }));
		await expect(bestellStore.editSupplier('s1', { name: 'Neu' })).rejects.toThrow(grund);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('meldet das Anlegen und das Ändern und lädt danach die Liste neu', async () => {
		vi.mocked(apiClient.post).mockResolvedValueOnce(serverAntwort(201, {}));
		await bestellStore.addSupplier(NEU);
		vi.mocked(apiClient.put).mockResolvedValueOnce(serverAntwort(200, {}));
		await bestellStore.editSupplier('s1', { name: 'Neu' });

		expect(vi.mocked(apiClient.post).mock.calls).toEqual([['/api/lieferanten', NEU]]);
		expect(vi.mocked(apiClient.put).mock.calls).toEqual([['/api/lieferanten/s1', { name: 'Neu' }]]);
		expect(vi.mocked(apiGet).mock.calls).toEqual([['/api/lieferanten'], ['/api/lieferanten']]);
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([
			['Lieferant angelegt', 'success'],
			['Lieferant aktualisiert', 'success']
		]);
	});

	// Die Tür antwortet mit 204 und ohne Meldung; ohne eigene verschwand die Zeile still.
	it('meldet das Löschen, aber nicht, wenn der Server ablehnt', async () => {
		await bestellStore.removeSupplier('s1');
		expect(snackbars.addToast).toHaveBeenCalledWith('Lieferant gelöscht', 'success');

		vi.mocked(snackbars.addToast).mockClear();
		vi.mocked(apiDelete).mockRejectedValueOnce(new Error('abgelehnt'));
		await bestellStore.removeSupplier('s1');
		expect(snackbars.addToast).not.toHaveBeenCalledWith('Lieferant gelöscht', 'success');
	});

	// Sonst bliebe er in der Liste und beim Bestellen gewählt, und die Bestellung ginge an niemanden.
	it('nimmt den Gelöschten aus Liste und Auswahl, auch wenn das Neuladen scheitert', async () => {
		const [weg, bleibt] = ['s1', 's2'].map((id) => ({
			id,
			name: id,
			email: `${id}@example.invalid`,
			customerNumber: 'K1'
		}));
		bestellStore.suppliers = [weg, bleibt];
		bestellStore.selectedSupplierId = 's1';
		vi.mocked(apiGet).mockRejectedValue(new Error('Netz weg'));
		await bestellStore.removeSupplier('s1');
		expect(bestellStore.suppliers).toEqual([bleibt]);
		expect(bestellStore.selectedSupplierId).toBe('s2');
	});
});

// Der Preisvorschlag kommt im Hintergrund. Hat inzwischen jemand selbst einen Preis getippt, fragt
// das Fenster nicht nach; hat ihn ein anderer Platz getippt, lässt ihn der Server stehen.
describe('bestellStore: später Preisvorschlag', () => {
	beforeEach(() => {
		resetStore();
		vi.clearAllMocks();
	});

	/** @param {number} getippt @returns {Promise<any[]>} die Änderungen, die hinausgingen */
	async function vorschlagNach(getippt) {
		bestellStore.preiseErfassen = true;
		/** @type {(treffer: any[]) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockImplementationOnce(
			() => new Promise((fertig) => (antworte = (treffer) => fertig(suchAntwort(treffer))))
		);
		apiPostMock.mockResolvedValueOnce([zeile('t1')]);
		serverKorb = [zeile('t1')];
		const hinein = bestellStore.addToCart({ id: 't1', titel: 'Faust', isbn: '978-1' });
		await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalled());
		bestellStore.cart[0].preis = getippt;
		antworte([{ preis_vorschlag: 19.9 }]);
		await hinein;
		return patches();
	}

	it('fragt nicht nach, wenn inzwischen ein Preis getippt ist', async () => {
		expect(await vorschlagNach(12.5)).toEqual([]);
	});

	it('schickt ihn, solange nichts getippt ist', async () => {
		expect(await vorschlagNach(0)).toEqual([['/api/warenkorb/t1', { preis_vorschlag: 19.9 }]]);
	});
});

// Der Reiter Wareneingang lädt beim Öffnen, das Einbuchen danach. Es gilt die jüngste Anfrage, auch
// wenn die ältere später antwortet: Sonst stünden eben eingebuchte Exemplare wieder in der Liste.
describe('bestellStore.loadIncomingShipments: Reihenfolge', () => {
	it('lässt eine späte Antwort die jüngere nicht ersetzen', async () => {
		/** @type {((liste: any[]) => void)[]} */
		const antworten = [];
		vi.mocked(apiGet).mockImplementation(() => new Promise((fertig) => antworten.push(fertig)));
		try {
			const erste = bestellStore.loadIncomingShipments();
			const zweite = bestellStore.loadIncomingShipments();

			antworten[1]([{ id: 'jung', items: [] }]);
			await zweite;
			antworten[0]([{ id: 'alt', items: [] }]);
			await erste;

			expect(bestellStore.incomingShipments.map((/** @type {any} */ g) => g.id)).toEqual(['jung']);
		} finally {
			vi.mocked(apiGet).mockImplementation(async () => []);
			bestellStore.incomingShipments = [];
		}
	});

	// Bei leerem Zulauf stünde sonst „Zulauf nicht geladen" statt „Keine Positionen".
	it('lässt eine späte Absage keinen Fehler nennen, wenn die jüngere Anfrage kam', async () => {
		/** @type {{ fertig: (liste: any[]) => void, nein: (grund: Error) => void }[]} */
		const antworten = [];
		vi.mocked(apiGet).mockImplementation(
			() => new Promise((fertig, nein) => antworten.push({ fertig, nein }))
		);
		try {
			const erste = bestellStore.loadIncomingShipments();
			const zweite = bestellStore.loadIncomingShipments();

			antworten[1].fertig([]);
			await zweite;
			antworten[0].nein(new Error('Zu spät'));

			expect(await erste, 'die Anfrage selbst kam nicht durch').toBe(false);
			expect(bestellStore.nichtGeladen.zulauf).toBe('');
		} finally {
			vi.mocked(apiGet).mockImplementation(async () => []);
			bestellStore.nichtGeladen = {};
		}
	});

	// Dieselbe Regel für jede Liste des Bestellwesens: Der Bedarf lädt beim Öffnen und nach dem Bestellen.
	it('gilt ebenso für den Bedarf und die Lieferanten', async () => {
		/** @type {((antwort: any) => void)[]} */
		const antworten = [];
		vi.mocked(apiGet).mockImplementation(() => new Promise((fertig) => antworten.push(fertig)));
		try {
			// Der Bedarf kommt als Zeilen mit der Grundlage der Rechnung (internal/api/bestellung/bestellbedarf.go).
			const bedarfAlt = bestellStore.loadRecommendations();
			const bedarfJung = bestellStore.loadRecommendations();
			antworten[1]({ zeilen: [{ id: 'jung' }], kinder: 600, kinder_mit_schulbuch: 540 });
			await bedarfJung;
			antworten[0]({ zeilen: [{ id: 'alt' }], kinder: 600, kinder_mit_schulbuch: 1 });
			await bedarfAlt;
			expect(bestellStore.recommendations.map((/** @type {any} */ r) => r.id)).toEqual(['jung']);
			expect(bestellStore.bedarfGrundlage.kinder_mit_schulbuch).toBe(540);

			const lieferantAlt = bestellStore.loadSuppliers();
			const lieferantJung = bestellStore.loadSuppliers();
			antworten[3]([{ id: 'jung', name: 'Jung' }]);
			await lieferantJung;
			antworten[2]([{ id: 'alt', name: 'Alt' }]);
			await lieferantAlt;
			expect(bestellStore.suppliers.map((s) => s.id)).toEqual(['jung']);
		} finally {
			vi.mocked(apiGet).mockImplementation(async () => []);
			bestellStore.recommendations = [];
			bestellStore.bedarfGrundlage = { kinder: 0, kinder_mit_schulbuch: 0, ausgeschaltet: false };
			bestellStore.suppliers = [];
			bestellStore.nichtGeladen = {};
		}
	});
});
