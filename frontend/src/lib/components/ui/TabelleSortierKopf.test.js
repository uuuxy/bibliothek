import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import TabelleSortierKopf, { nachNamen, ordne, wieGeliefert } from './TabelleSortierKopf.svelte';

/**
 * Der sortierbare Spaltenkopf (Protokoll des Medienzentrums, Punkt 5).
 *
 * Geprüft wird, was ein Screenreader bekommt und was der Titel verspricht — beides
 * lässt sich am Bildschirm nicht ansehen und geht deshalb still kaputt.
 */
const AUS = { spalte: '', absteigend: false };

describe('TabelleSortierKopf', () => {
	it('trägt aria-sort an der ZELLE, nicht am Knopf', () => {
		const screen = render(TabelleSortierKopf, {
			props: { spalte: 'name', text: 'Name', sortierung: AUS, onsortiere: () => {} }
		});
		const zelle = screen.container.querySelector('th');
		expect(zelle?.getAttribute('aria-sort')).toBe('none');
		expect(screen.getByRole('button').hasAttribute('aria-sort')).toBe(false);
	});

	it('meldet die Richtung der aktiven Spalte', () => {
		const auf = render(TabelleSortierKopf, {
			props: {
				spalte: 'name',
				text: 'Name',
				sortierung: { spalte: 'name', absteigend: false },
				onsortiere: () => {}
			}
		});
		expect(auf.container.querySelector('th')?.getAttribute('aria-sort')).toBe('ascending');

		const ab = render(TabelleSortierKopf, {
			props: {
				spalte: 'name',
				text: 'Name',
				sortierung: { spalte: 'name', absteigend: true },
				onsortiere: () => {}
			}
		});
		expect(ab.container.querySelector('th')?.getAttribute('aria-sort')).toBe('descending');
	});

	it('nennt im Titel, was der nächste Klick TUT — nicht was gilt', () => {
		const screen = render(TabelleSortierKopf, {
			props: {
				spalte: 'klasse',
				text: 'Klasse',
				sortierung: { spalte: 'klasse', absteigend: false },
				onsortiere: () => {}
			}
		});
		// Aufsteigend sortiert → der Klick macht absteigend.
		expect(screen.getByRole('button').getAttribute('data-tip')).toBe(
			'Nach Klasse absteigend sortieren'
		);
	});

	it('meldet den Klick mit der Spalte', async () => {
		const onsortiere = vi.fn();
		const screen = render(TabelleSortierKopf, {
			props: { spalte: 'ausgeliehen', text: 'Geliehene Bücher', sortierung: AUS, onsortiere }
		});
		await fireEvent.click(screen.getByRole('button'));
		expect(onsortiere).toHaveBeenCalledWith('ausgeliehen');
	});

	it('ist ohne onsortiere ein gewöhnlicher Kopf — kein Knopf, kein Pfeil', () => {
		const screen = render(TabelleSortierKopf, {
			props: { spalte: 'name', text: 'Name', sortierung: AUS }
		});
		expect(screen.queryByRole('button')).toBeNull();
		expect(screen.container.querySelector('th')?.hasAttribute('aria-sort')).toBe(false);
		expect(screen.container.textContent?.trim()).toBe('Name');
	});
});

describe('ordne', () => {
	const liste = [
		{ name: 'Berg', zahl: 2 },
		{ name: 'Adler', zahl: 2 },
		{ name: 'Cramer', zahl: 1 }
	];
	/** @type {Record<string, (a: any, b: any) => number>} */
	const spalten = { zahl: (a, b) => a.zahl - b.zahl };
	/** @param {any} a @param {any} b */
	const nachName = (a, b) => a.name.localeCompare(b.name);
	/** @param {any[]} l */
	const namen = (l) => l.map((z) => z.name);

	it('lässt die Liste ohne gewählte Spalte, wie sie ist', () => {
		expect(ordne(liste, AUS, spalten, nachName)).toBe(liste);
	});

	it('dreht nur die Spalte um, gleiche Werte bleiben nach dem Namen aufsteigend', () => {
		const auf = ordne(liste, { spalte: 'zahl', absteigend: false }, spalten, nachName);
		expect(namen(auf)).toEqual(['Cramer', 'Adler', 'Berg']);
		const ab = ordne(liste, { spalte: 'zahl', absteigend: true }, spalten, nachName);
		expect(namen(ab)).toEqual(['Adler', 'Berg', 'Cramer']);
		expect(namen(liste)).toEqual(['Berg', 'Adler', 'Cramer']);
	});
});

// Wie die Leserdatei am Server: deutsch, also „Öztürk“ vor „Zimmermann“, und bei gleichem Nachnamen
// der Vorname.
describe('nachNamen', () => {
	it('ordnet nach dem Nachnamen, dann dem Vornamen', () => {
		const leser = [
			{ vorname: 'Zoe', nachname: 'Öztürk' },
			{ vorname: 'Ali', nachname: 'Zimmermann' },
			{ vorname: 'Ada', nachname: 'Öztürk' }
		];
		expect([...leser].sort(nachNamen).map((l) => `${l.vorname} ${l.nachname}`)).toEqual([
			'Ada Öztürk',
			'Zoe Öztürk',
			'Ali Zimmermann'
		]);
	});
});

// Die Reihenfolge des Servers als Spalte: aufsteigend steht die Liste, wie sie kam, absteigend als
// ihr Spiegelbild. Hat der Server absteigend geordnet, steht seine Folge beim Pfeil nach unten.
describe('wieGeliefert', () => {
	const [a, b, c] = [{ n: 'a' }, { n: 'b' }, { n: 'c' }];
	const liste = [c, a, b];
	/** @param {{ n: string }[]} zeilen */
	const namen = (zeilen) => zeilen.map((z) => z.n).join('');

	it('hält die gelieferte Folge und spiegelt sie', () => {
		const spalten = { s: wieGeliefert(liste) };
		expect(namen(ordne(liste, { spalte: 's', absteigend: false }, spalten))).toBe('cab');
		expect(namen(ordne(liste, { spalte: 's', absteigend: true }, spalten))).toBe('bac');
	});

	it('steht bei absteigend geliefert mit dem Pfeil nach unten wie geliefert', () => {
		const spalten = { s: wieGeliefert(liste, true) };
		expect(namen(ordne(liste, { spalte: 's', absteigend: true }, spalten))).toBe('cab');
		expect(namen(ordne(liste, { spalte: 's', absteigend: false }, spalten))).toBe('bac');
	});
});
