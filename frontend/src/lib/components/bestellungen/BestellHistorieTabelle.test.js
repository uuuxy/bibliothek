import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import BestellHistorieTabelle from './BestellHistorieTabelle.svelte';

// Listen liegen flach auf der Seite (docs/ARCHITEKTUR.md, Flächen und Form): Ein Rahmen machte die
// Bestellhistorie zur Karte, als einzige Tabelle des Programms.
describe('BestellHistorieTabelle', () => {
	it('liegt ohne Rahmen auf der Seite', () => {
		const screen = render(BestellHistorieTabelle, {
			bestellungen: [],
			euro: (/** @type {number} */ n) => `${n} €`,
			datum: (/** @type {string} */ d) => d,
			onOeffnen: vi.fn()
		});
		const tabelle = screen.getByRole('table', { name: 'Bestellhistorie' });
		/** @type {string[]} */
		const rahmen = [];
		for (let el = tabelle.parentElement; el && el !== screen.container; el = el.parentElement) {
			rahmen.push(...[...el.classList].filter((k) => k === 'border' || k.startsWith('rounded')));
		}
		expect(rahmen).toEqual([]);
	});
});
