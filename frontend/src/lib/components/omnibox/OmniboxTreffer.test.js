import { describe, it, expect, vi } from 'vitest';
import { fireEvent, render, within } from '@testing-library/svelte';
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

const text = (/** @type {Element} */ zeile) => zeile.textContent?.replace(/\s+/g, ' ').trim();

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
// häufigste zuerst. Passt die Zeile unter dem Titel nicht, nennt die Sprechblase sie ganz.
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
		const zeile = screen.getByText('KS 11 / Fri · Pa / Fri · Max Frisch');
		expect(zeile.getAttribute('data-tip')).toBe('KS 11 / Fri · Pa / Fri · Max Frisch');
		expect(screen.getByRole('option').getAttribute('aria-label')).toBe(
			'Buch: Andorra von Max Frisch, Signatur KS 11 / Fri · Pa / Fri, 4 von 6 verfügbar'
		);
	});

	it('bleibt bei der des Titels, wenn alle Exemplare darunter stehen', () => {
		const screen = zeige({ books: [{ ...titel, bestand: 6, verfuegbar: 4 }] });
		expect(screen.getByText('Pa / Fri · Max Frisch')).toBeTruthy();
	});
});

// Viele Titel haben keine Signatur oder keinen Autor; der Server lässt das Feld dann weg.
describe('OmniboxTreffer: Titel, zu dem Angaben fehlen', () => {
	const titel = { id: 't', titel: 'Vom Wald', bestand: 1, verfuegbar: 1 };

	it('zeigt unter dem Titel nur, was da ist', () => {
		const ohneSignatur = zeige({ books: [{ ...titel, autor: 'Max Frisch' }] });
		expect(ohneSignatur.getByText('Max Frisch')).toBeTruthy();
		ohneSignatur.unmount();
		const ohneAutor = zeige({ books: [{ ...titel, signatur: 'Nat' }] });
		expect(ohneAutor.getByText('Nat')).toBeTruthy();
	});

	it('bleibt ohne beides bei einer Zeile und erfindet keinen Autor', () => {
		const zeile = zeige({ books: [titel] }).getByRole('option');
		expect(text(zeile)).toBe('Vom Wald 1 von 1 verfügbar');
		expect(zeile.querySelectorAll('p')).toHaveLength(1);
		expect(zeile.getAttribute('aria-label')).toBe(
			'Buch: Vom Wald, Signatur keine, 1 von 1 verfügbar'
		);
	});
});

// Rollt die Überschrift der Gruppe aus der Liste, sagt das Zeichen vorn weiter, was da steht.
describe('OmniboxTreffer: Zeichen vor der Zeile', () => {
	it('sind beim Leser die Initialen und beim Buch das Symbol', () => {
		const screen = zeige({
			students: [{ id: 's', vorname: 'Mia', nachname: 'Sommer', klasse: '07A' }],
			books: [{ id: 't', titel: 'Sommer am See' }]
		});
		const [leserZeile, buchZeile] = screen.getAllByRole('option');
		expect(within(leserZeile).getByText('MS')).toBeTruthy();
		expect(leserZeile.querySelector('[data-icon]')).toBeNull();
		expect(buchZeile.querySelector('[data-icon="menu_book"]')).toBeTruthy();
	});

	it('schreibt die Initialen groß wie der Kopf der Akte', () => {
		const screen = zeige({
			students: [{ id: 's', vorname: 'Mia', nachname: 'von Berg', klasse: '07A' }]
		});
		expect(within(screen.getByRole('option')).getByText('MV')).toBeTruthy();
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
		expect(text(screen.getByRole('option'))).toBe('Andorra Pa / Fri · Max Frisch 1984');
		expect(screen.getByRole('option').getAttribute('aria-label')).toBe(
			'Exemplar: Andorra von Max Frisch, Signatur Pa / Fri, Barcode 1984'
		);
	});

	it('nennt die eigene Signatur des Buchs vor der seines Titels', () => {
		const screen = zeige({ exemplare: [{ ...exemplar, signatur: 'KS 11 / Fri' }] });
		expect(screen.getByText('KS 11 / Fri · Max Frisch')).toBeTruthy();
		expect(screen.queryByText(/Pa \/ Fri/)).toBeNull();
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
