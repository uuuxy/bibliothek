import { describe, it, expect } from 'vitest';
import { werUndWann } from './zettelDruck.js';

describe('werUndWann', () => {
	it('nennt, wer den Stapel wollte und seit wann', () => {
		expect(werUndWann('Angefragt', 'Frau Muster', '01.10.2026')).toBe(
			'Angefragt von Frau Muster am 01.10.2026'
		);
		expect(werUndWann('Gemeldet', undefined, '01.10.2026')).toBe('Gemeldet am 01.10.2026');
		expect(werUndWann('Angefragt', 'Frau Muster', '')).toBe('Angefragt von Frau Muster');
		expect(werUndWann('Angefragt', '', undefined)).toBe('');
	});
});
