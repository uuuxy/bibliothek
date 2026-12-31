import { describe, it, expect, vi } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';
import OmniboxTreffer from './OmniboxTreffer.svelte';

// Der Server schickt je Gruppe höchstens zehn Zeilen. Nur der Zusatz „von N“ sagt, dass es mehr
// gibt und dass weiteres Tippen hilft.
const leser = (/** @type {number} */ n) =>
	Array.from({ length: n }, (_, i) => ({ id: `s${i}`, vorname: 'V', nachname: `N${i}` }));

const zeige = (/** @type {object} */ treffer, /** @type {object} */ rest = {}) =>
	render(OmniboxTreffer, {
		suchTreffer: { students: [], books: [], ...treffer },
		markierterTreffer: -1,
		onSelect: vi.fn(),
		...rest
	});

describe('OmniboxTreffer: Überschrift der Gruppe', () => {
	it('nennt die Gesamtzahl, wenn die Liste gekappt ist', () => {
		const screen = zeige({ students: leser(2), studentsTotal: 37 });
		expect(screen.getByText('Leser · 2 von 37')).toBeTruthy();
	});

	it('schreibt eine Gesamtzahl ab tausend mit Punkt', () => {
		const screen = zeige({ students: leser(2), studentsTotal: 1342 });
		expect(screen.getByText('Leser · 2 von 1.342')).toBeTruthy();
	});

	it('nennt nur die Zahl, wenn alle Treffer dastehen', () => {
		const screen = zeige({ students: leser(2), studentsTotal: 2 });
		expect(screen.getByText('Leser · 2')).toBeTruthy();
	});
});

// Wer den Treffer liest, geht zum Platz des Buchs: Er nennt alle Signaturen der Exemplare, die
// häufigste zuerst. In der Spalte steht bei zweien nur der Anfang, die Sprechblase nennt beide.
describe('OmniboxTreffer: Signaturen eines Titels', () => {
	const titel = { id: 't', titel: 'Andorra', autor: 'Max Frisch', signatur: 'Pa / Fri' };

	it('nennt die eigenen Signaturen der Exemplare mit', () => {
		const screen = zeige({
			books: [
				{
					...titel,
					bestand: 6,
					verfuegbar: 4,
					signaturen: [{ signatur: 'KS 11 / Fri', gesamt: 5 }]
				}
			]
		});
		const spalte = screen.getByText('KS 11 / Fri · Pa / Fri');
		expect(spalte.getAttribute('data-tip')).toBe('KS 11 / Fri · Pa / Fri');
		expect(screen.getByRole('option').getAttribute('aria-label')).toBe(
			'Buch: Andorra von Max Frisch, Signatur KS 11 / Fri · Pa / Fri, 4 von 6 verfügbar'
		);
	});

	it('bleibt bei der des Titels, wenn alle Exemplare darunter stehen', () => {
		const screen = zeige({ books: [{ ...titel, bestand: 6, verfuegbar: 4 }] });
		expect(screen.getByText('Pa / Fri')).toBeTruthy();
	});
});

// Zu einer getippten Nummer von einem alten Etikett steht das Buch selbst in der Liste, mit der
// Nummer, die jemand vor sich hat, statt mit dem Bestand des Titels.
describe('OmniboxTreffer: ein einzelnes Buch', () => {
	const exemplar = {
		id: 'e',
		barcode: '1984000012340',
		titel: 'Andorra',
		autor: 'Max Frisch',
		signatur: '',
		titel_signatur: 'Pa / Fri'
	};
	const titel = { id: 't', titel: '1984', autor: 'George Orwell', signatur: 'Eng / Orw' };

	it('nennt Titel, Signatur und die gedruckte Nummer', () => {
		const screen = zeige({ exemplare: [exemplar] });
		expect(screen.getByText('Exemplare · 1')).toBeTruthy();
		expect(screen.getByRole('option').textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'Andorra Pa / Fri Max Frisch 1984'
		);
		expect(screen.getByRole('option').getAttribute('aria-label')).toBe(
			'Exemplar: Andorra von Max Frisch, Signatur Pa / Fri, Barcode 1984'
		);
	});

	it('nennt die eigene Signatur des Buchs vor der seines Titels', () => {
		const screen = zeige({ exemplare: [{ ...exemplar, signatur: 'KS 11 / Fri' }] });
		expect(screen.getByText('KS 11 / Fri')).toBeTruthy();
		expect(screen.queryByText('Pa / Fri')).toBeNull();
	});

	it('meldet beim Klick den Platz in der ganzen Liste und markiert genau eine Zeile', async () => {
		const onSelect = vi.fn();
		const screen = zeige(
			{ text: '1984', exemplare: [exemplar], students: leser(2), books: [titel] },
			{ onSelect, markierterTreffer: 3 }
		);
		const zeilen = screen.getAllByRole('option');
		expect(zeilen.map((z) => z.id)).toEqual([0, 1, 2, 3].map((i) => `dropdown-item-${i}`));
		expect(zeilen.map((z) => z.getAttribute('aria-selected'))).toEqual([
			'false',
			'false',
			'false',
			'true'
		]);

		await fireEvent.click(zeilen[0]);
		await fireEvent.click(zeilen[3]);
		expect(onSelect.mock.calls).toEqual([[0], [3]]);
		expect(zeilen[3].getAttribute('aria-label')).toBe(
			'Buch: 1984 von George Orwell, Signatur Eng / Orw'
		);
	});
});
