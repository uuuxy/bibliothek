import { describe, it, expect } from 'vitest';
import { baueAusleiherDruckHtml } from './ausleiherDruck.js';

// Die Nutzlast steht in JEDEM Feld, das aus Stammdaten stammt. Ein Test, der nur
// den Nachnamen vergiftet, bliebe grün, sobald jemand später eine Spalte ergänzt
// und dort die Maskierung vergisst.
const NUTZLAST = `<img src="https://fremder-host/?daten=1"><script>alert(1)</script>`;

const ausleiherMitNutzlast = [
	{
		schueler_name: NUTZLAST,
		schueler_nachname: NUTZLAST,
		klasse: NUTZLAST,
		exemplar_barcode: NUTZLAST,
		ausgeliehen_am: NUTZLAST,
		rueckgabe_frist: NUTZLAST
	}
];

describe('baueAusleiherDruckHtml', () => {
	it('lässt aus keinem Stammdatenfeld ein Element ins Dokument', () => {
		const html = baueAusleiherDruckHtml(ausleiherMitNutzlast, { title: NUTZLAST }, NUTZLAST);

		// Der Kern: Nach dem Entfernen des bekannten, statischen Gerüsts darf kein
		// einziges "<" mehr aus den Daten stammen.
		expect(html).not.toContain('<img');
		expect(html).not.toContain('<script');
		expect(html).not.toContain('fremder-host/?daten=1"');
	});

	it('schreibt kein Skript ins Dokument — die CSP des Openers würde es blockieren', () => {
		// Der frühere Auto-Druck lag als <script> im geschriebenen Dokument und lief
		// deshalb nie (about:blank erbt script-src 'self'). Gedruckt wird jetzt vom
		// Opener aus; taucht hier je wieder ein Skript auf, ist der Fehler zurück.
		const html = baueAusleiherDruckHtml([], { title: 'Emil' }, 'Alle');
		expect(html.toLowerCase()).not.toContain('<script');
		expect(html.toLowerCase()).not.toContain('onload=');
	});

	it('zeigt die echten Werte weiterhin lesbar an', () => {
		const html = baueAusleiherDruckHtml(
			[
				{
					schueler_name: 'Lena',
					schueler_nachname: 'Groß',
					klasse: '7b',
					exemplar_barcode: 'EX-4711',
					ausgeliehen_am: '2026-01-02',
					rueckgabe_frist: '2026-02-01'
				}
			],
			{ title: 'Die Räuber' },
			'7b'
		);

		expect(html).toContain('Lena');
		expect(html).toContain('Groß');
		expect(html).toContain('7b');
		expect(html).toContain('EX-4711');
		expect(html).toContain('Die Räuber');
		expect(html).toContain('02.01.2026'); // zweistellig wie jedes Datum (utils/format.js)
	});

	it('schreibt bei einem unlesbaren Datum nicht „Invalid Date“', () => {
		const html = baueAusleiherDruckHtml(
			[{ schueler_name: 'A', ausgeliehen_am: 'kaputt', rueckgabe_frist: 'kaputt' }],
			{ title: 'X' },
			'Alle'
		);
		expect(html).not.toContain('Invalid Date');
	});

	it('markiert nur überfällige Rückgaben', () => {
		const jetzt = new Date('2026-03-01T12:00:00Z');
		const html = baueAusleiherDruckHtml(
			[
				{ schueler_name: 'A', schueler_nachname: 'A', rueckgabe_frist: '2026-02-01' },
				{ schueler_name: 'B', schueler_nachname: 'B', rueckgabe_frist: '2026-04-01' }
			],
			{ title: 'X' },
			'Alle',
			jetzt
		);
		expect(html.match(/class="overdue schmal"/g) ?? []).toHaveLength(1);
		// Kopf und Zeilen eines Blatts in derselben Schreibweise.
		expect(html).toContain('Erstellt am: 01.03.2026');
	});

	// Dauerleihe (Kollegium): keine Frist, nie überfällig — dieselbe Regel wie in der Akte
	// (LeserAusleihenListe). Bis zum 22.09.2026 kannte der Druck das Merkmal nicht und
	// markierte den Kollegen nach einem Jahr rot.
	it('markiert eine Dauerleihe nicht und schreibt „ohne Frist“ statt des Datums', () => {
		const jetzt = new Date('2026-03-01T12:00:00Z');
		const html = baueAusleiherDruckHtml(
			[
				{
					schueler_name: 'Kim',
					schueler_nachname: 'Kollegin',
					rueckgabe_frist: '2025-02-01',
					ist_dauerleihe: true
				}
			],
			{ title: 'X' },
			'Alle',
			jetzt
		);
		expect(html).not.toContain('class="overdue');
		expect(html).toContain('ohne Frist');
		expect(html).not.toContain('01.02.2025');
	});

	// Auf Papier heißt ein gesuchtes Buch nicht überfällig, wie auf dem Kontoauszug.
	it('nennt bei einem gesuchten Buch den Tag der Suche und markiert es nicht', () => {
		const jetzt = new Date('2026-03-01T12:00:00Z');
		/** @param {boolean} dauerleihe */
		const blatt = (dauerleihe) =>
			baueAusleiherDruckHtml(
				[
					{
						schueler_name: 'Ida',
						schueler_nachname: 'Birke',
						rueckgabe_frist: '2026-02-01',
						gesucht_seit: '2026-02-10T10:00:00Z',
						ist_dauerleihe: dauerleihe
					}
				],
				{ title: 'Andorra' },
				'Alle',
				jetzt
			);
		expect(blatt(false)).toContain('01.02.2026, gesucht seit 10.02.2026');
		expect(blatt(true)).toContain('ohne Frist, gesucht seit 10.02.2026');
		expect(blatt(false)).not.toContain('class="overdue');
	});

	it('maskiert Anführungszeichen auch im Titel-Element', () => {
		const html = baueAusleiherDruckHtml([], { title: '"><b>weg</b>' }, 'Alle');
		expect(html).not.toContain('<b>weg</b>');
	});

	// Auf dem Blatt stehen alle Ausleiher des Titels, auch die ohne Verzug. Das Fenster heißt
	// deshalb wie das Blatt; die Mahnliste mit nur den Überfälligen steht im Mahnwesen.
	it('nennt im Fenstertitel dasselbe wie in der Überschrift des Blatts', () => {
		const html = baueAusleiherDruckHtml([], { title: 'Emil' }, 'Alle');
		const fenstertitel = html.match(/<title>(.*?)<\/title>/)?.[1];
		const ueberschrift = html.match(/<h1>(.*?)<\/h1>/)?.[1];
		expect(fenstertitel).toBe('Ausleiher-Liste: Emil');
		expect(ueberschrift).toBe(fenstertitel);
	});
});
