import { describe, it, expect } from 'vitest';
import { baueMeldungenDruckHtml, baueMeldungenZettelHtml } from './meldungenDruck.js';

// Die Nutzlast steht in jedem Feld, das aus Daten stammt: Ein Test, der nur den Titel vergiftet,
// bliebe grün, wenn eine spätere Spalte unmaskiert einginge.
const NUTZLAST = `<img src="https://fremder-host/?daten=1"><script>alert(1)</script>`;
const TAG = new Date('2026-12-08T10:00:00');

/**
 * Die Zeilen des Tabellenrumpfs: Zellen als Text, eine Zwischenüberschrift als ihr Text.
 * @param {string} html
 */
function rumpf(html) {
	const tbody = html.slice(html.indexOf('<tbody>'));
	return [...tbody.matchAll(/<tr( class="gruppe")?>(.*?)<\/tr>/gs)].map((zeile) =>
		zeile[1]
			? zeile[2].replace(/<[^>]+>/g, '')
			: [...zeile[2].matchAll(/<td[^>]*>(.*?)<\/td>/gs)].map((zelle) => zelle[1])
	);
}

describe('baueMeldungenDruckHtml', () => {
	it('lässt aus keinem Feld ein Element ins Dokument', () => {
		const html = baueMeldungenDruckHtml(
			[
				{
					art: 'meldung',
					titel_text: NUTZLAST,
					isbn: NUTZLAST,
					klasse: NUTZLAST,
					kommentar: NUTZLAST,
					von: NUTZLAST,
					erstellt_am: '2026-12-01T08:00:00Z'
				}
			],
			TAG
		);
		expect(html).not.toContain('<img');
		expect(html).not.toContain('<script');
		// Nicht-leer-Garantie: Titel, ISBN, Klasse, Meldung und Name.
		expect(html.match(/&lt;img/g) ?? []).toHaveLength(5);
	});

	it('druckt die Meldungen zuerst, ältere Wünsche unter eigener Überschrift', () => {
		const html = baueMeldungenDruckHtml(
			[
				{ art: 'wunsch', titel_text: 'Atlas', klasse: '05A', erstellt_am: '2026-09-01T08:00:00Z' },
				{
					art: 'meldung',
					titel_text: 'Natura 7',
					isbn: '9783120000001',
					klasse: '07A',
					kommentar: 'Seite 12 fehlt',
					von: 'K. Lehrerin',
					erstellt_am: '2026-12-01T08:00:00Z'
				}
			],
			TAG
		);
		expect(rumpf(html)).toEqual([
			['Natura 7', '9783120000001', '07A', 'Seite 12 fehlt', 'K. Lehrerin · 01.12.2026', ''],
			'Wünsche',
			['Atlas', '', '05A', '', '01.09.2026', '']
		]);
		expect(html.match(/class="kaestchen/g) ?? []).toHaveLength(2);
		expect(html).toContain('Erstellt am: 08.12.2026 | offen: 2 | die älteste zuerst');
	});

	it('ohne Wünsche steht keine leere Überschrift da', () => {
		const html = baueMeldungenDruckHtml([{ art: 'meldung', titel_text: 'Natura 7' }], TAG);
		expect(html).not.toContain('class="gruppe"');
	});
});

describe('baueMeldungenZettelHtml', () => {
	it('druckt je Meldung ein Blatt, oben die Klasse, ohne Klasse, wer gemeldet hat', () => {
		const html = baueMeldungenZettelHtml([
			{
				art: 'meldung',
				titel_text: 'Natura 7',
				klasse: '07A',
				von: 'Frau Muster',
				kommentar: 'fünf fehlen',
				erstellt_am: '2026-12-01T08:00:00Z'
			},
			{ art: 'wunsch', titel_text: 'Atlas', klasse: '', von: 'Herr Beispiel', erstellt_am: '' }
		]);

		expect(html.match(/<section>/g)).toHaveLength(2);
		expect(html).toContain('<h1>Klasse 07A</h1>');
		expect(html).toContain('<p>Gemeldet von Frau Muster am 01.12.2026</p>');
		expect(html).toContain('<p>„fünf fehlen“</p>');
		expect(html).toContain('<h1>Herr Beispiel</h1>');
		expect(html).toContain('<p>Gemeldet von Herr Beispiel</p>');
	});
});
