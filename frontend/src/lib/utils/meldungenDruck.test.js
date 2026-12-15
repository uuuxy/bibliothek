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
	const dok = new DOMParser().parseFromString(html, 'text/html');
	return [...dok.querySelectorAll('tbody tr')].map((tr) =>
		tr.classList.contains('gruppe')
			? tr.textContent
			: [...tr.children].map((zelle) => zelle.textContent)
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

	// Ein gesuchtes Buch steht bei den Meldungen, mit Exemplar und Leser statt der Lehrkraft.
	it('druckt ein gesuchtes Buch bei den Meldungen, mit Exemplar und Leser', () => {
		const html = baueMeldungenDruckHtml(
			[
				{ art: 'wunsch', titel_text: 'Atlas', klasse: '05A', erstellt_am: '2026-09-01T08:00:00Z' },
				{
					art: 'gesucht',
					titel_text: 'Andorra',
					klasse: '08B',
					kommentar: 'Sagt, abgegeben',
					erstellt_am: '2026-12-15T09:00:00Z',
					leser_name: 'Ida Birke',
					leser_art: 'schueler',
					barcode_id: '4000000000108'
				}
			],
			TAG
		);
		expect(rumpf(html)).toEqual([
			[
				'Andorra',
				'',
				'08B',
				'Exemplar 4000000000108 · laut Schüler zurückgegeben, gesucht seit 15.12.2026 · Sagt, abgegeben',
				'Ida Birke',
				''
			],
			'Wünsche',
			['Atlas', '', '05A', '', '01.09.2026', '']
		]);
		expect(html).toContain('Meldungen der Lehrkräfte und gesuchte Bücher');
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

	it('nennt auf dem Blatt eines gesuchten Buchs Leser und Exemplar', () => {
		const html = baueMeldungenZettelHtml([
			{
				art: 'gesucht',
				titel_text: 'Andorra',
				klasse: '08B',
				erstellt_am: '2026-12-15T09:00:00Z',
				leser_name: 'Ida Birke',
				leser_art: 'lehrkraft',
				barcode_id: '4000000000108'
			}
		]);
		expect(html).toContain(
			'<p>Ida Birke · Exemplar 4000000000108 · laut Ausleiher zurückgegeben, gesucht seit 15.12.2026</p>'
		);
	});

	it('setzt ohne Klasse den Ausleiher eines gesuchten Buchs oben hin, nicht noch einmal darunter', () => {
		const html = baueMeldungenZettelHtml([
			{
				art: 'gesucht',
				titel_text: 'Andorra',
				klasse: '',
				von: '',
				erstellt_am: '2026-12-15T09:00:00Z',
				leser_name: 'Ida Birke',
				leser_art: 'lehrkraft',
				barcode_id: '4000000000108'
			}
		]);
		expect(html).toContain('<h1>Ida Birke</h1>');
		expect(html).toContain(
			'<p>Exemplar 4000000000108 · laut Ausleiher zurückgegeben, gesucht seit 15.12.2026</p>'
		);
	});
});
