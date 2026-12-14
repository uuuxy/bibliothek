import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import Suchpille from './Suchpille.svelte';

const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText('Leser suchen'));
/** @param {boolean} [autofokus] */
const zeige = (autofokus) =>
	render(Suchpille, {
		id: 'suche',
		wert: 'Muster',
		etikett: 'Leser suchen',
		platzhalter: 'Name …',
		autofokus
	});

describe('Suchpille: Fokus beim Öffnen', () => {
	// Ein Handscanner tippt in das Feld: Ohne Markierung hinge seine Nummer am alten Suchwort.
	it('markiert ein Suchwort, das noch dasteht', () => {
		zeige(true);
		expect(document.activeElement).toBe(feld());
		expect([feld().selectionStart, feld().selectionEnd]).toEqual([0, 6]);
	});

	it('lässt den Fokus ohne autofokus, wo er ist', () => {
		zeige();
		expect(document.activeElement).toBe(document.body);
	});
});
