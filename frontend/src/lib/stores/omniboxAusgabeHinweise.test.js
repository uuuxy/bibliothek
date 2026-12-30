import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';

// Hinweise zu ausgegebenen Schulbüchern an der Theke: Die Antwort einer Ausleihe trägt
// `doppelt_hinweis`, `klassen_hinweis` oder `auflagen_hinweis`. Der Store hält je Hinweis eine
// Zeile, bis ein anderer Leser kommt oder das Konto schließt; kommt das Buch zurück, fällt seine
// Zeile weg. Die Theke blitzt wie bei der Fremdrückgabe. Gebucht ist die Ausleihe trotzdem. Dieselben
// Zeilen tragen den Hinweis, der am Exemplar steht, bei Ausleihe und Rückgabe.

vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() },
	registriereSitzungAbgelaufenHandler: vi.fn()
}));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { apiClient } from '../apiFetch.js';
import { erzeugeOmniboxStore } from './omnibox.svelte.js';
import OmniboxThekeHinweise from '../components/omnibox/OmniboxThekeHinweise.svelte';
import OmniboxAktiverLeser from '../components/omnibox/OmniboxAktiverLeser.svelte';
import { omniboxStore } from './omnibox.svelte.js';

const AUFLAGEN = {
	klasse: '07B',
	auflage: '4. Aufl.',
	erscheinungsjahr: 2023,
	andere: [{ auflage: '3. Aufl.', erscheinungsjahr: 2019, kinder: 12 }]
};
const KLASSE = { klasse: '08G1', mit_buechern: 19, kinder: 28 };
const MATHE7 = { id: 'ex-7', werk_id: 'werk-7', titel: 'Mathe 7' };
const MATHE8 = { id: 'ex-8', werk_id: 'werk-8', titel: 'Mathe 8' };
const DOPPELT = { doppelt_hinweis: true, doppelt_anzahl: 2 };
const IDA = { id: 'ida', vorname: 'Ida', art: 'schueler' };

const SATZ_AUFLAGEN =
	'„Mathe 7“ ist 4. Aufl. · 2023, eine andere Auflage als in der 07B: 12 Kinder haben 3. Aufl. · 2019';
const SATZ_KLASSE =
	'„Mathe 7“ hat sonst niemand in der 08G1. 19 von 28 Kindern haben ihre Schulbücher schon.';

/** @type {ReturnType<typeof erzeugeOmniboxStore>[]} */
const stores = [];
afterEach(() => {
	while (stores.length) stores.pop()?.stoppeZeitgeber();
});

/** @param {ReturnType<typeof erzeugeOmniboxStore>} store @param {any} data */
async function scanne(store, data) {
	vi.mocked(apiClient.post).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => data })
	);
	store.eingabe = 'B-518-1';
	await store.fuehreAktionAus(null, null);
}

function neuerStore() {
	const store = erzeugeOmniboxStore();
	stores.push(store);
	store.aktiverLeser = IDA;
	return store;
}

/** @param {ReturnType<typeof erzeugeOmniboxStore>} store */
const texte = (store) => store.ausgabeHinweise.map((/** @type {any} */ h) => h.text);

describe('Theke: Hinweise zu ausgegebenen Schulbüchern', () => {
	beforeEach(() => vi.clearAllMocks());

	it('hält den Hinweis der Ausleihe und blitzt als Warnung', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, auflagen_hinweis: AUFLAGEN });
		expect(store.ausgabeHinweise).toEqual([
			{ exemplar: 'ex-7', art: 'auflagen', text: SATZ_AUFLAGEN }
		]);
		expect(store.rueckmeldung.bildschirmLeuchten).toBe('warning');
		expect(store.rueckmeldung.randLeuchten).toBe('orange');
	});

	it('bleibt bei einer gewöhnlichen Ausleihe leer und blitzt grün', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7 });
		expect(store.ausgabeHinweise).toEqual([]);
		expect(store.rueckmeldung.bildschirmLeuchten).toBe('success');
	});

	it('nennt das doppelte und das fremde Buch, das sichere Versehen zuerst', async () => {
		const store = neuerStore();
		await scanne(store, {
			type: 'ausleihe',
			book: MATHE7,
			...DOPPELT,
			klassen_hinweis: KLASSE
		});
		expect(texte(store)).toEqual(['Ida hat „Mathe 7“ jetzt zweimal', SATZ_KLASSE]);
	});

	// Beim Bücherstapel kommt der nächste Scan nach einer Sekunde: Die Zeile muss ihn überstehen,
	// auch eine Rückgabe eines anderen Buchs.
	it('bleibt beim nächsten Scan stehen, und die Zeilen sammeln sich', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, klassen_hinweis: KLASSE });
		await scanne(store, { type: 'ausleihe', book: MATHE8 });
		await scanne(store, { type: 'rueckgabe', book: { id: 'ex-d', titel: 'Deutsch 7' } });
		await scanne(store, {
			type: 'ausleihe',
			book: { ...MATHE8, id: 'ex-8b' },
			...DOPPELT
		});
		expect(texte(store)).toEqual([SATZ_KLASSE, 'Ida hat „Mathe 8“ jetzt zweimal']);
	});

	it('nimmt die Zeile weg, wenn das Buch zurückkommt', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, klassen_hinweis: KLASSE });
		await scanne(store, { type: 'ausleihe', book: MATHE8, ...DOPPELT });
		await scanne(store, { type: 'rueckgabe', book: MATHE7 });
		expect(texte(store)).toEqual(['Ida hat „Mathe 8“ jetzt zweimal']);
	});

	// „Nimm eines zurück“ (Hilfe): Es zählt jedes Exemplar des Buchs, auch das einer anderen Auflage, die im
	// Katalog anders heißt.
	it('zählt „jetzt dreimal“ mit den Rückgaben des Kindes herunter, nicht mit einer fremden', async () => {
		const store = neuerStore();
		const alt = { id: 'ex-8a', werk_id: 'werk-8', titel: 'Mathematik 8' };
		await scanne(store, { type: 'ausleihe', book: { ...MATHE8, id: 'ex-8b' }, ...DOPPELT });
		await scanne(store, { type: 'ausleihe', book: MATHE8, ...DOPPELT, doppelt_anzahl: 3 });
		expect(texte(store)).toEqual(['Ida hat „Mathe 8“ jetzt dreimal']);
		const vorbesitzer = { vorname: 'Ben', nachname: 'Test' };
		await scanne(store, { type: 'rueckgabe', book: alt, fremdrueckgabe: true, vorbesitzer });
		expect(texte(store)).toEqual(['Ida hat „Mathe 8“ jetzt dreimal']);
		await scanne(store, { type: 'rueckgabe', book: alt });
		expect(texte(store)).toEqual(['Ida hat „Mathe 8“ jetzt zweimal']);
		await scanne(store, { type: 'rueckgabe', book: MATHE8 });
		expect(texte(store)).toEqual([]);
	});

	// Das Kind nahm ein anderes Exemplar als das bereitgelegte. Die Meldung unten verschwindet nach
	// Sekunden, die Arbeit bleibt: Im Abholfach sucht das Buch sonst niemand.
	it('nennt das reservierte Exemplar, bis es selbst gescannt wird, und blitzt grün', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, regalfreigabe_barcode: 'B-518-2' });
		expect(store.rueckmeldung.bildschirmLeuchten).toBe('success');
		await scanne(store, { type: 'ausleihe', book: MATHE8 });
		// Auch wenn das genommene zurückkommt: Das reservierte liegt weiter im Fach.
		await scanne(store, { type: 'rueckgabe', book: MATHE7 });
		expect(texte(store)).toEqual(['Reserviertes Exemplar B-518-2 zurück ins Regal räumen']);
		const reserviert = { id: 'ex-7b', titel: 'Mathe 7', barcode_id: 'B-518-2' };
		await scanne(store, { type: 'ausleihe', book: reserviert });
		expect(store.ausgabeHinweise).toEqual([]);
	});

	it('leert sich, wenn ein anderer Leser kommt, nicht beim selben', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, klassen_hinweis: KLASSE });
		await scanne(store, { type: 'student', student: { ...IDA } });
		expect(texte(store)).toEqual([SATZ_KLASSE]);
		await scanne(store, {
			type: 'student',
			student: { id: 'ben', vorname: 'Ben', art: 'schueler' }
		});
		expect(store.ausgabeHinweise).toEqual([]);
	});

	it('leert sich, wenn das Konto geschlossen wird', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: MATHE7, klassen_hinweis: KLASSE });
		store.aktiverLeser = null;
		expect(store.ausgabeHinweise).toEqual([]);
	});

	it('steht als Zeile je Hinweis über dem Konto', async () => {
		omniboxStore.aktiverLeser = { id: 'ida-z', vorname: 'Ida', art: 'schueler' };
		await scanne(omniboxStore, {
			type: 'ausleihe',
			book: MATHE7,
			klassen_hinweis: KLASSE,
			auflagen_hinweis: AUFLAGEN
		});
		const screen = render(OmniboxThekeHinweise);
		expect(screen.getAllByRole('status').map((z) => z.textContent?.trim())).toEqual([
			SATZ_KLASSE,
			SATZ_AUFLAGEN
		]);
		omniboxStore.aktiverLeser = null;
		omniboxStore.stoppeZeitgeber();
	});
});

describe('Theke: Hinweis am Buch', () => {
	const ENGLISCH = { id: 'ex-e', titel: 'Englisch 8', hinweis: '1 CD hinten im Buch' };
	const SATZ = '„Englisch 8“: 1 CD hinten im Buch';

	beforeEach(() => vi.clearAllMocks());

	it('steht bei der Ausleihe da und blitzt grün', async () => {
		const store = neuerStore();
		await scanne(store, { type: 'ausleihe', book: ENGLISCH });
		expect(texte(store)).toEqual([SATZ]);
		expect(store.rueckmeldung.bildschirmLeuchten).toBe('success');
		expect(store.rueckmeldung.randLeuchten).toBe('green');
	});

	it('steht bei der Rückgabe da, auch wenn sie den Leser erst lädt', async () => {
		const store = neuerStore();
		store.aktiverLeser = null;
		await scanne(store, { type: 'rueckgabe', book: ENGLISCH, student: IDA });
		expect(store.aktiverLeser?.id).toBe('ida');
		expect(texte(store)).toEqual([SATZ]);
	});

	it('steht auch, wenn das Buch auf jemand anderen verbucht oder abgeschrieben war', async () => {
		const vorbesitzer = { vorname: 'Ben', nachname: 'Test' };
		for (const antwort of [
			{ type: 'rueckgabe', fremdrueckgabe: true, vorbesitzer },
			{ type: 'info', message: 'Wieder im Bestand' }
		]) {
			// Je Antwort ein eigener Platz: Die Zeile vom ersten Scan bliebe sonst stehen.
			const store = neuerStore();
			await scanne(store, { ...antwort, book: ENGLISCH });
			expect(texte(store), antwort.type).toEqual([SATZ]);
		}
	});

	it('nennt in der Schnellrückgabe nur das letzte Buch und geht mit ihr', async () => {
		const store = neuerStore();
		store.schalteSchnellrueckgabe(true);
		await scanne(store, { type: 'rueckgabe', book: ENGLISCH, student: IDA });
		const atlas = { id: 'ex-a', titel: 'Atlas', hinweis: 'Poster fehlt' };
		await scanne(store, { type: 'rueckgabe', book: atlas, student: IDA });
		expect(texte(store)).toEqual(['„Atlas“: Poster fehlt']);
		await scanne(store, { type: 'rueckgabe', book: MATHE7, student: IDA });
		expect(texte(store)).toEqual([]);
		await scanne(store, { type: 'rueckgabe', book: ENGLISCH, student: IDA });
		store.schalteSchnellrueckgabe(false);
		expect(texte(store)).toEqual([]);
	});

	// Der Hinweis gehört zum Buch in der Hand: Scheitert der nächste Scan, geht er trotzdem.
	it('geht in der Schnellrückgabe mit dem nächsten Scan, auch wenn der scheitert', async () => {
		const store = neuerStore();
		store.schalteSchnellrueckgabe(true);
		await scanne(store, { type: 'rueckgabe', book: ENGLISCH, student: IDA });
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({
				ok: false,
				status: 404,
				headers: new Headers(),
				text: async () => JSON.stringify({ error: 'Diese Nummer kennt das Programm nicht' })
			})
		);
		store.eingabe = 'B-999-9';
		await store.fuehreAktionAus(null, null);
		expect(texte(store)).toEqual([]);
	});

	it('steht in der Schnellrückgabe ohne Leser unter dem Scanfeld', async () => {
		omniboxStore.schalteSchnellrueckgabe(true);
		await scanne(omniboxStore, { type: 'rueckgabe', book: ENGLISCH, student: IDA });
		const screen = render(OmniboxAktiverLeser);
		const zeile = screen.getByRole('status');
		expect(zeile.textContent?.trim()).toBe(SATZ);
		expect(zeile.querySelector('[data-icon]')?.getAttribute('data-icon')).toBe('info');
		omniboxStore.schalteSchnellrueckgabe(false);
		omniboxStore.stoppeZeitgeber();
	});
});
