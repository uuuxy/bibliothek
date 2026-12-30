import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import 'fake-indexeddb/auto';

// Ein Handscanner wartet nicht auf die Antwort. Ein Scan, der eintrifft, solange die vorige
// Buchung läuft, wird eingereiht und danach gebucht; verworfen bliebe er unbemerkt, in der
// Schnellrückgabe bliebe das Buch verliehen. Dieselbe Nummer noch
// einmal fällt weg wie bisher: Gebucht gäbe sie das eben geliehene Buch gleich zurück.
//
// Weiter geht die Reihe nur nach einer glatten Buchung. Sonst wird, was wartet, nicht
// gebucht und im Banner genannt: Nach einem gescheiterten Ausweis gingen die Bücher an den
// Leser davor.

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
vi.mock('./buchBarcodes.svelte.js', () => ({
	buchBarcodes: {
		istBuch: () => false,
		bereitstellen: vi.fn(),
		laden: vi.fn(),
		auffrischen: vi.fn(),
		anzahl: 0,
		geholtAm: 0
	}
}));

import { apiClient } from '../apiFetch.js';
import { spieleFehlerton } from '../utils/audio.js';
import { snackbars } from './snackbars.svelte.js';
import { erzeugeOmniboxStore } from './omnibox.svelte.js';
import { uiStore } from './uiStore.svelte.js';
import { leseAktivitaet } from './fensterSignale.js';
import { ladeWarteschlange, dequeueOfflineAction } from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';

const MIA = { id: 'leser-1', art: 'schueler', vorname: 'Mia', nachname: 'Muster', klasse: '07B' };
const TOM = { id: 'leser-2', art: 'schueler', vorname: 'Tom', nachname: 'Test', klasse: '07B' };
const BUCH = { titel: 'Natura 2' };

/** @param {Record<string, unknown>} data @returns {any} */
const antwort = (data) => ({ ok: true, status: 200, json: async () => data });
/** @param {string} text @param {number} [status] @param {Record<string, string>} [kopf] @returns {any} */
const ablehnung = (text, status = 409, kopf = {}) => ({
	ok: false,
	status,
	headers: new Headers(kopf),
	text: async () => JSON.stringify({ error: text })
});
const AUSLEIHE = antwort({ type: 'ausleihe', book: BUCH });
const RUECKGABE = antwort({ type: 'rueckgabe', book: BUCH, student: MIA });

/** @type {ReturnType<typeof erzeugeOmniboxStore>[]} */
const stores = [];
function neueTheke() {
	const store = erzeugeOmniboxStore();
	stores.push(store);
	return store;
}
// Ein Zeitgeber, der die Datei überlebt, reißt den ganzen Lauf (omniboxZeitgeber.test.js).
afterEach(() => {
	while (stores.length) stores.pop()?.stoppeZeitgeber();
	vi.useRealTimers();
});
beforeEach(async () => {
	vi.clearAllMocks();
	for (const eintrag of await ladeWarteschlange()) await dequeueOfflineAction(eintrag.id);
	await offlineSync.zaehleNeu();
});

/** Scannt, ohne auf die Buchung zu warten. @param {ReturnType<typeof erzeugeOmniboxStore>} store @param {string} code */
function scanne(store, code) {
	store.eingabe = code;
	return store.fuehreAktionAus(null, null);
}

/**
 * Die nächste Buchung bleibt offen, bis der Test sie beantwortet.
 * @returns {{ beantworte: (antwort: any) => void, scheitere: (grund: Error) => void }}
 */
function haltendeBuchung() {
	/** @type {(antwort: any) => void} */
	let beantworte = () => {};
	/** @type {(grund: Error) => void} */
	let scheitere = () => {};
	vi.mocked(apiClient.post).mockImplementationOnce(
		() =>
			new Promise((ja, nein) => {
				beantworte = ja;
				scheitere = nein;
			})
	);
	return {
		beantworte: (a) => beantworte(a),
		scheitere: (g) => scheitere(g)
	};
}

/** Die Nummern aller Anfragen an die Buchungstür, in ihrer Reihenfolge. */
const gebuchteNummern = () =>
	vi.mocked(apiClient.post).mock.calls.map((aufruf) => /** @type {any} */ (aufruf[1]).query);
/** Der Rumpf der Anfrage mit dieser Nummer. @param {string} nummer @returns {any} */
const anfrage = (nummer) =>
	vi.mocked(apiClient.post).mock.calls.find((a) => /** @type {any} */ (a[1]).query === nummer)?.[1];

describe('Scan während der laufenden Buchung', () => {
	it('bucht ihn danach, mit dem Leser, den der Scan davor geladen hat', async () => {
		const theke = neueTheke();
		const ausweis = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);

		const erster = scanne(theke, 'A-1');
		const zweiter = scanne(theke, 'B-1');
		const dritter = scanne(theke, 'B-2');
		expect(gebuchteNummern(), 'vor der Antwort geht nur der erste Scan hinaus').toEqual(['A-1']);
		expect(theke.eingabe, 'das Feld ist frei für den nächsten Scan').toBe('');

		ausweis.beantworte(antwort({ type: 'student', student: MIA }));
		await Promise.all([erster, zweiter, dritter]);

		expect(gebuchteNummern()).toEqual(['A-1', 'B-1', 'B-2']);
		expect(anfrage('B-1').active_leser_id, 'das Buch geht an den Leser des Ausweises').toBe(
			'leser-1'
		);
		expect(anfrage('B-2').active_leser_id).toBe('leser-1');
		expect(anfrage('B-1').idempotency_key).not.toBe(anfrage('B-2').idempotency_key);
		expect(theke.rueckmeldung.fehler).toBe('');
	});

	it('nimmt in der Schnellrückgabe jedes Buch des Stapels zurück', async () => {
		const theke = neueTheke();
		theke.schalteSchnellrueckgabe(true);
		const erstes = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(RUECKGABE);

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		scanne(theke, 'B-3');
		erstes.beantworte(RUECKGABE);
		await laeuft;

		expect(gebuchteNummern()).toEqual(['B-1', 'B-2', 'B-3']);
		expect(anfrage('B-3').active_leser_id, 'mit Leser liehe der Server aus').toBeUndefined();
		expect(theke.aktiverLeser).toBeNull();
	});

	it('geht ohne offene Akte weiter, wenn ein abgeschriebenes Buch im Stapel lag', async () => {
		const theke = neueTheke();
		theke.schalteSchnellrueckgabe(true);
		const erstes = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(RUECKGABE);

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		erstes.beantworte(antwort({ type: 'info', book: BUCH, message: 'Buch reaktiviert' }));
		await laeuft;

		expect(gebuchteNummern()).toEqual(['B-1', 'B-2']);
		expect(theke.rueckmeldung.fehler).toBe('');
	});

	it('verwirft dieselbe Nummer, solange sie gebucht wird', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-1');
		scanne(theke, 'b-1');
		buch.beantworte(AUSLEIHE);
		await laeuft;

		expect(gebuchteNummern(), 'der Doppelscan gäbe das Buch gleich wieder zurück').toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe('');
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});

	it('verwirft dieselbe Nummer auch, solange sie noch wartet', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const erstes = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		scanne(theke, 'B-2');
		erstes.beantworte(AUSLEIHE);
		await laeuft;

		expect(gebuchteNummern()).toEqual(['B-1', 'B-2']);
	});

	it('bucht dieselbe Nummer wieder, sobald sie gebucht ist', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);

		await scanne(theke, 'B-1');
		await scanne(theke, 'B-1');

		expect(gebuchteNummern(), 'der zweite Scan von Hand ist gewollt').toEqual(['B-1', 'B-1']);
	});

	it('lässt das Scanfeld bereit, solange gebucht wird', async () => {
		const theke = neueTheke();
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		expect(theke.scanfeldBereit(), 'gesperrt ginge der nächste Scan verloren').toBe(true);
		buch.beantworte(RUECKGABE);
		await laeuft;
	});

	// Die Antwort auf die laufende Ausleihe muss die Theke auch dann noch erreichen.
	it('nennt in der Meldung den Leser, auch wenn sein Konto inzwischen zu ist', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();
		const laeuft = scanne(theke, 'B-1');
		theke.aktiverLeser = null;
		buch.beantworte(antwort({ type: 'ausleihe', book: BUCH, student: MIA }));
		await laeuft;
		expect(snackbars.addToast).toHaveBeenCalledWith('„Natura 2“ ausgeliehen an Mia', 'success');
	});

	it('bleibt eine Reihe, auch wenn die Theke währenddessen neu geöffnet wird', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const erstes = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);

		const laeuft = scanne(theke, 'B-1');
		// Der Wechsel zur Ausleihe gibt dem Feld den Fokus; die Buchung läuft weiter.
		uiStore.beimWechselZurTheke?.();
		scanne(theke, 'B-2');
		expect(gebuchteNummern(), 'zwei Buchungen zugleich').toEqual(['B-1']);

		erstes.beantworte(AUSLEIHE);
		await laeuft;
		expect(gebuchteNummern()).toEqual(['B-1', 'B-2']);
	});
});

describe('Die Reihe hält an, und was wartet, wird genannt', () => {
	/** Was das Banner über nicht gebuchte Scans sagt. @param {string[]} nummern */
	const genannt = (nummern) =>
		`Gescannt und NICHT gebucht, bitte erneut scannen: ${nummern.map((n) => `„${n}“`).join(', ')}`;

	it('nach einem gescheiterten Scan: Das Buch geht nicht an den Leser davor', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = TOM;
		const ausweis = haltendeBuchung();

		const laeuft = scanne(theke, 'A-9');
		scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		ausweis.beantworte(ablehnung('Ausweis A-9 ist nicht registriert', 404));
		await laeuft;

		expect(gebuchteNummern(), 'ein Buch ist an Tom gegangen').toEqual(['A-9']);
		expect(theke.rueckmeldung.fehler).toBe(
			`Fehler: Ausweis A-9 ist nicht registriert · ${genannt(['B-1', 'B-2'])}`
		);
		expect(spieleFehlerton, 'wer nicht hinsieht, hört es').toHaveBeenCalled();
		expect(theke.rueckmeldung.bildschirmLeuchten).toBe('error');
		expect(theke.rueckmeldung.randLeuchten).toBe('red');
	});

	// Ein Serverfehler nennt keine Nummer: Wer nur die Liste nachscannt, ließe das gescheiterte Buch
	// ungebucht mitgehen, und nach einem Ausweis gingen die Bücher an Tom.
	it.each([
		['ein Buch', 'B-1'],
		['ein Ausweis', 'A-9']
	])('der Grund nennt auch den gescheiterten Scan: %s', async (_, nummer) => {
		const theke = neueTheke();
		theke.aktiverLeser = TOM;
		const buchung = haltendeBuchung();

		const laeuft = scanne(theke, nummer);
		scanne(theke, 'B-2');
		buchung.beantworte(ablehnung('Interner Serverfehler', 500));
		await laeuft;

		expect(theke.rueckmeldung.fehler).toBe(
			`Fehler bei „${nummer}“: Interner Serverfehler · ${genannt(['B-2'])}`
		);
	});

	it('nach einer Sperre: Die Rückfrage entscheidet ein Mensch', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		// Der nächste Scan ist halb getippt, als die Rückfrage aufgeht.
		theke.eingabe = 'B-3';
		buch.beantworte(ablehnung('Mia hat überfällige Medien.', 403, { 'X-Sperre': 'uebergehbar' }));
		await laeuft;

		expect(theke.sperrHinweis?.query).toBe('B-1');
		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
		expect(theke.eingabe, 'der Rest stünde vor dem übernächsten Scan').toBe('');
		expect(theke.scanfeldBereit(), 'die Rückfrage behält die Tastatur').toBe(false);
	});

	it.each([
		['auch wenn die Rückgabe gebucht ist', { type: 'rueckgabe', student: MIA }],
		['wenn das Buch aus dem Regal kam', { type: 'abholfach' }]
	])('nach einer Vormerkung, %s', async (_, daten) => {
		const theke = neueTheke();
		theke.schalteSchnellrueckgabe(true);
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		buch.beantworte(antwort({ book: BUCH, has_vormerkung: true, ...daten }));
		await laeuft;

		expect(theke.vormerkungHinweis).not.toBeNull();
		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
	});

	it.each([
		['einer Fremdrückgabe', { type: 'rueckgabe', fremdrueckgabe: true, vorbesitzer: TOM }],
		['der Rückkehr eines abgeschriebenen Buchs', { type: 'info', message: 'Buch reaktiviert' }],
		[
			'einem Buch, das für ein anderes Kind zurückliegt',
			{ type: 'abholfach', has_vormerkung: true }
		]
	])('nach %s: Ihre Hinweiszeile bleibt stehen', async (_, daten) => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		buch.beantworte(antwort({ book: BUCH, ...daten }));
		await laeuft;

		expect(theke.nichtAusgeliehen, 'der wartende Scan nähme die Zeile weg').not.toBeNull();
		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
	});

	it('nach einem Hinweis auf eine andere Auflage', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();
		const hinweis = {
			klasse: '07B',
			auflage: '3. Aufl.',
			andere: [{ auflage: '4. Aufl.', kinder: 12 }]
		};

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		buch.beantworte(antwort({ type: 'ausleihe', book: BUCH, auflagen_hinweis: hinweis }));
		await laeuft;

		expect(theke.ausgabeHinweise.map((/** @type {any} */ h) => h.art)).toEqual(['auflagen']);
		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
	});

	// Beide stehen über dem Konto und bleiben beim nächsten Scan: Die Ausleihe ist richtig.
	it.each([
		['auf ein reserviertes Exemplar', { regalfreigabe_barcode: 'B-9' }, 'reserviert'],
		['am Buch', { book: { ...BUCH, id: 'ex-1', hinweis: '1 CD' } }, 'hinweis']
	])('nicht nach dem Hinweis %s', async (_, daten, art) => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		buch.beantworte(antwort({ type: 'ausleihe', book: BUCH, ...daten }));
		await laeuft;

		expect(theke.ausgabeHinweise.map((/** @type {any} */ h) => h.art)).toEqual([art]);
		expect(gebuchteNummern()).toEqual(['B-1', 'B-2']);
	});

	it('wenn der Leser von außen weggenommen wird (Escape, Akte schließen, Theke leeren)', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		theke.aktiverLeser = null;
		expect(theke.rueckmeldung.fehler, 'sofort, nicht erst nach der Antwort').toBe(genannt(['B-2']));

		buch.beantworte(AUSLEIHE);
		await laeuft;
		expect(gebuchteNummern(), 'das Buch wäre ohne Leser eine Rückgabe').toEqual(['B-1']);
		expect(anfrage('B-1').active_leser_id, 'der laufende Scan behält seine Absicht').toBe(
			'leser-1'
		);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
	});

	it('wenn die Schnellrückgabe umgeschaltet wird', async () => {
		const theke = neueTheke();
		theke.schalteSchnellrueckgabe(true);
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		theke.schalteSchnellrueckgabe(false);
		buch.beantworte(RUECKGABE);
		await laeuft;

		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toBe(genannt(['B-2']));
	});

	it('nennt die Nummern mit dem Grund, bis sie nachgescannt sind, auch nach einer Stunde', async () => {
		vi.useFakeTimers();
		const theke = neueTheke();
		theke.aktiverLeser = TOM;
		const ausweis = haltendeBuchung();

		const laeuft = scanne(theke, 'A-9');
		scanne(theke, 'B-1');
		ausweis.beantworte(ablehnung('Ausweis A-9 ist nicht registriert', 404));
		await laeuft;
		const stehtDa = `Fehler: Ausweis A-9 ist nicht registriert · ${genannt(['B-1'])}`;
		expect(theke.rueckmeldung.fehler).toBe(stehtDa);

		await vi.advanceTimersByTimeAsync(3_600_000);
		expect(theke.rueckmeldung.fehler, 'ohne den Grund ist das Konto davor nicht zu sehen').toBe(
			stehtDa
		);

		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);
		await scanne(theke, 'B-1');
		expect(theke.rueckmeldung.fehler).toBe('');
	});

	it('nach einem unerwarteten Abbruch: Die Theke bucht danach wieder', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const fehler = vi.spyOn(console, 'error').mockImplementation(() => {});
		vi.spyOn(crypto, 'randomUUID').mockImplementationOnce(() => {
			throw new Error('kein Zufall');
		});

		await scanne(theke, 'B-1');
		expect(theke.rueckmeldung.fehler).toBe('Fehler: kein Zufall');
		expect(gebuchteNummern()).toEqual([]);
		fehler.mockRestore();

		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);
		await scanne(theke, 'B-2');
		expect(gebuchteNummern()).toEqual(['B-2']);
	});
});

// Nachgescannt bucht ein Buch auf das Konto, das gerade offen ist. Die Nummern dürfen also weder
// vor dem Nachscannen verschwinden noch am nächsten Konto stehen bleiben.
describe('Die Nummern im Banner bleiben, bis sie nachgescannt sind oder das Konto wechselt', () => {
	const GRUND = 'Fehler: B-1 ist unbekannt';
	/** @param {any} leser */
	const ausweis = (leser) => antwort({ type: 'student', student: leser });
	/** Das Banner mit dem Grund und diesen Nummern. @param {...string} nummern */
	const banner = (...nummern) =>
		`${GRUND} · Gescannt und NICHT gebucht, bitte erneut scannen: ${nummern.map((n) => `„${n}“`).join(', ')}`;

	/** B-1 scheitert, was dahinter gescannt wurde, steht im Banner. @param {any} leser @param {...string} dahinter */
	async function thekeMitNummern(leser, ...dahinter) {
		const theke = neueTheke();
		theke.aktiverLeser = leser;
		const buch = haltendeBuchung();
		const laeuft = scanne(theke, 'B-1');
		for (const nummer of dahinter) scanne(theke, nummer);
		buch.beantworte(ablehnung('B-1 ist unbekannt', 404));
		await laeuft;
		expect(theke.rueckmeldung.fehler).toBe(banner(...dahinter));
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);
		return theke;
	}

	it('ein anderes Buch nimmt keine weg, das nachgescannte nur sich selbst', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2', 'B-3');
		await scanne(theke, 'B-9');
		expect(theke.rueckmeldung.fehler).toBe(banner('B-2', 'B-3'));
		await scanne(theke, 'B-2');
		expect(theke.rueckmeldung.fehler).toBe(banner('B-3'));
		await scanne(theke, 'B-3');
		expect(theke.rueckmeldung.fehler).toBe('');
	});

	it('die nachgescannte geht beim Scan, nicht erst nach der Antwort', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2', 'B-3');
		const buch = haltendeBuchung();
		const laeuft = scanne(theke, 'B-2');
		expect(theke.rueckmeldung.fehler, 'gebucht und noch genannt gäbe er das Buch zurück').toBe(
			banner('B-3')
		);
		buch.beantworte(AUSLEIHE);
		await laeuft;
	});

	it('ein anderer Ausweis nimmt sie mit, derselbe nicht', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2');
		vi.mocked(apiClient.post).mockResolvedValue(ausweis(MIA));
		await scanne(theke, 'A-1');
		expect(theke.rueckmeldung.fehler).toBe(banner('B-2'));

		vi.mocked(apiClient.post).mockResolvedValue(ausweis(TOM));
		await scanne(theke, 'A-2');
		expect(theke.aktiverLeser?.id).toBe(TOM.id);
		expect(theke.rueckmeldung.fehler, 'Mias Buch ginge an Tom').toBe('');
	});

	// Der Server sucht die genaue Nummer zuerst (internal/service/omnibox.go): „A-100037“ sieht aus
	// wie „A-10003“ mit Prüfzeichen und kann doch der Ausweis eines anderen Lesers sein.
	it('ein anderes Konto nimmt sie mit, auch wenn seine Nummer wie dieselbe Karte aussieht', async () => {
		const theke = await thekeMitNummern({ ...MIA, barcode_id: 'A-10003' }, 'B-2');
		vi.mocked(apiClient.post).mockResolvedValue(ausweis({ ...TOM, barcode_id: 'A-100037' }));
		await scanne(theke, 'A-100037');
		expect(theke.aktiverLeser?.id).toBe(TOM.id);
		expect(theke.rueckmeldung.fehler, 'Mias Buch ginge an Tom').toBe('');
	});

	it('ein Ausweis aus der Liste lässt stehen, was nach ihm gescannt wurde', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2', 'A-2', 'B-3');
		vi.mocked(apiClient.post).mockResolvedValue(ausweis(TOM));
		await scanne(theke, 'A-2');
		expect(theke.rueckmeldung.fehler, 'B-2 war für Mia, B-3 ist für Tom').toBe(banner('B-3'));
	});

	it.each([
		['der Ausweis', ausweis(MIA)],
		['die Rückgabe, die das Konto öffnet', RUECKGABE]
	])('war kein Konto offen, lässt %s sie stehen', async (_name, kontoGehtAuf) => {
		const theke = await thekeMitNummern(null, 'B-2');
		vi.mocked(apiClient.post).mockResolvedValue(kontoGehtAuf);
		await scanne(theke, 'X-1');
		expect(theke.aktiverLeser?.id).toBe(MIA.id);
		expect(theke.rueckmeldung.fehler).toBe(banner('B-2'));
	});

	it.each([[true], [false]])('die Schnellrückgabe umschalten (%s) nimmt sie mit', async (an) => {
		const theke = await thekeMitNummern(MIA, 'B-2');
		theke.schalteSchnellrueckgabe(an);
		expect(theke.rueckmeldung.fehler).toBe('');
	});

	it('Escape nimmt die alten mit und nennt, was es selbst verwirft', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2');
		const laufend = haltendeBuchung();
		const laeuft = scanne(theke, 'A-2');
		scanne(theke, 'B-2');
		theke.escapeGedrueckt();
		theke.aktiverLeser = null;
		const verworfen = 'Gescannt und NICHT gebucht, bitte erneut scannen: „B-2“';
		expect(theke.rueckmeldung.fehler).toBe(verworfen);

		laufend.beantworte(ausweis(TOM));
		await laeuft;
		expect(theke.aktiverLeser, 'Escape kam vor der Antwort').toBeNull();
		expect(theke.rueckmeldung.fehler, 'die Antwort nähme B-2 gleich wieder weg').toBe(verworfen);
	});

	// Ein Ausweis, der beim Schließen des Kontos noch unterwegs ist, öffnet danach keines und wird
	// ohne Netz nicht gemerkt: Das nächste Buch ginge sonst an ihn. Die Antwort auf ein Buch kommt
	// an (a16cf8760).
	it.each([
		['Escape', (/** @type {any} */ t) => (t.escapeGedrueckt(), (t.aktiverLeser = null))],
		['„Akte schließen“', (/** @type {any} */ t) => (t.aktiverLeser = null)],
		['der Schnellrückgabe', (/** @type {any} */ t) => t.schalteSchnellrueckgabe(true)]
	])('nach %s öffnet ein Ausweis unterwegs kein Konto, auch ohne Netz', async (_n, schliesse) => {
		for (const netz of [true, false]) {
			const theke = neueTheke();
			theke.aktiverLeser = MIA;
			const laufend = haltendeBuchung();
			const laeuft = scanne(theke, 'A-2');
			schliesse(theke);
			if (netz) laufend.beantworte(ausweis(TOM));
			else laufend.scheitere(new TypeError('Failed to fetch'));
			await laeuft;
			expect(theke.aktiverLeser, netz ? 'mit Netz' : 'ohne Netz').toBeNull();
			expect(theke.offlineAusweis, 'das nächste Buch ginge an A-2').toBe('');
		}
	});

	it('eine Nummer, die wieder wartete, steht nur einmal da', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2', 'B-3');
		const buch = haltendeBuchung();
		const laeuft = scanne(theke, 'B-2');
		scanne(theke, 'B-3');
		buch.beantworte(ablehnung('B-2 ist gesperrt'));
		await laeuft;
		expect(theke.rueckmeldung.fehler).toBe(
			'Fehler: B-2 ist gesperrt · Gescannt und NICHT gebucht, bitte erneut scannen: „B-3“'
		);
	});

	it('eine Nummer, die im Wechsel wieder verworfen wird, bleibt genannt', async () => {
		const theke = await thekeMitNummern(MIA, 'B-2');
		const laufend = haltendeBuchung();
		const laeuft = scanne(theke, 'A-2');
		scanne(theke, 'B-2');
		// Während der Ausweis unterwegs ist, hält Ungespeichertes die Reihe an.
		uiStore.verlassenSperre = () => true;
		laufend.beantworte(ausweis(TOM));
		await laeuft;
		uiStore.verlassenSperre = null;
		expect(theke.rueckmeldung.fehler).toContain('bitte erneut scannen: „B-2“');
	});

	describe('ohne Netz', () => {
		const netzWeg = () =>
			vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));

		it('nimmt ein anderer gemerkter Ausweis sie mit, derselbe nicht', async () => {
			const theke = neueTheke();
			theke.offlineAusweis = 'A-10001';
			theke.rueckmeldung.nenneNichtGebucht(['B-2']);
			netzWeg();
			await scanne(theke, 'A-10001');
			expect(theke.rueckmeldung.fehler).toContain('erneut scannen: „B-2“');
			await scanne(theke, 'A-10002');
			expect(theke.offlineAusweis).toBe('A-10002');
			expect(theke.rueckmeldung.fehler).toBe('');
		});

		it.each([
			['ohne Ausweisnummer', MIA],
			['mit leerer Ausweisnummer', { ...MIA, barcode_id: null }]
		])('nimmt ein gemerkter Ausweis die Nummern des geladenen Lesers %s mit', async (_n, leser) => {
			const theke = await thekeMitNummern(leser, 'B-2');
			netzWeg();
			await scanne(theke, 'A-10002');
			expect(theke.aktiverLeser).toBeNull();
			expect(theke.rueckmeldung.fehler).toBe('');
		});

		// Das Netz fiel weg, nachdem Mias Konto geladen war.
		it('lässt ihr eigener Ausweis die Nummern des geladenen Lesers stehen', async () => {
			const theke = await thekeMitNummern({ ...MIA, barcode_id: 'A-10001' }, 'B-2');
			netzWeg();
			await scanne(theke, 'A-10001');
			expect(theke.offlineAusweis).toBe('A-10001');
			expect(theke.rueckmeldung.fehler).toContain('erneut scannen: „B-2“');
			await scanne(theke, 'A-10002');
			expect(theke.rueckmeldung.fehler).toBe('');
		});

		// Das Netz kam zurück, und derselbe Ausweis lädt jetzt sein Konto.
		it.each([
			['lässt der gemerkte Ausweis sie stehen, wenn er sein Konto lädt', 'A-10001', MIA, true],
			['nimmt ein anderer Ausweis sie mit', 'A-10002', TOM, false]
		])('%s', async (_name, nummer, leser, bleibt) => {
			const theke = neueTheke();
			theke.offlineAusweis = 'A-10001';
			theke.rueckmeldung.nenneNichtGebucht(['B-2']);
			vi.mocked(apiClient.post).mockResolvedValue(ausweis(leser));
			await scanne(theke, nummer);
			expect(theke.aktiverLeser?.id).toBe(leser.id);
			expect(theke.offlineAusweis).toBe('');
			expect(theke.rueckmeldung.fehler.includes('erneut scannen: „B-2“')).toBe(bleibt);
		});

		// Eine alte Karte in Code 39 liefert ihr Prüfzeichen mit, „A-100037“ für „A-10003“.
		it('lässt dieselbe Karte mit Prüfzeichen die Nummern stehen, wenn das Netz wegfällt', async () => {
			const theke = await thekeMitNummern({ ...MIA, barcode_id: 'A-10003' }, 'B-2');
			netzWeg();
			await scanne(theke, 'A-100037');
			expect(theke.rueckmeldung.fehler).toContain('erneut scannen: „B-2“');
		});

		it('lässt dieselbe Karte ohne Prüfzeichen die Nummern stehen, wenn das Netz zurück ist', async () => {
			const theke = neueTheke();
			theke.offlineAusweis = 'A-100037';
			theke.rueckmeldung.nenneNichtGebucht(['B-2']);
			vi.mocked(apiClient.post).mockResolvedValue(ausweis({ ...MIA, barcode_id: 'A-10003' }));
			await scanne(theke, 'A-10003');
			expect(theke.aktiverLeser?.id).toBe(MIA.id);
			expect(theke.rueckmeldung.fehler).toContain('erneut scannen: „B-2“');
		});

		it('nimmt ein unklarer Scan, der das Konto schließt, sie mit', async () => {
			const theke = await thekeMitNummern(MIA, 'B-2');
			netzWeg();
			await scanne(theke, 'XYZ-7');
			expect(theke.aktiverLeser).toBeNull();
			expect(theke.rueckmeldung.fehler).not.toContain('B-2');
		});

		it('bleiben sie, wenn nur der gemerkte Ausweis aufgelöst wird', async () => {
			const theke = await thekeMitNummern(null, 'B-2');
			theke.offlineAusweis = 'A-10001';
			vi.mocked(apiClient.post).mockResolvedValueOnce(ausweis(MIA));
			await scanne(theke, 'B-9');
			expect(theke.aktiverLeser?.id).toBe(MIA.id);
			expect(theke.rueckmeldung.fehler).toBe(banner('B-2'));
		});

		// Ein unbekannter Ausweis lädt kein Konto: Der gemerkte bleibt wie online das Konto davor.
		it('bleiben sie nach einem unbekannten Ausweis, und der nächste nimmt sie mit', async () => {
			const theke = neueTheke();
			theke.offlineAusweis = 'A-10001';
			theke.rueckmeldung.nenneNichtGebucht(['B-2']);
			vi.mocked(apiClient.post).mockResolvedValue(ablehnung('Unbekannter Barcode', 404));
			await scanne(theke, 'A-99999');
			expect(theke.offlineAusweis).toBe('A-10001');
			expect(theke.rueckmeldung.fehler).toContain('erneut scannen: „B-2“');

			vi.mocked(apiClient.post).mockResolvedValue(ausweis(TOM));
			await scanne(theke, 'A-10002');
			expect(theke.aktiverLeser?.id).toBe(TOM.id);
			expect(theke.rueckmeldung.fehler, 'Mias Buch ginge an Tom').toBe('');
		});
	});
});

describe('Ohne Netz', () => {
	it('legt jedes Buch der Reihe ab, mit dem Ausweis, der davor gemerkt wurde', async () => {
		const theke = neueTheke();
		const ausweis = haltendeBuchung();
		vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));

		const laeuft = scanne(theke, 'A-10001');
		scanne(theke, 'B-1');
		scanne(theke, 'B-2');
		ausweis.scheitere(new TypeError('Failed to fetch'));
		await laeuft;

		expect(theke.offlineAusweis).toBe('A-10001');
		const abgelegt = (await ladeWarteschlange()).map(
			(e) => `${e.barcode} ${e.art} ${e.ausweis_barcode}`
		);
		expect(abgelegt.toSorted()).toEqual(['B-1 ausleihe A-10001', 'B-2 ausleihe A-10001']);
		expect(theke.rueckmeldung.fehler).toBe('');
	});
});

// Eine Sperre, die ohne den Server noch aussteht, entfällt für den, der scannt
// (leerlaufSperre.svelte.js). Dafür zählt der Scan selbst, nicht, was aus ihm wird.
describe('Jeder Scan ist als Bedienung vermerkt', () => {
	/** @param {() => void} scan */
	function vermerkt(scan) {
		localStorage.removeItem('bibliothek.aktivitaet');
		scan();
		return leseAktivitaet() > 0;
	}
	afterEach(() => {
		uiStore.verlassenSperre = null;
	});

	it('gebucht, wartend, ohne Server und bei Ungespeichertem', async () => {
		const theke = neueTheke();
		const ausweis = haltendeBuchung();
		vi.mocked(apiClient.post).mockRejectedValue(new TypeError('Failed to fetch'));
		/** @type {Promise<unknown>} */
		let laeuft = Promise.resolve();

		expect(
			vermerkt(() => (laeuft = scanne(theke, 'A-10001'))),
			'der erste'
		).toBe(true);
		expect(
			vermerkt(() => scanne(theke, 'B-1')),
			'er wartet auf den ersten'
		).toBe(true);
		ausweis.scheitere(new TypeError('Failed to fetch'));
		await laeuft;
		expect(
			vermerkt(() => (laeuft = scanne(theke, 'B-2'))),
			'der Server ist weg'
		).toBe(true);
		await laeuft;
		uiStore.verlassenSperre = () => true;
		expect(
			vermerkt(() => scanne(theke, 'B-3')),
			'gebucht wird er nicht'
		).toBe(true);
	});
});

// Der Scan kommt, wenn die Rückfrage schon offen ist: Die Tasten der Theke fangen ihn ab
// (scanOhneFokus.js) und melden ihn hier.
describe('Ein Scan bei offener Rückfrage', () => {
	it.each([
		['Sperre', { sperrHinweis: { message: 'Mia ist gesperrt.', query: 'B-1', art: 'leser' } }],
		['Vormerkung', { vormerkungHinweis: { titel: 'Natura 2', user: 'Tom Test' } }],
		['Zubehör', { prueflisteAnfrage: { query: 'G-1', geraet: { modellname: 'Tablet' } } }]
	])('%s: rot und Fehlerton, gebucht wird nichts, sie bleibt offen', (_name, zustand) => {
		const theke = neueTheke();
		expect(theke.rueckfrageOffen()).toBe(false);
		Object.assign(theke, zustand);
		expect(theke.rueckfrageOffen()).toBe(true);

		theke.scanBeiRueckfrage();

		expect(spieleFehlerton, 'wer auf das Buch sieht, hört es').toHaveBeenCalledTimes(1);
		expect(theke.rueckmeldung.bildschirmLeuchten).toBe('error');
		expect(apiClient.post).not.toHaveBeenCalled();
		expect(theke.rueckfrageOffen(), 'ein Mensch beantwortet sie').toBe(true);
	});
});

// Hält die Akte Ungespeichertes („Stammdaten bearbeiten" an der Theke), bucht die Theke nichts:
// Ein Ausweis wechselte den Leser, und die Eingaben wären weg.
describe('Bei Ungespeichertem in der Akte', () => {
	afterEach(() => {
		uiStore.verlassenSperre = null;
	});

	it('geht kein Scan hinaus, und das Banner sagt warum', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		uiStore.verlassenSperre = () => true;

		await scanne(theke, 'S-2');
		await scanne(theke, 'B-1');

		expect(apiClient.post).not.toHaveBeenCalled();
		expect(theke.aktiverLeser?.id, 'der Leser bleibt').toBe('leser-1');
		expect(theke.eingabe).toBe('');
		expect(theke.rueckmeldung.fehler).toBe(
			'Nicht gebucht: Erst die Eingaben in der Maske speichern oder verwerfen, dann erneut scannen'
		);
		expect(spieleFehlerton, 'wer auf das Buch sieht, hört es').toHaveBeenCalledTimes(2);
		expect(theke.rueckmeldung.bildschirmLeuchten).toBe('error');

		uiStore.verlassenSperre = () => false;
		vi.mocked(apiClient.post).mockResolvedValue(AUSLEIHE);
		await scanne(theke, 'B-1');
		expect(gebuchteNummern(), 'ohne Ungespeichertes wie immer').toEqual(['B-1']);
	});

	it('hält die Reihe an, wenn es während einer Buchung entsteht', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		const buch = haltendeBuchung();

		const laeuft = scanne(theke, 'B-1');
		scanne(theke, 'S-2');
		uiStore.verlassenSperre = () => true;
		buch.beantworte(AUSLEIHE);
		await laeuft;

		expect(gebuchteNummern()).toEqual(['B-1']);
		expect(theke.rueckmeldung.fehler).toContain(
			'Gescannt und NICHT gebucht, bitte erneut scannen: „S-2“'
		);
	});
});

// „Buch zurückgeben" aus der Akte trägt keine Person, wie beim Nachbuchen (leserFuerVersand):
// Mit Person läse der Server ein inzwischen freies Buch als Ausleihe an sie. So ging es beim
// Doppelklick, wenn der erste Klick schon gebucht war, und bei einer Akte, die nicht nachgeladen
// war, nachdem ein anderer Platz das Buch zurückgenommen hatte.
describe('„Buch zurückgeben“ aus der Akte', () => {
	it('schickt den geladenen Leser nicht mit, auch beim zweiten Klick', async () => {
		const theke = neueTheke();
		theke.aktiverLeser = MIA;
		vi.mocked(apiClient.post).mockResolvedValue(RUECKGABE);

		await theke.gibZurueck('B-1');
		await theke.gibZurueck('B-1');

		const leser = vi
			.mocked(apiClient.post)
			.mock.calls.map((c) => /** @type {any} */ (c[1]).active_leser_id);
		expect(leser, 'mit Mia liehe der Server ihr das freie Buch aus').toEqual([
			undefined,
			undefined
		]);
		expect(theke.aktiverLeser?.id, 'Mia bleibt an der Theke').toBe('leser-1');
	});
});
