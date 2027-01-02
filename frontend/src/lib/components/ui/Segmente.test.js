import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import Segmente from './Segmente.svelte';

/**
 * Hintergrund (04.09.2026): Im Druck-Center stand ein handgebauter Umschalter aus einer
 * anderen Designsprache — 38 px hoch statt 40, Ecken 12 px statt voll gerundet, und das
 * gewählte Segment lag auf `inverse-surface` (fast schwarz). Damit widersprach er der
 * Regel, die seit dem 04.08.2026 in styles/rollen.css steht: „In M3 markiert NICHT die
 * Primärfarbe eine Auswahl, sondern der secondary-container."
 *
 * Diese Tests halten die Bauform fest — die Farbrolle, weil sie die Regel ist, und das
 * Häkchen, weil es bei getönten Flächen die einzige eindeutige Auskunft darüber ist,
 * welches Segment gewählt ist.
 */
const optionen = [
	{ wert: 'offen', text: 'Offen' },
	{ wert: 'erledigt', text: 'Erledigt' },
	{ wert: 'alle', text: 'Alle' }
];

const aufbau = (wert) =>
	render(Segmente, { optionen, wert, onwahl: () => {}, etikett: 'Welche Exemplare' });

describe('Segmente', () => {
	it('markiert die Auswahl mit secondary-container, nicht mit der Primärfarbe', () => {
		const { getByRole } = aufbau('erledigt');
		const klassen = (getByRole('button', { name: /Erledigt/ }).getAttribute('class') || '').split(
			/\s+/
		);
		expect(klassen).toContain('bg-secondary-container');
		expect(klassen).toContain('text-on-secondary-container');
		expect(klassen).not.toContain('bg-primary');
	});

	it('meldet die Auswahl auch ohne Farbe — über aria-pressed', () => {
		const { getByRole } = aufbau('alle');
		expect(getByRole('button', { name: /Alle/ }).getAttribute('aria-pressed')).toBe('true');
		expect(getByRole('button', { name: /Offen/ }).getAttribute('aria-pressed')).toBe('false');
	});

	it('hält den Platz des Häkchens in jedem Segment frei, damit nichts springt', () => {
		const { container } = aufbau('offen');
		// Ein Icon je Segment — die unbenutzten sind unsichtbar, aber im Fluss.
		const haken = container.querySelectorAll('.icon');
		expect(haken).toHaveLength(optionen.length);
		const unsichtbar = [...haken].filter((s) => s.getAttribute('class')?.includes('invisible'));
		expect(unsichtbar).toHaveLength(optionen.length - 1);
	});

	// Welche der zwei Fassungen zu sehen ist, entscheidet die Breite (e2e/handybreite.spec.js).
	it('heißt auch mit einer Kurzform nach dem ganzen Text', () => {
		const { getByRole, getByText } = render(Segmente, {
			optionen: [
				{ wert: 'vor', text: 'Büchertausch vor den Sommerferien', kurz: 'Büchertausch' },
				{ wert: 'nach', text: 'Bücherausgabe nach den Sommerferien', kurz: 'Bücherausgabe' }
			],
			wert: 'vor',
			onwahl: () => {},
			etikett: 'Art des Plans'
		});
		expect(getByRole('button', { name: 'Bücherausgabe nach den Sommerferien' })).toBeTruthy();
		expect(getByText('Bücherausgabe')).toBeTruthy();
	});

	// M3 nennt 40 dp bei Dichte 0 („Each step down in density removes 4dp"); das Haus steht wie
	// jedes Bedienelement auf Dichte -1 (e2e/control-hoehen.spec.js).
	it('ist 36 px hoch und voll gerundet — Segmented Button bei Dichte -1', () => {
		const { getByRole } = aufbau('offen');
		const klassen = (getByRole('group').getAttribute('class') || '').split(/\s+/);
		expect(klassen).toContain('h-9');
		expect(klassen).toContain('rounded-full');
	});

	// M3-Token (material-web, _md-comp-outlined-segmented-button.scss): label-text-weight ist
	// label-large-weight, also 500; die Rolle `text-label-large` aus styles/theme-mass.css trägt
	// Gewicht und Laufweite.
	it('schreibt die Beschriftung mit Gewicht 500 — label-large der M3-Token', () => {
		const { getAllByRole } = aufbau('offen');
		for (const knopf of getAllByRole('button')) {
			const klassen = (knopf.getAttribute('class') || '').split(/\s+/);
			expect(klassen).toContain('text-label-large');
			expect(klassen).not.toContain('font-medium');
		}
	});
});
