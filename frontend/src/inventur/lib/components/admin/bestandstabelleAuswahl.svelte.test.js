import { describe, it, expect, vi } from 'vitest';
import { erzeugeAuswahl } from './bestandstabelleAuswahl.svelte.js';

/** Kennungen wie in der Datenbank: UUIDs, 36 Zeichen. @param {number} n */
const zeilen = (n) => Array.from({ length: n }, () => ({ id: crypto.randomUUID() }));

// Die Markierung bleibt auf die sichtbaren Zeilen beschränkt. Der Abgleich suchte jede markierte
// Kennung mit includes in der Liste der sichtbaren: Bei 11.000 markierten und sichtbaren Titeln
// kostete jeder Tastendruck in der Suche 0,6 s, bei 20.000 fast 2 s.
describe('Markierung der Bestandstabelle', () => {
	it('behält beim Abgleich nur die Kennungen sichtbarer Zeilen', () => {
		const fuenf = zeilen(5);
		const auswahl = erzeugeAuswahl();
		auswahl.alleUmschalten(fuenf);
		auswahl.angleichen(fuenf.slice(0, 3));
		expect([...auswahl.ids].sort()).toEqual(
			fuenf
				.slice(0, 3)
				.map((z) => z.id)
				.sort()
		);
	});

	// Gezählt wird das Suchen, nicht die Zeit: Unter Last lag das Verhältnis zweier Messungen auch am
	// richtigen Code über der Grenze.
	it('sucht keine Kennung einzeln in der Liste der sichtbaren', () => {
		const alle = zeilen(200);
		const auswahl = erzeugeAuswahl();
		auswahl.alleUmschalten(alle);
		const suchen = /** @type {const} */ (['includes', 'indexOf', 'some', 'find', 'findIndex']).map(
			(name) => vi.spyOn(Array.prototype, name)
		);
		auswahl.angleichen(alle);
		const gesucht = suchen.map((s) => s.mock.calls.length);
		vi.restoreAllMocks();
		expect(auswahl.anzahl).toBe(200);
		expect(Math.max(...gesucht)).toBeLessThan(10);
	});
});
