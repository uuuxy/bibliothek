import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import FachKarte from './FachKarte.svelte';

// Der Zähler im Kopf einer aufklappbaren Gruppe trägt die Tönung des tonalen Knopfs
// (ui/StatusChip, ton „tonal“), hier wie bei den Klassensätzen (KlassenKarte).
describe('Portal: der Zähler im Kopf eines Fachs', () => {
	it('ist tonal', () => {
		const { container } = render(FachKarte, {
			fach: { fach: 'Biologie', titel: 1, gesamt: 3, verliehen: 0 },
			buecher: [],
			exportUrl: '/api/portal/schulbuecher.pdf',
			onToggle: () => {}
		});
		const zaehler = [...container.querySelectorAll('[data-chip]')].find((c) =>
			c.textContent?.includes('3 Exemplare')
		);
		expect(zaehler?.className).toContain('bg-secondary-container');
	});
});
