import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../../../../lib/apiFetch.js', () => ({ apiFetch: vi.fn() }));
vi.mock('../../../../lib/stores/bestaetigung.svelte.js', () => ({ bestaetigen: vi.fn() }));
vi.mock('$lib/store.svelte.js', () => ({ appState: { bookToEdit: null }, melde: vi.fn() }));

import { apiFetch } from '../../../../lib/apiFetch.js';
import { bestaetigen } from '../../../../lib/stores/bestaetigung.svelte.js';
import { melde } from '$lib/store.svelte.js';
import { erzeugeIsbnAbfrage } from './isbnAbfrage.svelte.js';
import { leeresBuchFormular, setzeArt } from './buchFormularRegeln.js';

const A = '9783791504650';
const B = '9783551551672';
const C = '9783141096835';
const SCHULBUCH = '9783060130764';
/** Was die Katalogdienste je ISBN kennen; B nennt nur den Titel, C nur eine Hälfte der Stufe. */
const DIENSTE = {
	[A]: {
		title: 'Buch A',
		subtitle: 'Untertitel A',
		author: 'Autor A',
		verlag: 'Verlag A',
		jahr: '2001',
		reihe: 'Reihe A',
		sprache: 'Englisch',
		jahrgangVon: 7,
		jahrgangBis: 10,
		preis: 12.5
	},
	[B]: { title: 'Buch B', preis: 0, lernmittelVorschlag: false },
	[C]: { title: 'Buch C', jahrgangVon: 8, jahrgangBis: 0 },
	[SCHULBUCH]: { title: 'Mathematik 7', lernmittelVorschlag: true }
};

/** @param {number} status @param {any} koerper */
const antwort = (status, koerper) =>
	/** @type {any} */ ({ ok: status < 400, status, json: async () => koerper });
/** @param {string} isbn */
const abfragenZu = (isbn) =>
	vi.mocked(apiFetch).mock.calls.filter(([url]) => String(url) === `/api/lookup/${isbn}`).length;

/** Eine neue Maske, in der zur ISBN A schon abgefragt ist. */
async function nachAbfrageA() {
	const formular = /** @type {any} */ ({
		id: null,
		isbn: A,
		title: '',
		author: '',
		reihe: '',
		sprache: ''
	});
	const abfrage = erzeugeIsbnAbfrage(
		() => formular,
		() => undefined
	);
	await abfrage.nachschlagen(false);
	// Die Stufe aus dem Titel steht als Spanne da, mit zwei verschiedenen Zahlen.
	expect(formular).toMatchObject({
		title: 'Buch A',
		author: 'Autor A',
		reihe: 'Reihe A',
		sprache: 'Englisch',
		jahrgangVon: 7,
		jahrgangBis: 10
	});
	expect(formular).not.toHaveProperty('gradeLevel');
	return { formular, abfrage };
}

beforeEach(() => {
	vi.clearAllMocks();
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const u = String(url);
		if (!u.startsWith('/api/lookup/')) return antwort(200, { vorhanden: null });
		const daten = DIENSTE[u.slice('/api/lookup/'.length)];
		return daten ? antwort(200, daten) : antwort(404, {});
	});
});

// Die ISBN ändert sich in derselben Maske, etwa durch einen zweiten Scan: Was die erste
// Abfrage eingetragen hat, gehört zum ersten Buch und darf nicht unter der zweiten Nummer
// stehen bleiben. Was jemand von Hand geändert hat, bleibt.
describe('isbnAbfrage: eine andere ISBN in derselben Maske', () => {
	it('ersetzt die Angaben der ersten Abfrage, auch die, die der zweiten fehlen', async () => {
		const { formular, abfrage } = await nachAbfrageA();

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect(formular.title).toBe('Buch B');
		expect([formular.author, formular.verlag, formular.erscheinungsjahr]).toEqual([
			'',
			undefined,
			undefined
		]);
		expect([formular.reihe, formular.sprache], 'Reihe und Sprache des ersten Buchs').toEqual([
			'',
			''
		]);
		expect([formular.jahrgangVon, formular.jahrgangBis], 'der Jahrgang des ersten Buchs').toEqual([
			undefined,
			undefined
		]);
	});

	it('lässt stehen, was jemand nach der Abfrage geändert hat', async () => {
		const { formular, abfrage } = await nachAbfrageA();
		formular.author = 'Von Hand';

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.author]).toEqual(['Buch B', 'Von Hand']);
	});

	it('ein von Hand geänderter Titel bleibt, und zur neuen ISBN wird nicht geladen', async () => {
		const { formular, abfrage } = await nachAbfrageA();
		formular.title = 'Mein Titel';

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.author]).toEqual(['Mein Titel', '']);
		expect(abfragenZu(B)).toBe(0);
	});

	it('kennt die zweite ISBN niemand, stehen die Angaben der ersten nicht mehr da', async () => {
		const { formular, abfrage } = await nachAbfrageA();

		formular.isbn = '9783000000003';
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.author, formular.jahrgangVon, formular.jahrgangBis]).toEqual([
			'',
			'',
			undefined,
			undefined
		]);
		expect(abfrage.ausgang?.text).toContain('nichts bekannt');
	});

	it('der Knopf zur selben ISBN nimmt nichts zurück; danach gilt der Stand vor der ersten Abfrage', async () => {
		const { formular, abfrage } = await nachAbfrageA();

		await abfrage.nachschlagen(true);
		expect(formular.title).toBe('Buch A');
		expect(abfragenZu(A)).toBe(2);

		formular.isbn = '9783000000003';
		await abfrage.nachschlagen(false);
		expect([formular.title, formular.author, formular.jahrgangVon, formular.jahrgangBis]).toEqual([
			'',
			'',
			undefined,
			undefined
		]);
	});

	it('zeigt die Maske inzwischen einen anderen Titel, bleibt er unberührt', async () => {
		/** @type {any} */
		let inDerMaske = { id: null, isbn: A, title: '', author: '' };
		const abfrage = erzeugeIsbnAbfrage(
			() => inDerMaske,
			() => undefined
		);
		await abfrage.nachschlagen(false);

		// Derselbe Autor wie in der ersten Abfrage: Er gehört hier zum vorhandenen Titel.
		inDerMaske = { id: 'titel-2', isbn: B, title: 'Vorhandener Titel', author: 'Autor A' };
		await abfrage.nachschlagen(false);

		expect(inDerMaske).toEqual({
			id: 'titel-2',
			isbn: B,
			title: 'Vorhandener Titel',
			author: 'Autor A'
		});
	});
});

// Die Katalogdienste brauchen Sekunden. Wer die Maske in der Zeit schließt, hat mit der ISBN nichts
// mehr vor: Eine Frage oder Meldung dazu stünde über dem, was er danach geöffnet hat.
describe('isbnAbfrage: die Maske ist zu, bevor die Antwort kommt', () => {
	/** @param {string} pfad dessen Antwort auf sich warten lässt */
	function maskeMitSpaeterAntwort(pfad) {
		/** @type {(antwort: any) => void} */
		let gib = () => {};
		const sonst = /** @type {any} */ (vi.mocked(apiFetch).getMockImplementation());
		vi.mocked(apiFetch).mockImplementation((url) =>
			String(url).startsWith(pfad) ? new Promise((ja) => (gib = ja)) : sonst(url)
		);
		const formular = /** @type {any} */ ({ id: null, isbn: A, title: '', author: '' });
		let offen = true;
		const lauf = erzeugeIsbnAbfrage(
			() => (offen ? formular : null),
			() => undefined
		).nachschlagen(false);
		return {
			formular,
			async schliesseUndAntworte(/** @type {any} */ daten) {
				await vi.waitFor(() => expect(vi.mocked(apiFetch).mock.calls.at(-1)?.[0]).toContain(pfad));
				offen = false;
				gib(antwort(200, daten));
				return lauf;
			}
		};
	}

	it('fragt nicht nach dem vorhandenen Titel und nicht weiter bei den Diensten', async () => {
		const maske = maskeMitSpaeterAntwort('/api/books/vorhanden');
		const vorhanden = { id: 't1', title: 'Buch A' };
		await maske.schliesseUndAntworte({ vorhanden, meldung: 'Diese ISBN trägt schon „Buch A“.' });

		expect(bestaetigen).not.toHaveBeenCalled();
		expect(abfragenZu(A)).toBe(0);
	});

	it('meldet keine übernommenen Angaben', async () => {
		const maske = maskeMitSpaeterAntwort('/api/lookup/');
		await maske.schliesseUndAntworte(DIENSTE[A]);

		expect(melde).not.toHaveBeenCalled();
		expect(maske.formular.title).toBe('');
	});
});

// „von" und „bis" lassen sich nur zusammen speichern: Eine halbe Stufe trägt die Abfrage nicht ein.
describe('isbnAbfrage: die Stufe aus dem Titel', () => {
	it('nennt die Antwort nur „von", bleibt der Jahrgang leer', async () => {
		const formular = /** @type {any} */ ({ id: null, isbn: C, title: '' });
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		await abfrage.nachschlagen(false);

		expect(formular.title).toBe('Buch C');
		expect([formular.jahrgangVon, formular.jahrgangBis]).toEqual([undefined, undefined]);
	});
});

// Die Katalogdienste antworten nach Sekunden, und in der Zeit wird weiter gescannt und getippt.
// Ein zweiter Scan ersetzt die ISBN, und seine Eingabetaste schließt sich dem laufenden Ablauf
// an: Die Antwort zur ersten ISBN gehört zum ersten Buch und darf nicht unter der zweiten
// Nummer stehen. Ein Feld, in das inzwischen jemand geschrieben hat, überschreibt sie nicht.
describe('isbnAbfrage: Eingaben, während die Abfrage läuft', () => {
	/** Hält die Antwort der Katalogdienste zur ISBN A an, bis der Test sie freigibt. */
	function haltAn() {
		let gibFrei = () => {};
		const warte = new Promise((r) => (gibFrei = () => r(undefined)));
		const sonst = /** @type {any} */ (vi.mocked(apiFetch).getMockImplementation());
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			if (String(url) === `/api/lookup/${A}`) await warte;
			return sonst(url);
		});
		return gibFrei;
	}
	const neueMaske = () => /** @type {any} */ ({ id: null, isbn: A, title: '', author: '' });

	it('zeigt das zweite Buch und fragt zu seiner ISBN', async () => {
		const gibFrei = haltAn();
		const formular = neueMaske();
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		const erster = abfrage.nachschlagen(false);
		await vi.waitFor(() => expect(abfragenZu(A)).toBe(1));
		formular.isbn = B;
		const zweiter = abfrage.nachschlagen(false);
		gibFrei();
		await Promise.all([erster, zweiter]);

		expect(formular).toMatchObject({ isbn: B, title: 'Buch B', author: '' });
		expect(abfragenZu(B)).toBe(1);
	});

	// Ihr Fenster ginge mitten im Scan auf: Sein Enter drückte „Abbrechen“, und im Feld bliebe der Anfang
	// der zweiten Nummer.
	it('fragt nicht mehr nach dem vorhandenen Titel zur ersten ISBN', async () => {
		/** @type {(antwort: any) => void} */
		let gib = () => {};
		const sonst = /** @type {any} */ (vi.mocked(apiFetch).getMockImplementation());
		vi.mocked(apiFetch).mockImplementation((url) =>
			String(url).includes(`vorhanden?isbn=${A}`) ? new Promise((ja) => (gib = ja)) : sonst(url)
		);
		const formular = neueMaske();
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		const lauf = abfrage.nachschlagen(false);
		await vi.waitFor(() => expect(apiFetch).toHaveBeenCalled());
		formular.isbn = B;
		gib(antwort(200, { vorhanden: { id: 't1', title: 'Buch A' }, meldung: 'Gibt es schon.' }));
		await lauf;

		expect(bestaetigen).not.toHaveBeenCalled();
		expect(formular).toMatchObject({ isbn: B, title: 'Buch B' });
	});

	it('eine geleerte ISBN bekommt die Angaben nicht', async () => {
		const gibFrei = haltAn();
		const formular = neueMaske();
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		const lauf = abfrage.nachschlagen(false);
		await vi.waitFor(() => expect(abfragenZu(A)).toBe(1));
		formular.isbn = '';
		gibFrei();
		await lauf;

		expect(formular).toMatchObject({ isbn: '', title: '', author: '' });
	});

	// Dieselbe Regel wie beim Listenpreis: Was jemand eingetragen hat, bleibt.
	it('ein Feld, das während der Abfrage getippt wird, bleibt; die übrigen füllt die Antwort', async () => {
		const gibFrei = haltAn();
		const formular = neueMaske();
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		const lauf = abfrage.nachschlagen(false);
		await vi.waitFor(() => expect(abfragenZu(A)).toBe(1));
		formular.author = 'Von Hand';
		gibFrei();
		await lauf;

		expect(formular).toMatchObject({ title: 'Buch A', author: 'Von Hand', verlag: 'Verlag A' });
	});

	it('der Knopf ersetzt, was vor dem Klick dastand, nicht was danach getippt wird', async () => {
		const gibFrei = haltAn();
		const formular = { ...neueMaske(), title: 'Alter Titel', author: 'Alter Autor' };
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		const lauf = abfrage.nachschlagen(true);
		await vi.waitFor(() => expect(abfragenZu(A)).toBe(1));
		formular.author = 'Von Hand';
		gibFrei();
		await lauf;

		expect(formular).toMatchObject({ title: 'Buch A', author: 'Von Hand' });
	});
});

// Der Server trägt beim Speichern nichts nach: Was die Dienste wissen, steht nach der Abfrage
// in der Maske, auch Untertitel und Listenpreis, und wer speichert, wartet auf sie.
describe('isbnAbfrage: Untertitel, Listenpreis und das Speichern', () => {
	it('trägt Untertitel und Ladenpreis ein', async () => {
		const { formular } = await nachAbfrageA();
		expect([formular.untertitel, formular.listenpreis]).toEqual(['Untertitel A', 12.5]);
	});

	it('ein eingetragener Listenpreis bleibt, auch wenn der Knopf neu lädt', async () => {
		const formular = /** @type {any} */ ({ id: null, isbn: A, title: '', listenpreis: 20 });
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);

		await abfrage.nachschlagen(true);

		expect([formular.title, formular.listenpreis]).toEqual(['Buch A', 20]);
	});

	it('ein Preis von 0 füllt nichts, und eine andere ISBN nimmt den Preis der ersten zurück', async () => {
		const { formular, abfrage } = await nachAbfrageA();

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.untertitel, formular.listenpreis]).toEqual([
			'Buch B',
			undefined,
			undefined
		]);
	});

	it('ruht() wartet auf den laufenden Ablauf und meldet die Frage nach einem vorhandenen Titel', async () => {
		const formular = /** @type {any} */ ({ id: null, isbn: A, title: '' });
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);
		expect(await abfrage.ruht(), 'ohne Ablauf').toBe(false);

		abfrage.nachschlagen(false);
		expect(formular.title, 'noch unterwegs').toBe('');
		expect(await abfrage.ruht()).toBe(false);
		expect(formular.title).toBe('Buch A');

		vi.mocked(apiFetch).mockImplementation(async () =>
			antwort(200, { vorhanden: { id: 't1', title: 'Buch A' }, meldung: 'Vergeben.' })
		);
		formular.isbn = B;
		abfrage.nachschlagen(false);
		expect(await abfrage.ruht(), 'die ISBN ist vergeben').toBe(true);
	});
});

// Führt die DNB ein Buch als Schulbuch, ist „Lernmittel" vorgewählt, solange niemand gewählt hat.
describe('isbnAbfrage: die Art des Buchs', () => {
	/** Eine Maske mit der ISBN des Schulbuchs, nach der Abfrage auf Knopfdruck. @param {any} [stand] */
	async function nachAbfrage(stand = {}) {
		const formular = /** @type {any} */ ({ ...leeresBuchFormular(), isbn: SCHULBUCH, ...stand });
		const abfrage = erzeugeIsbnAbfrage(
			() => formular,
			() => undefined
		);
		await abfrage.nachschlagen(true);
		return { formular, abfrage };
	}

	it('wählt bei einem Schulbuch der DNB „Lernmittel“ vor und sagt es unter der ISBN', async () => {
		const { formular, abfrage } = await nachAbfrage();
		expect([formular.title, formular.istLernmittel]).toEqual(['Mathematik 7', true]);
		expect(abfrage.ausgang).toEqual({
			text: 'Laut DNB ein Schulbuch, „Lernmittel“ ist vorgewählt',
			fehler: false
		});
	});

	it('wählt bei einem anderen Buch nichts vor', async () => {
		const { formular, abfrage } = await nachAbfrage({ isbn: B });
		expect([formular.title, formular.istLernmittel, abfrage.ausgang]).toEqual([
			'Buch B',
			null,
			null
		]);
	});

	it.each([
		['eine Wahl von Hand', { istLernmittel: false }],
		['die Art eines vorhandenen Titels', { id: 't1', istLernmittel: false }]
	])('%s bleibt', async (_, stand) => {
		const { formular, abfrage } = await nachAbfrage(stand);
		expect([formular.title, formular.istLernmittel, abfrage.ausgang]).toEqual([
			'Mathematik 7',
			false,
			null
		]);
	});

	it('wer den Vorschlag auf „Bibliothek“ ändert, behält das, auch wenn der Knopf neu lädt', async () => {
		const { formular, abfrage } = await nachAbfrage();
		setzeArt(formular, false);
		expect(abfrage.ausgang, 'der Satz geht mit der Vorauswahl').toBeNull();

		await abfrage.nachschlagen(true);

		expect([formular.istLernmittel, abfrage.ausgang]).toEqual([false, null]);
	});

	// Das Kästchen „Mehrjahresband" steht nur am Lernmittel: Bliebe es angehakt, lehnte der Server das
	// Speichern ab, und in der Maske wäre nichts zu sehen.
	it('eine andere ISBN nimmt den Vorschlag zurück, samt Mehrjahresband', async () => {
		const { formular, abfrage } = await nachAbfrage();
		formular.mehrjahresband = true;

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.istLernmittel, formular.mehrjahresband]).toEqual([
			'Buch B',
			null,
			false
		]);
	});

	it('eine andere ISBN lässt „Lernmittel“ stehen, wenn es von Hand gewählt ist', async () => {
		const { formular, abfrage } = await nachAbfrage({ istLernmittel: true, mehrjahresband: true });
		expect(abfrage.ausgang, 'nichts vorgewählt').toBeNull();

		formular.isbn = B;
		await abfrage.nachschlagen(false);

		expect([formular.title, formular.istLernmittel, formular.mehrjahresband]).toEqual([
			'Buch B',
			true,
			true
		]);
	});
});
