import { describe, it, expect, vi } from 'vitest';
import { erzeugeLeserAuswahl } from './leserAuswahl.svelte.js';

// Der Haken an der Zeile der Leserdatei legt fest, wessen Ausweis gedruckt wird.
describe('Auswahl der Leserdatei', () => {
	it('schaltet eine Zeile an und wieder aus', () => {
		const auswahl = erzeugeLeserAuswahl(() => [{ id: 'l1' }, { id: 'l2' }]);

		auswahl.umschalten('l1');
		expect(auswahl.markierte.map((/** @type {any} */ l) => l.id)).toEqual(['l1']);

		auswahl.umschalten('l1');
		expect(auswahl.markierte).toEqual([]);
	});

	// Ein Wechsel von Suche, Jahrgang oder Reiter leert sie (docs/sweeps.md, „Unsichtbar markiert“):
	// Sonst stünde sie nach der Rückkehr zur alten Suche wieder da.
	it('wird beim Wechsel der Ansicht leer, und der Wechsel geschieht', () => {
		const auswahl = erzeugeLeserAuswahl(() => [{ id: 'l1' }]);
		const wechsel = vi.fn();
		auswahl.umschalten('l1');

		auswahl.leereUnd(wechsel)('ehemalige');
		expect(auswahl.auswahl.size).toBe(0);
		expect(wechsel).toHaveBeenCalledWith('ehemalige');
	});
});
