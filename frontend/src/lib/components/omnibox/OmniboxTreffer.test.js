import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import OmniboxTreffer from './OmniboxTreffer.svelte';

// Der Server schickt je Gruppe höchstens zehn Zeilen. Nur der Zusatz „von N“ sagt, dass es mehr
// gibt und dass weiteres Tippen hilft.
const leser = (/** @type {number} */ n) =>
	Array.from({ length: n }, (_, i) => ({ id: `s${i}`, vorname: 'V', nachname: `N${i}` }));

const zeige = (/** @type {object} */ treffer) =>
	render(OmniboxTreffer, {
		suchTreffer: { students: [], books: [], ...treffer },
		markierterTreffer: -1,
		onSelect: vi.fn()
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
