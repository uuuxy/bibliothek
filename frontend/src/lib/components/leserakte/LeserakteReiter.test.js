import { describe, it, expect, vi } from 'vitest';
import { fireEvent, render, within } from '@testing-library/svelte';
import LeserakteReiter from './LeserakteReiter.svelte';

// Die Zahl der Ausleihen steht rechts neben den Reitern, nicht in einer eigenen Zeile über der Liste.
describe('Reiter der Leserakte', () => {
	/** @param {number} ausleihen @param {string} [art] */
	const leser = (ausleihen, art = 'schueler') => ({
		art,
		entliehene_buecher: Array.from({ length: ausleihen }, () => ({}))
	});
	const zeige = (props) =>
		render(LeserakteReiter, {
			aktiv: 'ausleihen',
			onwahl: () => {},
			leser: leser(11),
			gebuehren: 0,
			...props
		});

	// Was eine Lehrkraft für ihre Klassen reserviert, steht unter „Anfragen“, nicht in ihrer Akte.
	it.each([
		['schueler', 'Ausleihen & Reservierungen'],
		['lehrkraft', 'Ausleihen'],
		['praktikum', 'Ausleihen']
	])('heißt bei „%s“ zuerst „%s“', (art, name) => {
		const reiter = zeige({ leser: leser(1, art) }).getAllByRole('tab');
		expect(reiter.map((r) => r.textContent?.trim())).toEqual([
			name,
			'Gebühren & Schäden',
			'Stammdaten & Adresse'
		]);
	});

	it.each([
		[0, '0 Ausleihen'],
		[1, '1 Ausleihe'],
		[11, '11 Ausleihen']
	])('nennt %i im Reiter der Ausleihen als „%s“', (ausleihen, text) => {
		expect(zeige({ leser: leser(ausleihen) }).getByText(text)).toBeTruthy();
	});

	it.each(['gebuehren', 'stammdaten'])('schweigt im Reiter „%s“', (aktiv) => {
		expect(zeige({ aktiv }).queryByText('11 Ausleihen')).toBeNull();
	});

	// Eine Reiterleiste enthält nur Reiter; der Text steht daneben.
	it('steht neben der Leiste, nicht in ihr', () => {
		const screen = zeige({});
		const leiste = screen.getByRole('tablist', { name: 'Leserakte' });
		expect(within(leiste).getAllByRole('tab')).toHaveLength(3);
		expect(screen.getAllByRole('tab')).toHaveLength(3);
		expect(leiste.textContent).not.toContain('11 Ausleihen');
		expect(leiste.parentElement?.contains(screen.getByText('11 Ausleihen'))).toBe(true);
	});

	it('behält die Leiste beim Wechsel, damit der Fokus am gewählten Reiter bleibt', async () => {
		const onwahl = vi.fn();
		const screen = zeige({ onwahl });
		const leiste = screen.getByRole('tablist');
		await fireEvent.click(screen.getByRole('tab', { name: 'Stammdaten & Adresse' }));
		expect(onwahl).toHaveBeenCalledWith('stammdaten');
		await screen.rerender({ aktiv: 'stammdaten' });
		expect(screen.getByRole('tablist')).toBe(leiste);
	});

	it('zählt offene Gebühren am Reiter', () => {
		const screen = zeige({ gebuehren: 3 });
		expect(screen.getByRole('tab', { name: /Gebühren & Schäden/ }).textContent).toContain('3');
	});
});
