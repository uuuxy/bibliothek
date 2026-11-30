import { describe, it, expect, beforeEach } from 'vitest';
import {
	gewaehlteBuecher,
	istGewaehlt,
	leereAuswahl,
	schalteAuswahlUm,
	suchwoerterDerAuswahl,
	waehleAlle
} from './buecherAuswahl.svelte.js';
import { beginneKatalogVorn } from './store.svelte.js';

const faust = { id: 'faust' };
const klima = { id: 'klima' };
const alt = { id: 'alt', werkId: 'w1', werkRang: 2 };
const neu = { id: 'neu', werkId: 'w1', werkRang: 1 };
const katalog = [faust, alt, neu, klima];

beforeEach(leereAuswahl);

describe('buecherAuswahl', () => {
	it('ein Klick kreuzt an, der zweite nimmt das Kreuz wieder weg', () => {
		schalteAuswahlUm(faust, '');
		expect(istGewaehlt(faust)).toBe(true);
		expect(gewaehlteBuecher(katalog)).toEqual([[faust]]);
		schalteAuswahlUm(faust, '');
		expect(istGewaehlt(faust)).toBe(false);
		expect(gewaehlteBuecher(katalog)).toEqual([]);
	});

	// Je Suche steht eine andere Auflage auf der Kachel; es bleibt dasselbe Buch.
	it('ein Buch in mehreren Auflagen ist ein Kreuz und bringt jede Auflage mit, die neueste zuerst', () => {
		schalteAuswahlUm(alt, '');
		expect(istGewaehlt(neu)).toBe(true);
		expect(gewaehlteBuecher(katalog)).toEqual([[neu, alt]]);
		schalteAuswahlUm(neu, '');
		expect(gewaehlteBuecher(katalog)).toEqual([]);
	});

	it('ein inzwischen gelöschtes Buch zählt nicht mehr mit', () => {
		waehleAlle([faust, klima], '');
		expect(gewaehlteBuecher([klima])).toEqual([[klima]]);
	});

	it('nennt die Suchwörter, unter denen noch etwas angekreuzt ist, je einmal', () => {
		schalteAuswahlUm(faust, 'Drama');
		waehleAlle([faust, klima, neu], 'Wetter');
		expect(suchwoerterDerAuswahl()).toEqual(['Drama', 'Wetter']);
		schalteAuswahlUm(faust, 'Wetter');
		expect(suchwoerterDerAuswahl()).toEqual(['Wetter']);
	});

	it.each([[''], ['7'], ['978-3-12-000001-4'], ['312000001X'], ['B-00123']])(
		'„%s“ ist kein Thema und steht nicht in der Überschrift',
		(suchtext) => {
			schalteAuswahlUm(faust, suchtext);
			schalteAuswahlUm(klima, 'Klasse 7');
			expect(suchwoerterDerAuswahl()).toEqual(['Klasse 7']);
		}
	);

	it('wer den Medienkatalog verlässt, beginnt ohne Kreuze', () => {
		schalteAuswahlUm(faust, '');
		beginneKatalogVorn();
		expect(istGewaehlt(faust)).toBe(false);
	});
});
