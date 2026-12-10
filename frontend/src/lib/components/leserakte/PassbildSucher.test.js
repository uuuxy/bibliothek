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
	});
});
