import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import LeserAusleihenListe from './LeserAusleihenListe.svelte';

// Ein gesuchtes Buch trägt in der Akte „Gesucht“; die Sprechblase sagt, seit wann und dass es
// nicht gemahnt wird (internal/repository/ausleihe_gesucht.go).
describe('Ausleihliste: gesucht', () => {
	/** @param {string} id @param {string} titel @param {string} [gesuchtSeit] */
	const zeile = (id, titel, gesuchtSeit) => ({
		id,
		ausleihe_id: `a-${id}`,
		barcode_id: `B-${id}`,
		titel,
		ausgeliehen_am: '2026-11-01T10:00:00Z',
		rueckgabe_frist: '2026-12-01T10:00:00Z',
		gesucht_seit: gesuchtSeit
	});

	it('zeigt „Gesucht“ nur an der gesuchten Ausleihe', () => {
		const screen = render(LeserAusleihenListe, {
			ausleihen: [zeile('1', 'Andorra', '2026-12-15T09:00:00Z'), zeile('2', 'Momo')]
		});
		const chips = screen.getAllByText('Gesucht');
		expect(chips).toHaveLength(1);
		expect(chips[0].closest('tr')?.textContent).toContain('Andorra');
		expect(chips[0].closest('[data-tip]')?.getAttribute('data-tip')).toBe(
			'Seit 15.12.2026 unter „Meldungen“, wird nicht gemahnt'
		);
	});
});
