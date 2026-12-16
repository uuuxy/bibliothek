import { describe, it, expect } from 'vitest';
import { dekodiereAltsoftwareEtikett } from './altsoftwareEtikett.js';
import pruefung from './altsoftwareEtikett.faelle.json';

// Die Theke rechnet ein Etikett aus der bisherigen Bibliothekssoftware ohne Netz genauso zurück wie der Server
// (internal/service/altsoftware_etikett.go). Beide Seiten lesen dieselben Fälle; der Go-Test
// altsoftware_etikett_zwilling_test.go prüft zusätzlich, dass diese Datei sie einliest.
describe('dekodiereAltsoftwareEtikett', () => {
	it.each(pruefung.faelle)('$fall: „$scan"', ({ scan, nummer }) => {
		expect(dekodiereAltsoftwareEtikett(scan)).toBe(nummer);
	});

	it('hat gültige und ungültige Fälle', () => {
		expect(pruefung.faelle.filter((f) => f.nummer !== null).length).toBeGreaterThan(4);
		expect(pruefung.faelle.filter((f) => f.nummer === null).length).toBeGreaterThan(4);
	});
});
