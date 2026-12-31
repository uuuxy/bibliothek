import { describe, it, expect } from 'vitest';
import {
	aufgedruckteNummer,
	dekodiereAltsoftwareEtikett,
	gescannteNummer
} from './altsoftwareEtikett.js';
import pruefung from './altsoftwareEtikett.faelle.json';

// Die Theke rechnet ein Etikett aus der bisherigen Bibliothekssoftware ohne Netz genauso zurück wie der Server
// (internal/pkg/altetikett/altetikett.go). Beide Seiten lesen dieselben Fälle; der Go-Test
// altetikett_zwilling_test.go prüft zusätzlich, dass diese Datei sie einliest.
describe('dekodiereAltsoftwareEtikett', () => {
	it.each(pruefung.faelle)('$fall: „$scan"', ({ scan, nummer }) => {
		expect(dekodiereAltsoftwareEtikett(scan)).toBe(nummer);
	});

	it('hat gültige und ungültige Fälle', () => {
		expect(pruefung.faelle.filter((f) => f.nummer !== null).length).toBeGreaterThan(4);
		expect(pruefung.faelle.filter((f) => f.nummer === null).length).toBeGreaterThan(4);
	});
});

// Bildschirm und Papier nennen bei jeder Nummer dasselbe: die gedruckte.
describe('aufgedruckteNummer', () => {
	it.each(pruefung.faelle)('$fall: „$scan"', ({ scan, aufdruck }) => {
		expect(aufgedruckteNummer(scan)).toBe(aufdruck);
	});

	it.each(['B-00100', 'LMF-9783060158423-001', 'G-17', 'S-1001', 'B12345678901', '91524'])(
		'lässt %s, wie es ist',
		(nummer) => expect(aufgedruckteNummer(nummer)).toBe(nummer)
	);

	it('ein Scan ohne Buch dazu bleibt ganz, wenn er eine ISBN sein kann', () => {
		expect(aufgedruckteNummer('9783100012357')).toBe('97831');
		expect(gescannteNummer('9783100012357')).toBe('9783100012357');
		expect(gescannteNummer('7688700012351')).toBe('76887');
		expect(gescannteNummer('B-00100')).toBe('B-00100');
	});

	it('ohne Nummer steht nichts da', () => {
		expect(aufgedruckteNummer(undefined)).toBe('');
		expect(aufgedruckteNummer(null)).toBe('');
	});
});
