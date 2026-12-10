import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import KlassenKarte from './KlassenKarte.svelte';

// Der Zähler im Kopf einer aufklappbaren Gruppe trägt die Tönung des tonalen Knopfs
// (ui/StatusChip, ton „tonal“), hier wie im Portal (FachKarte).
describe('Klassensatz: der Zähler im Kopf der Klasse', () => {
	it('ist tonal', () => {
		const { container } = render(KlassenKarte, {
			group: {
				className: '7a',
				books: [
					{ id: 'a', title: 'Natura' },
					{ id: 'b', title: 'Duden' }
				]
			},
			onToggle: () => {}
		});
		const zaehler = [...container.querySelectorAll('[data-chip]')].find((c) =>
			c.textContent?.includes('2 Bücher')
		);
		expect(zaehler?.className).toContain('bg-secondary-container');
	});
});
