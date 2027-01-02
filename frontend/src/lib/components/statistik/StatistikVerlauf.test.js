import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import StatistikVerlauf from './StatistikVerlauf.svelte';

// Der Zeiger markiert den Monat unter sich; außerhalb der Zeichenfläche markiert er keinen.
const DATEN = [
	{ monat: '2026-09', ausleihen: 4, rueckgaben: 2, ausleihen_vorjahr: 5 },
	{ monat: '2026-10', ausleihen: 6, rueckgaben: 3, ausleihen_vorjahr: 4 }
];

describe('StatistikVerlauf: der Monat unter dem Zeiger', () => {
	it('markiert nur innerhalb der Zeichenfläche', async () => {
		const { container } = render(StatistikVerlauf, { daten: DATEN });
		const flaeche = /** @type {SVGSVGElement} */ (container.querySelector('svg[role="img"]'));
		vi.spyOn(flaeche, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, width: 640 })
		);
		const markiert = () => container.querySelectorAll('rect.fill-on-surface\\/8').length;

		await fireEvent.mouseMove(flaeche, { clientX: 100 });
		expect(markiert()).toBe(1);

		await fireEvent.mouseMove(flaeche, { clientX: 5 });
		expect(markiert()).toBe(0);

		await fireEvent.mouseMove(flaeche, { clientX: 639 });
		expect(markiert()).toBe(0);
	});

	it('nennt auch zum ersten Monat die Zahlen', async () => {
		const { container } = render(StatistikVerlauf, { daten: DATEN });
		const flaeche = /** @type {SVGSVGElement} */ (container.querySelector('svg[role="img"]'));
		vi.spyOn(flaeche, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, width: 640 })
		);

		await fireEvent.mouseMove(flaeche, { clientX: 100 });

		const einblendung = container.querySelector('.bg-inverse-surface')?.textContent ?? '';
		expect(einblendung).toContain('Ausleihen: 4');
		expect(einblendung).toContain('Rückgaben: 2');
		expect(einblendung).toContain('Ausleihen im Vorjahr: 5');
	});
});

// Das Vorjahr steht als gestrichelte Linie mit einem Punkt je Monat im Diagramm und in der
// Tabelle für Screenreader, dort mit dem Unterschied zum laufenden Jahr.
describe('StatistikVerlauf: das Vorjahr', () => {
	it('zeichnet die Linie mit einem Punkt je Monat', () => {
		const { container } = render(StatistikVerlauf, { daten: DATEN });
		const linie = container.querySelector('polyline');
		expect(linie?.getAttribute('stroke-dasharray')).toBe('4 3');
		expect(linie?.getAttribute('points')?.split(' ')).toHaveLength(2);
		expect(container.querySelectorAll('svg[role="img"] circle')).toHaveLength(2);
	});

	it('nennt in der Tabelle Vorjahr und Unterschied', () => {
		const { container } = render(StatistikVerlauf, { daten: DATEN });
		const zeilen = [...container.querySelectorAll('.sr-only table tbody tr')].map((z) =>
			[...z.querySelectorAll('td')].map((td) => td.textContent?.trim())
		);
		expect(zeilen).toEqual([
			['Sep 2026', '4', '2', '5', '-1'],
			['Okt 2026', '6', '3', '4', '+2']
		]);
	});

	it('schreibt Anzahlen ab tausend in Einblendung und Tabelle mit Punkt', async () => {
		const { container } = render(StatistikVerlauf, {
			daten: [{ monat: '2026-08', ausleihen: 4100, rueckgaben: 1200, ausleihen_vorjahr: 3900 }]
		});
		const zellen = [...container.querySelectorAll('.sr-only table tbody td')];
		expect(zellen.map((td) => td.textContent)).toEqual([
			'Aug 2026',
			'4.100',
			'1.200',
			'3.900',
			'+200'
		]);

		const flaeche = /** @type {SVGSVGElement} */ (container.querySelector('svg[role="img"]'));
		vi.spyOn(flaeche, 'getBoundingClientRect').mockReturnValue(
			/** @type {any} */ ({ left: 0, width: 640 })
		);
		await fireEvent.mouseMove(flaeche, { clientX: 100 });
		const einblendung = container.querySelector('.bg-inverse-surface')?.textContent ?? '';
		expect(einblendung).toContain('Ausleihen: 4.100');
		expect(einblendung).toContain('Rückgaben: 1.200');
		expect(einblendung).toContain('Ausleihen im Vorjahr: 3.900');
	});

	it('zeigt das Diagramm, wenn nur das Vorjahr Ausleihen hat', () => {
		const { container } = render(StatistikVerlauf, {
			daten: [{ monat: '2026-10', ausleihen: 0, rueckgaben: 0, ausleihen_vorjahr: 3 }]
		});
		expect(container.querySelector('polyline')).not.toBeNull();
	});
});

// Ausleihen sind ganze Zahlen; die Achse zählt deshalb in ganzen Schritten, auch wenn kein
// Monat mehr als ein oder zwei Ausleihen hat.
describe('StatistikVerlauf: die Achse', () => {
	const achse = (/** @type {number} */ hoechstwert) => {
		const { container } = render(StatistikVerlauf, {
			daten: [{ monat: '2026-10', ausleihen: hoechstwert, rueckgaben: 0, ausleihen_vorjahr: 0 }]
		});
		return [...container.querySelectorAll('text[text-anchor="end"]')].map((t) =>
			(t.textContent ?? '').trim()
		);
	};

	it('zählt bei wenigen Ausleihen in ganzen Schritten', () => {
		expect(achse(1)).toEqual(['0', '1']);
		expect(achse(2)).toEqual(['0', '1', '2']);
	});

	it('behält die Schritte bei mehr Ausleihen', () => {
		expect(achse(8)).toEqual(['0', '2', '4', '6', '8']);
		expect(achse(37)).toEqual(['0', '10', '20', '30', '40']);
	});

	it('reicht bis zum höchsten Monat des Vorjahrs', () => {
		const { container } = render(StatistikVerlauf, {
			daten: [{ monat: '2026-10', ausleihen: 1, rueckgaben: 0, ausleihen_vorjahr: 8 }]
		});
		const marken = [...container.querySelectorAll('text[text-anchor="end"]')];
		expect(marken.map((t) => (t.textContent ?? '').trim())).toEqual(['0', '2', '4', '6', '8']);
	});
});
