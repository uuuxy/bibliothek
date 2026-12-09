import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import Ladekreis from './Ladekreis.svelte';

// Der große Kreis steht für eine Seite oder einen Bereich und blendet erst nach 200 ms ein
// (M3, Loading indicator: „Instant (under 200ms): No indicator“). Der kleine antwortet im Knopf
// auf einen Klick und steht sofort.
describe('Ladekreis', () => {
	it('blendet groß erst nach 200 ms ein, klein sofort', () => {
		render(Ladekreis, { size: 'lg', etikett: 'Seite lädt' });
		render(Ladekreis, { size: 'sm', etikett: 'Speichert' });

		const gross = screen.getByRole('progressbar', { name: 'Seite lädt' });
		const klein = screen.getByRole('progressbar', { name: 'Speichert' });
		expect(gross.className).toContain('delay-200');
		expect(klein.className).not.toContain('delay-200');
	});
});
