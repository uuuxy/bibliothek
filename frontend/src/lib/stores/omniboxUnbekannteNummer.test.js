import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

// Kennt der Server eine Eingabe nicht als Nummer, antwortet er mit einer Titelsuche. Ein Scan ist
// damit gescheitert: Wer auf den Bücherstapel sieht, muss es hören. Getipptes ist eine Suche, ihr
// Text und ihre Treffer bleiben nach Enter stehen. Den Weg im Browser prüft
// e2e/theke-unbekannte-nummer.spec.js.

vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { apiFetch, apiClient } from '../apiFetch.js';
import { spieleErfolgston, spieleFehlerton } from '../utils/audio.js';
import { serverAntwort } from '../serverAntwort.js';
import { snackbars } from './snackbars.svelte.js';
import { erzeugeOmniboxStore } from './omnibox.svelte.js';

const MIA = { id: 'l-1', vorname: 'Mia', nachname: 'Muster', art: 'schueler', barcode_id: 'A-1' };
const TOM = { id: 'l-2', vorname: 'Tom', nachname: 'Muster', art: 'schueler', barcode_id: 'A-2' };
const MOMO = { id: 't-1', titel: 'Momo', isbn: '9783522202558' };

/** @typedef {ReturnType<typeof erzeugeOmniboxStore>} Theke */
/** @type {Theke} */
let theke;

beforeEach(() => {
	vi.useFakeTimers();
	vi.clearAllMocks();
	theke = erzeugeOmniboxStore();
	server();
});
afterEach(() => {
	theke.stoppeZeitgeber();
	vi.useRealTimers();
});

/**
 * Was der Server kennt: Antworten auf Nummern und die Treffer der Suche. Die Titelsuche hinter
 * /api/action kennt keine Leser.
 * @param {{ nummern?: Record<string, any>, leser?: any[], buecher?: any[], exemplare?: any[] }} [bestand]
 */
function server({ nummern = {}, leser = [], buecher = [], exemplare = [] } = {}) {
	const mitLesern = Object.fromEntries(
		leser.map((l) => [`leser:${l.id}`, { type: 'student', student: l }])
	);
	vi.mocked(apiClient.post).mockImplementation(async (_pfad, rumpf) => {
		const { query } = /** @type {{ query: string }} */ (rumpf);
		const bekannt = { ...mitLesern, ...nummern }[query];
		return serverAntwort(200, bekannt ?? { type: 'search_results', search_results: buecher });
	});
	vi.mocked(apiFetch).mockImplementation(async () =>
		serverAntwort(200, { students: leser, books: buecher, exemplare })
	);
}

/** Ein Mensch tippt und wartet auf die Liste. @param {string} text */
async function tippe(text) {
	theke.vomScanner = false;
	theke.eingabe = text;
	theke.suche.verarbeiteEingabe();
	await vi.advanceTimersByTimeAsync(150);
}

const enter = () => theke.fuehreAktionAus(new Event('submit'), null);

/** Ein Handscanner tippt und schickt Enter. @param {string} nummer */
function scanne(nummer) {
	theke.eingabe = nummer;
	theke.suche.verarbeiteEingabe();
	theke.vomScanner = true;
	return enter();
}

const gesendet = () =>
	vi.mocked(apiClient.post).mock.calls.map((c) => /** @type {any} */ (c[1]).query);

/** Der Scan ist gescheitert, und man sieht und hört es. @param {string} satz */
function erwarteFehler(satz) {
	expect(theke.rueckmeldung.fehler).toBe(`Fehler: ${satz}`);
	expect(theke.rueckmeldung.randLeuchten).toBe('red');
	expect(theke.rueckmeldung.bildschirmLeuchten).toBe('error');
	expect(spieleFehlerton).toHaveBeenCalledTimes(1);
	expect(spieleErfolgston).not.toHaveBeenCalled();
	expect(snackbars.addToast, 'der Grund stünde doppelt da').not.toHaveBeenCalled();
}

describe('Theke: ein Scan, dessen Nummer niemand kennt', () => {
	it.each([
		['eine Nummer ohne Vorsilbe', '99999', [], 'Nummer „99999“ wurde nicht gefunden'],
		[
			'eine Nummer, deren Ziffern in einer ISBN stehen',
			'52220',
			[MOMO],
			'Nummer „52220“ wurde nicht gefunden'
		],
		[
			'ein altes Etikett: genannt wird die Nummer, die darauf gedruckt ist',
			'7688700012351',
			[],
			'Nummer „76887“ wurde nicht gefunden'
		],
		['ein alter Ausweis', 'B12345678901', [], 'Nummer „B12345678901“ wurde nicht gefunden'],
		[
			'der Strichcode des Verlags auf einem Buch aus dem Bestand',
			'9783522202558',
			[MOMO],
			'„9783522202558“ ist die ISBN vom Verlag. Scanne das Etikett der Bibliothek.'
		]
	])('%s: rot, Ton und Grund', async (_name, nummer, buecher, satz) => {
		server({ buecher });

		await scanne(nummer);

		erwarteFehler(satz);
		expect(theke.eingabe, 'der nächste Scan hinge an der alten Nummer').toBe('');
		expect(theke.suche.trefferlisteOffen).toBe(false);
		expect(apiFetch, 'ein Scan braucht keine Suche').not.toHaveBeenCalled();
	});

	it('auch über die Kamera und in der Schnellrückgabe, die an bleibt', async () => {
		theke.schalteSchnellrueckgabe(true);
		theke.eingabe = '99999';

		await theke.fuehreAktionAus(null, null);

		erwarteFehler('Nummer „99999“ wurde nicht gefunden');
		expect(theke.schnellrueckgabe).toBe(true);
	});

	it('der Leser davor bleibt geladen, und die wartenden Scans stehen als nicht gebucht da', async () => {
		server({ nummern: { 'B-1': { type: 'ausleihe', book: { titel: 'Momo' } } } });
		theke.aktiverLeser = MIA;

		const erster = scanne('99999');
		await Promise.all([erster, scanne('B-1')]);

		expect(gesendet()).toEqual(['99999']);
		expect(theke.aktiverLeser?.id).toBe('l-1');
		expect(theke.rueckmeldung.fehler).toBe(
			'Fehler: Nummer „99999“ wurde nicht gefunden · ' +
				'Gescannt und NICHT gebucht, bitte erneut scannen: „B-1“'
		);
	});

	it('ein gemerkter Ausweis bleibt nach einem unbekannten alten Ausweis', async () => {
		theke.offlineAusweis = 'S-10001';

		await scanne('B12345678901');

		expect(theke.offlineAusweis, 'das nächste Buch ginge ohne Person hinaus').toBe('S-10001');
	});
});

describe('Theke: Enter auf getipptem Text', () => {
	it('lässt Text und Trefferliste stehen, ohne Ton und ohne Meldung', async () => {
		server({ leser: [MIA, TOM], buecher: [MOMO] });
		await tippe('Muster');

		await enter();

		expect(theke.eingabe).toBe('Muster');
		expect(theke.suche.trefferlisteOffen).toBe(true);
		expect(theke.suche.trefferAnzahl).toBe(3);
		expect(spieleFehlerton).not.toHaveBeenCalled();
		expect(theke.rueckmeldung.fehler).toBe('');
		expect(snackbars.addToast).not.toHaveBeenCalled();
		expect(apiFetch, 'die Liste zum Text war schon da').toHaveBeenCalledTimes(1);
	});

	it('zeigt die Liste auch, wenn Enter schneller ist als die Suche', async () => {
		server({ leser: [MIA, TOM] });
		theke.eingabe = 'Muster';
		theke.suche.verarbeiteEingabe();

		await enter();

		expect(theke.suche.trefferAnzahl).toBe(2);
		expect(theke.suche.trefferlisteOffen).toBe(true);
		expect(theke.eingabe).toBe('Muster');
	});

	it.each([
		['wenn die Liste schon da ist', true],
		['wenn Enter schneller ist als die Suche', false]
	])('lädt den einen Leser, den sie zeigt, %s', async (_name, wartet) => {
		server({ leser: [MIA] });
		theke.eingabe = 'Muster';
		theke.suche.verarbeiteEingabe();
		if (wartet) await vi.advanceTimersByTimeAsync(150);

		await enter();

		expect(gesendet().at(-1)).toBe('leser:l-1');
		expect(theke.aktiverLeser?.id).toBe('l-1');
		expect(theke.eingabe).toBe('');
		expect(theke.suche.trefferlisteOffen).toBe(false);
	});

	it('sagt, wenn nichts passt, und lässt den Text zum Verbessern stehen', async () => {
		await tippe('Komissar');

		await enter();

		expect(snackbars.addToast).toHaveBeenCalledTimes(1);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Kein Leser und kein Buch passt zu „Komissar“',
			'warning'
		);
		expect(theke.rueckmeldung.wackelt).toBe(true);
		expect(theke.eingabe).toBe('Komissar');
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('sagt nicht „nichts passt“, wenn die Suche selbst scheitert', async () => {
		vi.mocked(apiFetch).mockImplementation(async () =>
			serverAntwort(500, { error: 'Ein interner Serverfehler ist aufgetreten' })
		);
		theke.eingabe = 'Muster';
		theke.suche.verarbeiteEingabe();

		await enter();

		expect(snackbars.addToast).toHaveBeenCalledTimes(1);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Ein interner Serverfehler ist aufgetreten',
			'error'
		);
	});

	it('sagt nichts mehr, wenn das Feld inzwischen geleert ist', async () => {
		vi.mocked(apiFetch).mockImplementation(async () => {
			theke.suche.leere();
			return serverAntwort(200, { students: [], books: [] });
		});
		theke.eingabe = 'Komissar';
		theke.suche.verarbeiteEingabe();

		await enter();

		expect(snackbars.addToast).not.toHaveBeenCalled();
		expect(theke.eingabe).toBe('');
	});

	it('öffnet zu einer getippten ISBN die Liste, ohne Fehler', async () => {
		server({ buecher: [MOMO] });
		await tippe('9783522202558');

		await enter();

		expect(theke.suche.trefferlisteOffen).toBe(true);
		expect(theke.eingabe).toBe('9783522202558');
		expect(theke.rueckmeldung.fehler).toBe('');
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	// Die Antwort auf das Getippte kommt, während der nächste Scan schon im Feld steht.
	it('lässt den nächsten Scan in Ruhe, der das Getippte schon ersetzt hat', async () => {
		server({ leser: [MIA, TOM] });
		await tippe('Muster');

		const antwort = enter();
		theke.eingabe = 'B-1';
		theke.suche.verarbeiteEingabe();
		await antwort;

		expect(theke.eingabe).toBe('B-1');
	});
});

describe('Theke: eine getippte Nummer', () => {
	it('bleibt bis zur Antwort stehen und ist danach weg', async () => {
		server({ nummern: { 51234: { type: 'ausleihe', book: { titel: 'Momo' } } } });
		await tippe('51234');

		const antwort = enter();
		expect(theke.eingabe).toBe('51234');
		await antwort;

		expect(theke.eingabe).toBe('');
	});

	// Die Suche findet auch einen Teil einer Ausweisnummer. Enter nähme den fremden Leser, und das
	// Buch, dessen Etikett sich nicht mehr scannen lässt, wäre nicht gebucht.
	it('gehört dem Buch, das sie trägt, auch wenn sie in der Ausweisnummer eines Lesers steht', async () => {
		server({
			nummern: { 51234: { type: 'rueckgabe', book: { titel: 'Momo' } } },
			leser: [{ ...MIA, barcode_id: 'B00512340000' }]
		});
		await tippe('51234');
		expect(theke.suche.trefferAnzahl, 'die Liste zeigt genau den fremden Leser').toBe(1);

		await enter();

		expect(gesendet()).toEqual(['51234']);
		expect(theke.aktiverLeser).toBeNull();
	});

	// Wer die Nummer vom Ausweis abtippt, lässt die Buchstaben davor gern weg. Die übrigen Treffer
	// enthalten die Ziffern nur zufällig: ein fremder Ausweis in seiner Nummer, ein Buch in seiner ISBN.
	it.each([
		['ohne Buchstaben', '10011', 'A-10011', [], []],
		[
			'neben zufälligen Treffern',
			'10011',
			'A-10011',
			[{ ...TOM, barcode_id: 'B31001145678' }],
			[MOMO]
		],
		['ein alter Ausweis', '12345678901', 'B12345678901', [], []],
		['klein geschrieben', 'b12345678901', 'B12345678901', [], []],
		['mit Leerzeichen', 'a 10011', 'A-10011', [], []]
	])(
		'lädt den Leser, dessen ganzer Ausweis sie ist: %s',
		async (_name, text, ausweis, andere, buecher) => {
			server({ leser: [...andere, { ...MIA, barcode_id: ausweis }], buecher });
			await tippe(text);

			await enter();

			expect(theke.aktiverLeser?.id).toBe('l-1');
			expect(spieleFehlerton).not.toHaveBeenCalled();
		}
	);

	// Das nächste Buch ginge sonst auf ein fremdes Kind, ohne Ton und ohne Meldung.
	it.each([
		['mitten darin', '29448', 'B74294487530'],
		['am Ende', '0011', 'A-10011'],
		['vor dem Zusatz einer Ersatznummer', '1234', 'A-1234-2']
	])('lädt niemanden, in dessen Ausweisnummer sie nur steckt: %s', async (_name, text, ausweis) => {
		server({ leser: [{ ...MIA, barcode_id: ausweis }] });
		await tippe(text);
		expect(theke.suche.trefferAnzahl, 'die Liste zeigt genau den fremden Leser').toBe(1);

		await enter();

		erwarteFehler(`Nummer „${text}“ wurde nicht gefunden`);
		expect(gesendet()).toEqual([text]);
		expect(theke.aktiverLeser).toBeNull();
		expect(theke.eingabe).toBe('');
		expect(theke.suche.trefferlisteOffen).toBe(false);
	});

	it('beendet die Schnellrückgabe nicht, wenn niemand sie trägt', async () => {
		server({ leser: [{ ...MIA, barcode_id: 'B74294487530' }] });
		theke.schalteSchnellrueckgabe(true);
		await tippe('29448');

		await enter();

		erwarteFehler('Nummer „29448“ wurde nicht gefunden');
		expect(theke.schnellrueckgabe).toBe(true);
	});

	it('lädt niemanden, wenn zwei Ausweise dieselbe Nummer hinter dem Buchstaben tragen', async () => {
		server({
			leser: [
				{ ...MIA, barcode_id: 'A-10011' },
				{ ...TOM, barcode_id: 'S-10011' }
			]
		});
		await tippe('10011');

		await enter();

		erwarteFehler('Nummer „10011“ wurde nicht gefunden');
		expect(theke.aktiverLeser).toBeNull();
	});

	// Ein Etikett ohne seinen Bindestrich, zwei Zahlen vom Aufdruck eines alten Ausweises, ein anderer
	// Buchstabe: keine reine Zahl, also eine Suche. Ihre Teile passen zufällig zu einem fremden Ausweis.
	it.each([
		['B10234', 'B10234567890'],
		['B 10234', 'B71023456789'],
		['0123 37', 'B01234567376'],
		['S 10011', 'A-10011']
	])(
		'„%s“ bleibt eine Suche, und Enter öffnet den fremden Ausweis nicht',
		async (text, ausweis) => {
			server({ leser: [{ ...MIA, barcode_id: ausweis }] });
			await tippe(text);

			await enter();

			expect(gesendet()).toEqual([text]);
			expect(theke.aktiverLeser).toBeNull();
			expect(theke.eingabe).toBe(text);
			expect(theke.suche.trefferlisteOffen).toBe(true);
		}
	);

	it('neben einem Namen grenzt sie nur ein, und der eine Leser ist gemeint', async () => {
		server({ leser: [{ ...MIA, barcode_id: 'A-10011' }] });
		await tippe('Muster 100');

		await enter();

		expect(theke.aktiverLeser?.id).toBe('l-1');
	});

	// Bliebe die Liste offen, läge sie über der Meldung. Ihre Bücher passen nur zufällig: Die Ziffern
	// stehen in ihrer ISBN.
	it.each([
		['ohne Treffer', []],
		['mit einer Liste anderer Bücher', [MOMO]]
	])('meldet sich, wenn niemand sie trägt, und die Liste ist zu, %s', async (_name, buecher) => {
		server({ buecher });
		await tippe('52220');

		await enter();

		erwarteFehler('Nummer „52220“ wurde nicht gefunden');
		expect(theke.eingabe).toBe('');
		expect(theke.suche.trefferlisteOffen).toBe(false);
	});
});

// Auf dem Etikett aus der bisherigen Bibliothekssoftware steht 76887, sein Strichcode ist
// 7688700012351. Getippt nennt die Liste das Buch, gebucht wird erst mit der Wahl: „1984“ kann auch
// ein Titel sein. Der Scan bucht wie bisher sofort.
describe('Theke: die gedruckte Nummer eines alten Etiketts', () => {
	const STRICHCODE = '7688700012351';
	const BUCH = { id: 'e-1', barcode: STRICHCODE, titel: 'Momo', autor: 'Michael Ende' };
	const AUSLEIHE = { type: 'ausleihe', student: MIA, book: { titel: 'Momo' } };

	beforeEach(() => {
		server({ nummern: { [STRICHCODE]: AUSLEIHE }, exemplare: [BUCH] });
		theke.aktiverLeser = MIA;
	});

	it.each([
		['wenn die Liste schon da ist', true],
		['wenn Enter schneller ist als die Suche', false]
	])('zeigt das Buch und bucht auch beim zweiten Enter nichts, %s', async (_name, wartet) => {
		theke.eingabe = '76887';
		theke.suche.verarbeiteEingabe();
		if (wartet) await vi.advanceTimersByTimeAsync(150);

		await enter();
		await enter();

		expect(gesendet()).toEqual(['76887', '76887']);
		expect(theke.suche.trefferlisteOffen).toBe(true);
		expect(theke.suche.trefferAnzahl).toBe(1);
		expect(theke.suche.markierterTreffer, 'das nächste Enter nähme den Treffer').toBe(-1);
		expect(theke.eingabe).toBe('76887');
		expect(theke.rueckmeldung.fehler).toBe('');
		expect(spieleFehlerton).not.toHaveBeenCalled();
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('bucht das gewählte Buch wie der Scan seines Etiketts und lädt die Akte neu', async () => {
		const ladeAkteNeu = vi.fn();
		await tippe('76887');

		theke.suche.waehleTreffer(0, vi.fn(), ladeAkteNeu);
		expect(theke.suche.trefferlisteOffen, 'offen bis zur Antwort des Servers').toBe(false);
		await vi.advanceTimersByTimeAsync(0);
		const gewaehlt = vi.mocked(apiClient.post).mock.lastCall;

		expect(theke.eingabe).toBe('');
		expect(theke.suche.trefferlisteOffen).toBe(false);
		expect(ladeAkteNeu).toHaveBeenCalledTimes(1);
		expect(spieleErfolgston).toHaveBeenCalledTimes(1);

		await scanne(STRICHCODE);
		const gescannt = vi.mocked(apiClient.post).mock.lastCall;
		const ohneKennung = (/** @type {any} */ aufruf) => ({ ...aufruf?.[1], idempotency_key: '' });
		expect(ohneKennung(gewaehlt)).toEqual(ohneKennung(gescannt));
		expect(ohneKennung(gewaehlt)).toMatchObject({ query: STRICHCODE });
	});

	it('zählt Leser und Titel hinter dem Buch weiter', async () => {
		server({ leser: [{ ...TOM, barcode_id: 'A-768871' }], buecher: [MOMO], exemplare: [BUCH] });
		const oeffneTitel = vi.fn();

		await tippe('76887');
		theke.suche.waehleTreffer(2, oeffneTitel);
		expect(oeffneTitel).toHaveBeenCalledWith(MOMO);

		await tippe('76887');
		theke.suche.waehleTreffer(1, oeffneTitel);
		await vi.advanceTimersByTimeAsync(0);
		expect(gesendet()).toEqual(['leser:l-2']);
	});

	it('öffnet weiter den Leser, dessen ganze Ausweisnummer sie ist', async () => {
		theke.aktiverLeser = null;
		server({ leser: [{ ...TOM, barcode_id: 'A-76887' }], exemplare: [BUCH] });
		await tippe('76887');

		await enter();

		expect(gesendet()).toEqual(['76887', 'leser:l-2']);
		expect(theke.aktiverLeser).toMatchObject({ id: 'l-2' });
	});

	it('der Balken nennt sie auch, wenn der Server den Scan nicht bucht', async () => {
		vi.mocked(apiClient.post).mockImplementation(async () =>
			serverAntwort(500, { error: 'Interner Serverfehler' })
		);

		await Promise.all([scanne(STRICHCODE), scanne('9152400012358')]);

		expect(theke.rueckmeldung.fehler).toBe(
			'Fehler bei „76887“: Interner Serverfehler · ' +
				'Gescannt und NICHT gebucht, bitte erneut scannen: „91524“'
		);
	});

	it('eine ISBN vom Verlag nennt der Balken ganz', async () => {
		vi.mocked(apiClient.post).mockImplementation(async () =>
			serverAntwort(500, { error: 'Interner Serverfehler' })
		);

		await Promise.all([scanne('9783100012357'), scanne('9783100012357'), scanne(STRICHCODE)]);

		expect(theke.rueckmeldung.fehler).toMatch(/^Fehler bei „9783100012357“/);
		expect(theke.rueckmeldung.fehler).not.toContain('„97831“');
	});

	it('ein Scan der bloßen Nummer sucht nicht, er scheitert mit Ton und Grund', async () => {
		await scanne('76887');

		erwarteFehler('Nummer „76887“ wurde nicht gefunden');
		expect(apiFetch).not.toHaveBeenCalled();
		expect(theke.suche.trefferlisteOffen).toBe(false);
	});
});
