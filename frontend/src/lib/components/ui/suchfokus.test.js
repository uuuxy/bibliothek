import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import Suchfeld from './Suchfeld.svelte';
import Suchpille from './Suchpille.svelte';

const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText('Leser suchen'));

describe.each([
	['Suchpille', Suchpille],
	['Suchfeld', Suchfeld]
])('%s: Fokus beim Öffnen', (_, Bauteil) => {
	/** @param {boolean} [autofokus] */
	const zeige = (autofokus) =>
		render(/** @type {any} */ (Bauteil), {
			id: 'suche',
			wert: 'Muster',
			etikett: 'Leser suchen',
			platzhalter: 'Name …',
			autofokus
		});

	// Ein Handscanner tippt in das Feld: Ohne Markierung hinge seine Nummer am alten Suchwort.
	it('markiert ein Suchwort, das noch dasteht', () => {
		zeige(true);
		expect(document.activeElement).toBe(feld());
		expect([feld().selectionStart, feld().selectionEnd]).toEqual([0, 6]);
	});

	// Firefox rollt ohne preventScroll zum Feld, Safari auch damit, solange das Feld kein Layout hat.
	// jsdom rollt nicht, und Chromium, in dem die Browsertests laufen, zeigt den Unterschied nicht.
	it('misst das Feld und rollt dann nicht zu ihm', () => {
		/** @type {unknown[]} */
		const folge = [];
		vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(() => {
			folge.push('gemessen');
			return new DOMRect();
		});
		vi.spyOn(HTMLElement.prototype, 'focus').mockImplementation((wie) => void folge.push(wie));
		zeige(true);
		vi.restoreAllMocks();
		expect(folge).toEqual(['gemessen', { preventScroll: true }]);
	});

	it('lässt den Fokus ohne autofokus, wo er ist', () => {
		zeige();
		expect(document.activeElement).toBe(document.body);
	});
});
