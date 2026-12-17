import { describe, it, expect } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import LeserAusleihenListe from './LeserAusleihenListe.svelte';

// Ohne Klick bleibt die Ordnung des Servers, die jüngste Ausleihe zuerst. Eine Dauerleihe hat keine
// Frist und steht nach der Rückgabe aufsteigend hinten, absteigend vorn.
describe('Ausleihliste: Sortieren', () => {
	/** @param {string} id @param {string} titel @param {string} frist @param {boolean} [dauerleihe] */
	const buch = (id, titel, frist, dauerleihe = false) => ({
		id,
		ausleihe_id: `a-${id}`,
		barcode_id: `B-${id}`,
		titel,
		ist_dauerleihe: dauerleihe,
		ausgeliehen_am: '2026-09-01T10:00:00Z',
		rueckgabe_frist: frist
	});

	it('ordnet nach Titel und Rückgabe, ein zweiter Klick dreht um', async () => {
		const seite = render(LeserAusleihenListe, {
			ausleihen: [
				buch('1', 'Mathematik 7', '2027-07-01T00:00:00Z'),
				buch('2', 'Atlas', '2026-01-01T00:00:00Z', true),
				buch('3', 'Zeitreise', '2027-02-01T00:00:00Z')
			]
		});
		const titel = () =>
			[...seite.container.querySelectorAll('tbody tr')].map((z) =>
				['Mathematik 7', 'Atlas', 'Zeitreise'].find((t) => z.textContent?.includes(t))
			);
		/** @param {string} name */
		const klicke = (name) => fireEvent.click(seite.getByRole('button', { name }));

		expect(titel()).toEqual(['Mathematik 7', 'Atlas', 'Zeitreise']);
		await klicke('Nach Titel sortieren');
		expect(titel()).toEqual(['Atlas', 'Mathematik 7', 'Zeitreise']);
		await klicke('Nach Titel absteigend sortieren');
		expect(titel()).toEqual(['Zeitreise', 'Mathematik 7', 'Atlas']);
		await klicke('Nach Rückgabe sortieren');
		expect(titel()).toEqual(['Zeitreise', 'Mathematik 7', 'Atlas']);
		await klicke('Nach Rückgabe absteigend sortieren');
		expect(titel()).toEqual(['Atlas', 'Mathematik 7', 'Zeitreise']);
		// Die Nummer des Exemplars sucht man über die Theke, ihr Kopf ordnet nicht.
		expect(seite.queryByRole('button', { name: /Nach Barcode/ })).toBeNull();
	});
});
