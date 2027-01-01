import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import Wasserzeichen from './Wasserzeichen.svelte';

// An der Theke endet der Rollbereich über dem Rand des Fensters, im Katalog rollt die ganze Seite:
// „fixed“ zöge das Zeichen dort hinter den Büchern mit, „absolute“ schnitte es an der Theke ab.
describe('Wasserzeichen', () => {
	it.each([
		[{}, 'absolute'],
		[{ amFenster: true }, 'fixed']
	])('steht mit %o als „%s“', (props, lage) => {
		const marke = render(Wasserzeichen, props).container.querySelector('[aria-hidden="true"]');
		expect(marke?.classList.contains(lage)).toBe(true);
	});
});
