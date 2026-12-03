import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import BuchakteHistorie from './BuchakteHistorie.svelte';

// Der Reiter nennt je Ausleihe Leser, Klasse, Exemplar und ob das Buch zurück ist. Der Test
// hält das fest, damit eine Umstellung der Oberfläche keinen Wert verliert.
describe('BuchakteHistorie', () => {
	it('nennt Leser, Klasse, Exemplar und den Stand der Rückgabe', () => {
		const screen = render(BuchakteHistorie, {
			verlauf: [
				{
					schueler_name: 'Ida',
					schueler_nachname: 'Imker',
					klasse: '07A',
					exemplar_barcode: 'B-1',
					ausgeliehen_am: '2026-09-01',
					rueckgabe_am: '2026-09-20'
				},
				{
					schueler_name: 'Ole',
					schueler_nachname: 'Ohm',
					klasse: '08B',
					exemplar_barcode: 'B-2',
					ausgeliehen_am: '2026-09-15',
					rueckgabe_am: null
				}
			]
		});

		expect(screen.getByText('Letzte 2 Ausleihen')).toBeTruthy();
		// Wie der Browser: Leerraum aus dem Markup zählt als ein Leerzeichen.
		const [ida, ole] = screen
			.getAllByRole('listitem')
			.map((z) => (z.textContent ?? '').replace(/\s+/g, ' '));
		expect(ida).toContain('Ida Imker · 07A');
		expect(ida).toContain('Exemplar: B-1');
		expect(ida).toContain('Von 01.09.2026');
		expect(ida).toContain('Zurück 20.09.2026');
		expect(ole).toContain('Noch ausgeliehen');
	});

	// Eine Ausleihe, deren Leser getilgt ist, kommt als „Anonym“ ohne Klasse (gibTitelHistorie).
	it('setzt ohne Klasse keinen Trennpunkt', () => {
		const screen = render(BuchakteHistorie, {
			verlauf: [
				{
					schueler_name: 'Anonym',
					schueler_nachname: '',
					klasse: '',
					exemplar_barcode: 'B-3',
					ausgeliehen_am: '2025-09-01',
					rueckgabe_am: '2025-10-01'
				}
			]
		});
		const zeile = (screen.getByRole('listitem').textContent ?? '').replace(/\s+/g, ' ');
		expect(zeile).toContain('Anonym');
		expect(zeile).not.toContain('·');
	});

	it('schreibt bei einem unlesbaren Datum nicht „Invalid Date“', () => {
		const screen = render(BuchakteHistorie, {
			verlauf: [{ schueler_name: 'Ida', ausgeliehen_am: 'kaputt', rueckgabe_am: 'kaputt' }]
		});
		expect(screen.container.textContent ?? '').not.toContain('Invalid Date');
	});

	it('sagt, wenn es noch keine Ausleihe gab', () => {
		const screen = render(BuchakteHistorie, { verlauf: [] });
		expect(screen.getByText('Noch keine Ausleihen')).toBeTruthy();
	});
});
