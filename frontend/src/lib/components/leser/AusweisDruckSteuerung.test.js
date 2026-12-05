import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import AusweisDruckSteuerung from './AusweisDruckSteuerung.svelte';

// Ein zweiter Klick vor dem Ende des Drucks schickte den Etikettenbogen noch einmal und öffnete ihn
// in einem zweiten Tab, bei einer um 2,5 s verzögerten Antwort gleich in Chromium, Firefox und
// WebKit; wie „A4-Bogen drucken" in Etikettendruck.svelte.
describe('AusweisDruckSteuerung: Drucken', () => {
	// Der Knopf heißt auf dem Klebebogen wie bei der Karte: „Etiketten“ sind im Programm die
	// Buch-Etiketten, und an der Leserdatei las sich der Knopf so, als druckte er die.
	const name = 'Ausweise drucken';
	for (const etikettModus of [true, false]) {
		it(`${etikettModus ? 'Klebebogen' : 'Karte'}: „${name}“ nimmt bis zum Ende des Drucks keinen zweiten Klick an`, async () => {
			/** @type {() => void} */
			let fertig = () => {};
			const onDrucken = vi.fn(() => new Promise((weiter) => (fertig = () => weiter(undefined))));
			const screen = render(AusweisDruckSteuerung, {
				ohneDatum: 0,
				etikettModus,
				onDrucken
			});
			const knopf = /** @type {HTMLButtonElement} */ (
				screen.getByRole('button', { name: new RegExp(name) })
			);

			await fireEvent.click(knopf);
			await fireEvent.click(knopf);

			expect(onDrucken).toHaveBeenCalledTimes(1);
			expect(knopf.disabled, 'gesperrt, solange der Druck läuft').toBe(true);
			fertig();
			await waitFor(() => expect(knopf.disabled, 'nach dem Druck wieder frei').toBe(false));
			await fireEvent.click(knopf);
			expect(onDrucken).toHaveBeenCalledTimes(2);
		});
	}
});
