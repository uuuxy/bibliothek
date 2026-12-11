import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import PassbildSucher from './PassbildSucher.svelte';

describe('PassbildSucher', () => {
	// Wie im Zuschnitt: Über dem Kamerabild stehen die Linien hell auf dunklem Grund, so wie Google
	// über einem Kamerabild zeichnet; das dunkle Schema gilt in beiden Designs.
	it('zeichnet Rahmen und Oval hell auf dunklem Grund, im hellen wie im dunklen Design', () => {
		const { getByTestId } = render(PassbildSucher, {
			bildform: 16 / 9,
			bildDa: true,
			onBild: () => {},
			onAufnehmen: () => {}
		});
		const rahmen = getByTestId('passbild-ausschnitt');
		const sucher = rahmen.closest('.schema-dunkel');

		expect(sucher?.querySelector('video')).not.toBeNull();
		expect(sucher?.classList.contains('bg-surface')).toBe(true);
		expect(
			[rahmen, rahmen.firstElementChild].map((l) => l?.classList.contains('border-on-surface'))
		).toEqual([true, true]);
		// Der Ring unter dem Oval ist so dicht wie Googles Schleier über dem Kamerabild
		// (#99000000, 60 %): Mit 32 % verschwände die Linie vor einer hellen Wand.
		expect(rahmen.firstElementChild?.classList.contains('outline-scrim/60')).toBe(true);
	});
});
