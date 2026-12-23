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

	// „0 Exemplare“ läse sich, als hätte niemand bestellt. Der Zähler sagt dann dasselbe wie die
	// Kacheln darunter; ist schon etwas da, zählt er das.
	it.each([
		{ gesamt: 0, imZulauf: 24, soll: '24 bestellt' },
		{ gesamt: 3, imZulauf: 24, soll: '3 Exemplare' }
	])(
		'sagt „$soll“ bei $gesamt vorhandenen und $imZulauf bestellten',
		({ gesamt, imZulauf, soll }) => {
			const { container } = render(FachKarte, {
				fach: { fach: 'Biologie', titel: 1, gesamt, verliehen: 0, imZulauf },
				buecher: [],
				exportUrl: '/api/portal/schulbuecher.pdf',
				onToggle: () => {}
			});
			expect(container.querySelector('[data-chip]')?.textContent?.trim()).toBe(soll);
		}
	);
});
