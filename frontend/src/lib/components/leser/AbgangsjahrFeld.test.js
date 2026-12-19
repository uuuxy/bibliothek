import { describe, it, expect, vi, afterEach } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';
import AbgangsjahrFeld from './AbgangsjahrFeld.svelte';

// „Neu berechnen" rechnet das Abgangsjahr aus der Klasse (abgangsjahr.js, geprüft in
// abgangsjahr.test.js). Am 1. August beginnt das neue Schuljahr, dann rückt der Abschluss einer
// Klasse ein Jahr weiter. „9a" hat keinen Zweigbuchstaben und endet wie im Server mit 13.
describe('AbgangsjahrFeld: Neu berechnen', () => {
	afterEach(() => vi.useRealTimers());

	it.each([
		['am letzten Tag des Schuljahrs', new Date(2026, 6, 31), '2030'],
		['am ersten Tag des neuen Schuljahrs', new Date(2026, 7, 1), '2031']
	])('%s', async (_wann, heute, soll) => {
		vi.useFakeTimers({ now: heute, toFake: ['Date'] });
		const feld = render(AbgangsjahrFeld, {
			leser: { id: 's1', klasse: '9a', abgaenger_jahr: 2000 },
			darfBearbeiten: true
		});

		await fireEvent.click(feld.getByRole('button', { name: /^Abgang 2000/ }));
		await fireEvent.click(feld.getByRole('button', { name: 'Neu berechnen' }));

		expect(/** @type {HTMLInputElement} */ (feld.getByLabelText('Abgangsjahr')).value).toBe(soll);
	});

	// Ein ehemaliger Kollege hat ein Abgangsjahr, aber keine Klasse: Gerechnet käme das Jahr eines
	// 13. Jahrgangs heraus.
	it('steht beim Kollegen nicht da', async () => {
		const feld = render(AbgangsjahrFeld, {
			leser: { id: 'k1', art: 'lehrkraft', ist_abgaenger: true, abgaenger_jahr: 2026 },
			darfBearbeiten: true
		});
		await fireEvent.click(feld.getByRole('button', { name: /^Abgang 2026/ }));

		expect(feld.getByLabelText('Abgangsjahr')).toBeTruthy();
		expect(feld.queryByRole('button', { name: 'Neu berechnen' })).toBeNull();
	});
});
