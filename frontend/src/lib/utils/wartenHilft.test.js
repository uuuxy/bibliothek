import { describe, it, expect } from 'vitest';
import { wartenHilft } from './wartenHilft.js';

describe('wartenHilft', () => {
	it('hilft bei Störung des Servers, Überlast und Sperre', () => {
		for (const status of [500, 502, 503, 504, 429, 423]) expect(wartenHilft(status)).toBe(true);
	});

	it('hilft nicht bei einer Ablehnung des Auftrags', () => {
		for (const status of [400, 401, 403, 404, 409, 413, 422])
			expect(wartenHilft(status)).toBe(false);
	});
});
