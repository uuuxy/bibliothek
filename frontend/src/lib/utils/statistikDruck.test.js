import { describe, it, expect } from 'vitest';
import { baueFachTitelDruckHtml, baueFaecherDruckHtml } from './statistikDruck.js';

// Die Nutzlast steht in jedem Feld aus den Stammdaten, wie in ausleiherDruck.test.js.
const NUTZLAST = `<img src="https://fremder-host/?daten=1"><script>alert(1)</script>`;
const ALLE = { zeitraum: 'all', medientyp: '' };

describe('statistikDruck', () => {
	it('lässt aus keinem Stammdatenfeld ein Element ins Dokument', () => {
		const html = [
			baueFaecherDruckHtml([{ fach: NUTZLAST, exemplare: 1, ausleihen: 2 }], ALLE),
			baueFachTitelDruckHtml(
				NUTZLAST,
				[{ titel: NUTZLAST, autor: NUTZLAST, systematik: NUTZLAST, exemplare: 1, count: 2 }],
				ALLE
			)
		].join('');
		expect(html).not.toContain('<img');
		expect(html).not.toContain('<script');
	});

	it('stellt die Zahlen rechtsbündig und nennt Auswahl und Titel ohne Fach', () => {
		const html = baueFaecherDruckHtml(
			[{ fach: '', exemplare: 0, ausleihen: 3 }],
			{ zeitraum: 'schuljahr', medientyp: 'lmf' },
			new Date(2026, 11, 18)
		);
		expect(html).toContain(
			'<td>Ohne Fach</td><td class="schmal zahl">0</td><td class="schmal zahl">3</td><td class="schmal zahl">–</td>'
		);
		expect(html).toContain('.zahl { text-align: right; }');
		expect(html).toContain(
			'Erstellt am: 18.12.2026 | Exemplare im Bestand und Ausleihen im laufenden Schuljahr, nur Lernmittel'
		);
	});

	it('druckt die Titel eines Fachs mit Signatur, Exemplaren und Ausleihen', () => {
		const html = baueFachTitelDruckHtml(
			'Biologie',
			[{ titel: 'Bio Band 4', autor: '', systematik: 'Bio 4', exemplare: 2, count: 0 }],
			ALLE,
			new Date(2026, 11, 18)
		);
		expect(html).toContain('<h1>Biologie</h1>');
		expect(html).toContain('Titel des Fachs nach Anzahl der Ausleihen, alle Zeiträume');
		expect(html).toContain(
			'<td>Bio Band 4</td><td>–</td><td class="mono schmal">Bio 4</td><td class="schmal zahl">2</td><td class="schmal zahl">0</td>'
		);
	});

	it('nennt die Signaturen der Exemplare wie die Bücherliste, die häufigste zuerst', () => {
		const html = baueFachTitelDruckHtml(
			'Biologie',
			[
				{
					titel: 'Bio Band 4',
					autor: '',
					systematik: 'Bio 4',
					exemplare: 3,
					count: 0,
					signaturen: [{ signatur: 'KS 11', gesamt: 2 }]
				}
			],
			ALLE,
			new Date(2026, 11, 18)
		);
		expect(html).toContain('<td class="mono schmal">KS 11 · Bio 4</td>');
	});
});
