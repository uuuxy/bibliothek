import { describe, it, expect } from 'vitest';
import { baueKlassensatzDruckHtml, baueKlassensatzZettelHtml } from './klassensatzDruck.js';

// Die Nutzlast steht in jedem Feld, das aus Daten stammt: Ein Test, der nur den Titel vergiftet,
// bliebe grün, wenn eine spätere Spalte unmaskiert einginge.
const NUTZLAST = `<img src="https://fremder-host/?daten=1"><script>alert(1)</script>`;
const TAG = new Date('2026-12-08T10:00:00');

/**
 * Die Zeilen des Tabellenrumpfs, je Zeile ihre Zellen als Text.
 * @param {string} html
 */
function rumpf(html) {
	const tbody = html.slice(html.indexOf('<tbody>'));
	return [...tbody.matchAll(/<tr>(.*?)<\/tr>/gs)].map((zeile) =>
		[...zeile[1].matchAll(/<td[^>]*>(.*?)<\/td>/gs)].map((zelle) => zelle[1])
	);
}

describe('baueKlassensatzDruckHtml', () => {
	it('lässt aus keinem Feld ein Element ins Dokument', () => {
		const html = baueKlassensatzDruckHtml(
			[
				{
					titel_name: NUTZLAST,
					isbn: NUTZLAST,
					klasse: NUTZLAST,
					anzahl: 25,
					verfuegbar: 30,
					angefordert_von: NUTZLAST,
					erstellt_am: NUTZLAST,
					notiz: NUTZLAST
				}
			],
			TAG
		);
		expect(html).not.toContain('<img');
		expect(html).not.toContain('<script');
		// Nicht-leer-Garantie: Titel, ISBN, Klasse, Anfrage (Name und Datum) und Notiz.
		expect(html.match(/&lt;img/g) ?? []).toHaveLength(6);
	});

	it('druckt die Liste in ihrer Reihenfolge mit einem leeren Kästchen je Zeile', () => {
		const html = baueKlassensatzDruckHtml(
			[
				{
					id: 'r1',
					titel_id: 't1',
					titel_name: 'Tschick',
					isbn: '9783499256356',
					klasse: '08B',
					anzahl: 28,
					verfuegbar: 24,
					angefordert_von: 'K. Lehrerin',
					erstellt_am: '01.12.2026',
					notiz: 'bis Freitag'
				},
				{
					id: 'r2',
					titel_id: 't2',
					titel_name: 'Natura 7',
					klasse: '07A',
					anzahl: 25,
					erstellt_am: '03.12.2026'
				}
			],
			TAG
		);
		expect(rumpf(html)).toEqual([
			[
				'Tschick',
				'9783499256356',
				'08B',
				'28',
				'24',
				'K. Lehrerin · 01.12.2026',
				'bis Freitag',
				''
			],
			['Natura 7', '', '07A', '25', '–', '03.12.2026', '', '']
		]);
		expect(html.match(/class="kaestchen/g) ?? []).toHaveLength(2);
		expect(html).toContain('Erstellt am: 08.12.2026 | offen: 2 | die älteste zuerst');
	});

	// Wie der Chip in der Liste: Die zweite Reservierung desselben Titels bekommt, was nach der
	// ersten im Regal bleibt, und nennt, wer davor steht.
	it('zieht die Reservierungen desselben Titels davor ab', () => {
		const html = baueKlassensatzDruckHtml(
			[
				{
					id: 'a',
					titel_id: 't1',
					titel_name: 'Tschick',
					klasse: '11t4',
					anzahl: 95,
					verfuegbar: 104
				},
				{
					id: 'b',
					titel_id: 't1',
					titel_name: 'Tschick',
					klasse: '10a',
					anzahl: 30,
					verfuegbar: 104
				}
			],
			TAG
		);
		expect(rumpf(html).map((zeile) => zeile[4])).toEqual(['104', '9 nach 11t4']);
	});

	it('schreibt kein Skript ins Dokument, die CSP des Openers würde es blockieren', () => {
		const html = baueKlassensatzDruckHtml([], TAG).toLowerCase();
		expect(html).not.toContain('<script');
		expect(html).not.toContain('onload=');
	});
});

describe('baueKlassensatzZettelHtml', () => {
	it('druckt je Reservierung ein Blatt: Klasse, Buch, Anzahl, wer wann, Notiz', () => {
		const html = baueKlassensatzZettelHtml([
			{
				titel_name: 'Natura 7',
				klasse: '07A',
				anzahl: 25,
				angefordert_von: 'Frau Muster',
				erstellt_am: '01.12.2026',
				notiz: 'für Dienstag'
			},
			{ titel_name: 'Fokus Physik 8', klasse: '08B', anzahl: 1, erstellt_am: '02.12.2026' }
		]);

		expect(html.match(/<section>/g)).toHaveLength(2);
		expect(html).toContain('<h1>Klasse 07A</h1>');
		expect(html).toContain('<p class="titel">Natura 7</p>');
		expect(html).toContain('<p>25 Exemplare</p>');
		expect(html).toContain('<p>Angefragt von Frau Muster am 01.12.2026</p>');
		expect(html).toContain('<p>„für Dienstag“</p>');
		expect(html).toContain('<p>1 Exemplar</p>');
		expect(html).toContain('<p>Angefragt am 02.12.2026</p>');
	});
});
