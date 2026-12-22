import { describe, it, expect } from 'vitest';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { ausleiheGesperrt, leserStatus } from './sperrStatus.js';

// Das eine Anzeige-Prädikat folgt der Regel der Theke (pruefeAusleihSperren): die zwei
// Sperren am Leser zählen, ein Kollege wird nie gesperrt (16.09. und 24.09.2026). Zeigte die
// Akte eine alte Sperre an einem Kollegen als „Gesperrt", obwohl die Theke ihm alles
// ausgibt, wären es wieder zwei Wahrheiten — der Befund vom 31.08.2026.
describe('ausleiheGesperrt', () => {
	it('zählt beide Sperren am Schüler', () => {
		expect(ausleiheGesperrt({ art: 'schueler', is_manually_blocked: true })).toBe(true);
		expect(ausleiheGesperrt({ art: 'schueler', ist_gesperrt: true })).toBe(true);
		expect(ausleiheGesperrt({ art: 'schueler' })).toBe(false);
	});

	it('nennt einen Kollegen nie gesperrt, auch mit alter Sperre', () => {
		for (const art of ['lehrkraft', 'liv']) {
			expect(ausleiheGesperrt({ art, is_manually_blocked: true, ist_gesperrt: true })).toBe(false);
		}
	});

	it('liest eine Zeile ohne Art als Schüler — so liefert sie die Sicht schueler', () => {
		expect(ausleiheGesperrt({ is_manually_blocked: true })).toBe(true);
	});
});

const FAELLE = 'internal/repository/testdata/leser_status.json';

// Dieselben Fälle wie TestLeserSortierung_NachStatus in Go: Die Anzeige zeigt Status und Sperre,
// nach denen der Server sortiert. Aufwärts gesucht wie in nachlass.test.js.
/** @returns {{ fall: string, art: string, ist_gesperrt: boolean, is_manually_blocked: boolean, ueberfaellig: boolean, forderung: boolean, status: string, sperre: boolean }[]} */
function faelle() {
	let verzeichnis = process.cwd();
	while (!existsSync(resolve(verzeichnis, FAELLE))) {
		const eltern = dirname(verzeichnis);
		if (eltern === verzeichnis) throw new Error(`${FAELLE} nicht gefunden`);
		verzeichnis = eltern;
	}
	return JSON.parse(readFileSync(resolve(verzeichnis, FAELLE), 'utf8'));
}

describe('leserStatus und Sperre wie im Server', () => {
	it('zeigt jeden Fall der gemeinsamen Tabelle wie Go', () => {
		const alle = faelle();
		expect(alle.length).toBeGreaterThan(0);
		for (const f of alle) {
			const leser = {
				...f,
				ueberfaellig_count: f.ueberfaellig ? 1 : 0,
				forderung_offen: f.forderung
			};
			expect(leserStatus(leser), f.fall).toBe(f.status);
			expect(ausleiheGesperrt(leser), f.fall).toBe(f.sperre);
		}
	});
});
