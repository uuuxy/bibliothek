import { describe, it, expect } from 'vitest';
import { buecherSuchen, suchSynonyme } from './titelsuche.js';
import titelsuche from './titelsuche.faelle.json';

const buch = (/** @type {any} */ felder) => ({ id: Math.random().toString(), ...felder });

// Filter, Sortierung und Signatur-Suche der Buch-Suche (02.09.2026): Der Reiter hieß
// „Suche & Filter", hatte aber keinen Filter; die Signatur (Regaladresse) fand die
// Suche nicht, obwohl der Payload sie trug; Titel ohne Exemplare waren von komplett
// verliehenen nicht zu unterscheiden.
const bestand = [
	buch({
		title: 'Faust',
		author: 'Goethe',
		subject: 'Deutsch',
		signatur: 'Deu Goe',
		verfuegbar: 2,
		gesamt: 3,
		jahrgangVon: 9,
		jahrgangBis: 10,
		track: 'Gymnasium'
	}),
	buch({
		title: 'Analysis',
		subject: 'Mathematik',
		signatur: 'Mat Ana',
		verfuegbar: 0,
		gesamt: 5,
		jahrgangVon: 11,
		jahrgangBis: 11
	}),
	buch({ title: 'Ohne Bestand', subject: 'Deutsch', signatur: '', verfuegbar: 0, gesamt: 0 }),
	buch({ title: 'Hörbuch', subject: 'Englisch', medientyp: 'CD', verfuegbar: 1, gesamt: 1 })
];

describe('buecherSuchen', () => {
	const katalog = [
		buch({ title: 'Mathematik 1', subject: 'Mathematik', jahrgangVon: 5, jahrgangBis: 5 }),
		buch({ title: 'Politik und Wirtschaft', subject: 'PoWi', jahrgangVon: 10, jahrgangBis: 10 }),
		buch({ title: 'Englisch G21', author: 'Schwarz', isbn: '978-3-06-031306-8' }),
		buch({ title: 'Biologie heute', istLernmittel: true }),
		buch({ title: 'Chemie', jahrgangVon: 8, jahrgangBis: 10 })
	];
	const finde = (/** @type {string} */ q) => buecherSuchen(katalog, q).map((b) => b.title);

	it('gibt bei leerer Suche alle Bücher zurück', () => {
		expect(buecherSuchen(katalog, '')).toHaveLength(katalog.length);
		// @ts-expect-error null statt einer Liste: Die Suche liefert dann eine leere Liste.
		expect(buecherSuchen(null, '')).toEqual([]);
	});

	it('findet Bücher über Autor, Titel, Fach', () => {
		expect(finde('schwarz')).toEqual(['Englisch G21']);
		expect(finde('mathe')).toEqual(['Mathematik 1']);
	});

	it('nutzt Synonyme für die Suche', () => {
		// 'powi' sucht nach 'politik' -> findet "Politik und Wirtschaft"
		expect(finde('powi')).toEqual(['Politik und Wirtschaft']);
	});

	it('findet über den Jahrgang: ein Jahr oder eine Spanne (jahrgangVon bis jahrgangBis)', () => {
		expect(finde('10')).toEqual(['Politik und Wirtschaft', 'Chemie']);
		expect(finde('5')).toEqual(['Mathematik 1']);
	});

	it('ignoriert Füllwörter wie Klasse oder Jg bei Zahlensuche', () => {
		expect(finde('10. klasse')).toEqual(['Politik und Wirtschaft', 'Chemie']);
		expect(finde('jg. 8')).toEqual(['Chemie']);
	});

	// Die ISBN im Katalog enthält 7, 8, 9 und „06": Ohne die Regel träfe jede dieser Suchen
	// „Englisch G21", ein Buch ohne Jahrgang.
	it.each([
		['klasse 7', []],
		['9', ['Chemie']],
		['06', []]
	])('liest „%s" als Jahrgang, nicht als Stück einer ISBN', (suche, erwartet) => {
		expect(finde(suche)).toEqual(erwartet);
	});

	it('findet eine Zahl im Titel nur als ganze Zahl', () => {
		expect(finde('1')).toEqual(['Mathematik 1']);
		expect(finde('21')).toEqual(['Englisch G21']);
	});

	it('findet über ISBN (mit und ohne Striche, alte 10-stellige)', () => {
		expect(finde('9783060313068')).toEqual(['Englisch G21']);
		expect(finde('978-3-06-031306-8')).toEqual(['Englisch G21']);
		expect(finde('306031306X')).toEqual(['Englisch G21']);
	});

	it('findet über ein Stück der ISBN ab drei Ziffern', () => {
		expect(finde('978')).toEqual(['Englisch G21']);
		expect(finde('0313')).toEqual(['Englisch G21']);
	});

	it('findet über Eigenschaft Lernmittel', () => {
		expect(finde('lernmittel')).toEqual(['Biologie heute']);
	});
});

// Ohne Angabe liefert der Server 0 und 0; eine Vorgabe gibt es nicht (Migration 162).
describe('buecherSuchen: Jahrgang ohne Angabe', () => {
	const katalog = [
		buch({ title: 'Atlas', jahrgangVon: 0, jahrgangBis: 0 }),
		buch({ title: 'Erdkunde', jahrgangVon: 0, jahrgangBis: 0 }),
		buch({ title: 'Physik', jahrgangVon: 7, jahrgangBis: 7 }),
		buch({ title: 'Geschichte', jahrgangVon: 5, jahrgangBis: 9 }),
		buch({ title: 'Lesebuch', jahrgangVon: 5, jahrgangBis: 10 })
	];
	const titel = (/** @type {string} */ q) => buecherSuchen(katalog, q).map((b) => b.title);

	it('ein Titel ohne Spanne trifft keinen Jahrgang', () => {
		expect(titel('klasse 7')).toEqual(['Physik', 'Geschichte', 'Lesebuch']);
		expect(titel('11')).toEqual([]);
	});

	it('eine eingetragene Spanne 5 bis 10 ist eine Angabe wie jede andere', () => {
		expect(titel('10')).toEqual(['Lesebuch']);
	});
});

describe('buecherSuchen: Signatur', () => {
	it('findet ein Buch über seine Signatur (Regaladresse)', () => {
		expect(buecherSuchen(bestand, 'goe').map((b) => b.title)).toEqual(['Faust']);
	});
});

// Je Feld ein Buch, das nur dieses Feld trägt: Ein Treffer über ein Nachbarfeld belegte das
// Feld nicht, und ein fehlendes Feld darf die Suche nicht abbrechen.
describe('buecherSuchen: jedes Feld für sich', () => {
	const katalog = [
		buch({ title: 'Faust' }),
		buch({ author: 'Goethe' }),
		buch({ subject: 'Deutsch' }),
		buch({ signatur: 'Kla 12' }),
		buch({ isbn: '978-3-06-031306-8' }),
		// Die eigene Signatur von Exemplaren (GET /api/books, `signaturen`), wie am Server.
		buch({ signatur: 'Pa / Fri', signaturen: [{ signatur: 'KS 11 / Fri', gesamt: 5 }] })
	];

	it.each([
		['faust', 0],
		['goethe', 1],
		['deutsch', 2],
		['kla', 3],
		['0313', 4],
		['ks 11', 5]
	])('„%s“ trifft genau das eine Buch', (suche, nr) => {
		expect(buecherSuchen(katalog, suche)).toEqual([katalog[nr]]);
	});
});

// Was ein Begriff ist (Jahrgang, ISBN), entscheidet sich je Begriff, nicht am ersten.
describe('buecherSuchen: mehrere Begriffe', () => {
	const katalog = [
		buch({ title: 'Mathematik A', isbn: '978-3-06-031306-8', jahrgangVon: 5, jahrgangBis: 5 }),
		buch({ title: 'Mathematik B', jahrgangVon: 7, jahrgangBis: 7 })
	];
	const titel = (/** @type {string} */ q) => buecherSuchen(katalog, q).map((b) => b.title);

	it('ein Jahrgang hinter einem Wort bleibt ein Jahrgang', () => {
		// Als Stück einer ISBN träfe die 7 auch „Mathematik A“ (978…).
		expect(titel('mathe 7')).toEqual(['Mathematik B']);
	});

	it('eine ISBN hinter einem Wort findet auch die andere Schreibweise', () => {
		expect(titel('mathe 306031306X')).toEqual(['Mathematik A']);
	});
});

// Schlagworte (docs/OFFEN.md 4.20): Welche Wörter einen Titel finden, sagt der Server je
// Titel — seine Schlagworte und die Verweise darauf (`suchwoerter`, siehe
// repository.ladeSuchwoerterDerTitel). Die Suche prüft sie wie Titel und Autor.
describe('buecherSuchen: Schlagworte und Verweise', () => {
	const katalog = [
		buch({
			title: 'Drachenreiter',
			author: 'Cornelia Funke',
			suchwoerter: ['Drachen', 'Fantasy', 'Tierfantasy']
		}),
		buch({ title: 'Krabat', author: 'Otfried Preußler' })
	];
	const titel = (/** @type {string} */ q) => buecherSuchen(katalog, q).map((b) => b.title);

	it('findet über ein Schlagwort, auch angefangen', () => {
		expect(titel('fanta')).toEqual(['Drachenreiter']);
	});
	it('findet über einen Verweis auf ein Schlagwort', () => {
		expect(titel('Tierfantasy')).toEqual(['Drachenreiter']);
	});
	it('jeder Begriff darf ein anderes Feld treffen', () => {
		expect(titel('funke fantasy')).toEqual(['Drachenreiter']);
	});
	it('ein Titel ohne Schlagworte wird weiter über seine Felder gefunden', () => {
		expect(titel('krabat')).toEqual(['Krabat']);
	});
});

// Dieselben Fälle prüft die Bedingung am Server (internal/repository/titelsuche_pg_test.go):
// Beide Seiten finden zu jeder Suche dieselben Titel.
describe('buecherSuchen: geteilte Fälle mit dem Server', () => {
	const katalog = titelsuche.titel.map((t) => ({
		id: t.id,
		title: t.titel,
		author: t.autor,
		subject: t.subject,
		isbn: t.isbn,
		signatur: t.signatur,
		istLernmittel: t.ist_lernmittel,
		jahrgangVon: t.jahrgang_von ?? 0,
		jahrgangBis: t.jahrgang_bis ?? 0,
		suchwoerter: t.suchwoerter ?? t.schlagworte
	}));

	it('hat dieselben Kürzel wie die Fall-Liste', () => {
		expect(Object.fromEntries(suchSynonyme)).toEqual(titelsuche.kuerzel);
	});

	it.each(titelsuche.faelle.map((f) => [f.fall, f.suche, f.treffer]))(
		'%s: „%s“',
		(_fall, suche, treffer) => {
			const ids = buecherSuchen(katalog, suche).map((b) => b.id);
			expect([...ids].sort()).toEqual([...treffer].sort());
		}
	);

	// Die Liste kommt nach dem Titel geordnet wie aus GET /api/books (COLLATE deutsch, de-u-kn).
	const nachTitel = [...katalog].sort((x, y) =>
		x.title.localeCompare(y.title, 'de', { numeric: true })
	);
	const mitReihenfolge = titelsuche.faelle.filter((f) => f.reihenfolge);

	it('kennt Fälle mit Reihenfolge', () => {
		expect(mitReihenfolge.length).toBeGreaterThan(0);
	});

	it.each(mitReihenfolge.map((f) => [f.fall, f.suche, f.reihenfolge]))(
		'Reihenfolge – %s: „%s“',
		(_fall, suche, reihenfolge) => {
			expect(buecherSuchen(nachTitel, suche).map((b) => b.id)).toEqual(reihenfolge);
		}
	);
});

// buecherSuchen merkt sich suchnorm je Text. Ein Titel, der in der Liste geändert wird, behält
// dasselbe Objekt; gesucht wird trotzdem sein neuer Text, nicht der gemerkte alte.
describe('buecherSuchen: geänderter Titel', () => {
	it('sucht den neuen Text eines geänderten Titels', () => {
		const b = buch({ title: 'Die Räuber', author: 'Schiller', subject: '', signatur: '' });
		expect(buecherSuchen([b], 'räuber')).toEqual([b]);
		b.title = 'Weltatlas';
		expect(buecherSuchen([b], 'räuber')).toEqual([]);
		expect(buecherSuchen([b], 'atlas')).toEqual([b]);
	});
});
