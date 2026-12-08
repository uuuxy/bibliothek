import { describe, it, expect } from 'vitest';
import { baueZettelDruckHtml, werUndWann } from './zettelDruck.js';

describe('baueZettelDruckHtml', () => {
	it('druckt je Zettel ein Blatt, oben groß, für wen der Stapel ist', () => {
		const html = baueZettelDruckHtml({
			fenstertitel: 'Klassensatz-Reservierungen',
			zettel: [
				{ gross: 'Klasse 07A', titel: 'Natura 7', zeilen: ['25 Exemplare'] },
				{ gross: 'Klasse 08B', titel: 'Fokus Physik 8', zeilen: ['28 Exemplare'] }
			]
		});

		expect(html).toContain('<title>Klassensatz-Reservierungen</title>');
		expect(html.match(/<section>/g)).toHaveLength(2);
		expect(html).toContain('<h1>Klasse 07A</h1>');
		expect(html).toContain('<p class="titel">Fokus Physik 8</p>');
		expect(html).toContain('section { break-after: page; }');
	});

	it('lässt leere Zeilen weg und maskiert jede Einsetzstelle', () => {
		const html = baueZettelDruckHtml({
			fenstertitel: 'a<b',
			zettel: [{ gross: '<Klasse>', titel: 'T & T', zeilen: ['', '„<i>Notiz</i>“'] }]
		});

		expect(html).toContain('<h1>&lt;Klasse&gt;</h1>');
		expect(html).toContain('T &amp; T');
		expect(html).toContain('&lt;i&gt;Notiz&lt;/i&gt;');
		expect(html).not.toContain('<p></p>');
	});
});

describe('werUndWann', () => {
	it('nennt, wer den Stapel wollte und seit wann', () => {
		expect(werUndWann('Angefragt', 'Frau Muster', '01.10.2026')).toBe(
			'Angefragt von Frau Muster am 01.10.2026'
		);
		expect(werUndWann('Gemeldet', undefined, '01.10.2026')).toBe('Gemeldet am 01.10.2026');
		expect(werUndWann('Angefragt', 'Frau Muster', '')).toBe('Angefragt von Frau Muster');
		expect(werUndWann('Angefragt', '', undefined)).toBe('');
	});
});
