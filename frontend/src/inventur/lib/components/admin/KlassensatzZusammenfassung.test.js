import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import KlassensatzZusammenfassung from './KlassensatzZusammenfassung.svelte';

// „Bücher verwalten“ zeigt rechts alle Bücher der Klasse: die eingetragenen mit Kreuz, die aus den
// Ausleihen mit ihrer Zeile von der Kachel und ohne Kreuz, denn eingetragen sind sie nicht.
describe('Klassensatz: die Auswahl', () => {
	const gruppe = {
		className: '07B',
		books: [
			{ id: 1, title: 'Deutschbuch 7', quelle: 'hand' },
			{ id: 2, title: 'Mathematik 7', quelle: 'ausleihe', leser: 6 }
		]
	};

	it('zeigt die Bücher aus den Ausleihen ohne Kreuz und zählt alle Bücher der Klasse', () => {
		const screen = render(KlassensatzZusammenfassung, {
			props: {
				gewaehlteKlassen: ['07B'],
				gewaehlteKennungen: new Set([1]),
				gewaehlteTitel: [gruppe.books[0]],
				gruppe,
				istAenderung: true
			}
		});

		expect(screen.getByText('Mathematik 7')).toBeTruthy();
		expect(screen.getByText('aus Ausleihen · 6 Leser')).toBeTruthy();
		expect(screen.getAllByRole('button', { name: 'Buch entfernen' })).toHaveLength(1);
		expect(screen.getByText('2')).toBeTruthy();
	});

	it('ist mit Büchern nur aus den Ausleihen nicht leer', () => {
		const screen = render(KlassensatzZusammenfassung, {
			props: {
				gewaehlteKlassen: ['07B'],
				gewaehlteKennungen: new Set(),
				gewaehlteTitel: [],
				gruppe: { className: '07B', books: [gruppe.books[1]] },
				istAenderung: true
			}
		});

		expect(screen.queryByText('Deine Auswahl ist noch leer')).toBeNull();
		expect(screen.getByText('aus Ausleihen · 6 Leser')).toBeTruthy();
		expect(screen.getByText('1')).toBeTruthy();
	});
});
