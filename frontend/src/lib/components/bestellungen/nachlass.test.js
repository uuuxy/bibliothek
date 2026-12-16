import { describe, it, expect } from 'vitest';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { nachlassFuer, nettoCent, summeNachNachlass, zeileCent } from './nachlass.js';

const TABELLE = 'internal/pkg/betrag/testdata/nachlass.json';

// Dieselben Fälle wie TestCent_NachNachlass in Go, in ganzen Cent. Aufwärts gesucht wie in
// menue.test.js: Vitest transformiert die Datei, import.meta.url trägt dort ein http-Schema.
/** @returns {{ preis: number, satz: number, menge: number, netto: number, zeile: number }[]} */
function faelle() {
	let verzeichnis = process.cwd();
	while (!existsSync(resolve(verzeichnis, TABELLE))) {
		const eltern = dirname(verzeichnis);
		if (eltern === verzeichnis) throw new Error(`${TABELLE} nicht gefunden`);
		verzeichnis = eltern;
	}
	return JSON.parse(readFileSync(resolve(verzeichnis, TABELLE), 'utf8'));
}

describe('Nachlass wie im Server', () => {
	it('rechnet jeden Fall der gemeinsamen Tabelle wie Go', () => {
		const liste = faelle();
		expect(liste.length).toBeGreaterThan(0);
		for (const f of liste) {
			const preis = f.preis / 100;
			expect(nettoCent(preis, f.satz), `${preis} € nach ${f.satz} %`).toBe(f.netto);
			expect(zeileCent(preis, f.menge, f.satz), `${f.menge} × ${preis} €`).toBe(f.zeile);
			expect(summeNachNachlass([{ menge: f.menge, preis }], f.satz)).toBe(f.zeile / 100);
		}
	});

	// Gerundet wird jede Zeile für sich, nicht erst die Summe: 10,29 € und 2 × 5,27 € bei 12 % sind
	// 9,0552 € und 9,2752 €, je Zeile 9,06 € und 9,28 €; die Summe zuerst gerundet ergäbe 18,33 €.
	it('zählt die Beträge der Zeilen zusammen, jede für sich gerundet', () => {
		const zeilen = [
			{ menge: 1, preis: 10.29 },
			{ menge: 2, preis: '5.27' }
		];
		expect(summeNachNachlass(zeilen, 12)).toBe(18.34);
	});

	it('nimmt den Satz des Topfs, wie der Server ihn nennt, ohne Lieferant keinen', () => {
		const lieferant = { nachlass_je_topf: { land: 12, schultraeger: 10, spende: 10 } };
		expect(nachlassFuer(lieferant, 'land')).toBe(12);
		expect(nachlassFuer(lieferant, 'spende')).toBe(10);
		expect(nachlassFuer(null, 'land')).toBeNull();
		expect(nachlassFuer({}, 'land')).toBeNull();
	});
});
