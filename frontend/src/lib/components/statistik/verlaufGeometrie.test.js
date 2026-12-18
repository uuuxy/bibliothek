import { describe, it, expect } from 'vitest';
import { einblendungLinks } from './verlaufGeometrie.js';

// Die Einblendung steht mittig über dem Monat; am Rand rückt sie nach innen, damit sie ganz in
// der Fläche bleibt. Mittig über dem letzten Monat ragte sie rechts hinaus.
describe('einblendungLinks', () => {
	it('steht mittig über einem Monat in der Mitte', () => {
		expect(einblendungLinks(300, 100, 600)).toBe(250);
	});

	it('rückt am rechten Rand nach innen', () => {
		expect(einblendungLinks(590, 160, 600)).toBe(440);
	});

	it('rückt am linken Rand nach innen', () => {
		expect(einblendungLinks(20, 160, 600)).toBe(0);
	});
});
