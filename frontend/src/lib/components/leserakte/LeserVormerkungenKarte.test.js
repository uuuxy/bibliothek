import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import LeserVormerkungenKarte from './LeserVormerkungenKarte.svelte';

// Der Stand ist ein Status-Chip: abholbereit grün wie „bereit“ im Portal, wartend wie ein
// beantragter Zugang.
describe('LeserVormerkungenKarte: Stand als Status-Chip', () => {
	it('zeigt abholbereit grün und wartend gelb', () => {
		render(LeserVormerkungenKarte, {
			vormerkungen: [
				{ id: 'v1', titel: 'Momo', status: 'wartend', erstellt_am: '2026-10-01' },
				{ id: 'v2', titel: 'Krabat', status: 'abholbereit', bereitgestellt_bis: '2026-10-20' }
			]
		});
		const chip = (/** @type {RegExp} */ text) => screen.getByText(text).closest('[data-chip]');

		expect(chip(/^Wartet seit/)?.className).toContain('bg-warning-container');
		expect(chip(/^Abholbereit bis/)?.className).toContain('bg-success-container');
	});
});
