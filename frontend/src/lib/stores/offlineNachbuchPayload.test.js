import { describe, expect, it } from 'vitest';
import { baueNachbuchPayload } from './offlineNachbuchPayload.js';

/** @typedef {import('./offlineWarteschlange.js').OfflineEintrag} OfflineEintrag */

// Der Server bucht die Portion in ihrer Reihenfolge. Die Warteschlange ordnet nach der Wanduhr;
// sprang sie zwischen zwei Scans zurück, stünde eine Rückgabe vor ihrer Ausleihe.
describe('baueNachbuchPayload', () => {
	it('ordnet nach dem Uhr-Anker, wenn die Wanduhr zwischen zwei Scans zurücksprang', () => {
		const anker = Math.round(performance.now());
		const ursprung = Math.round(performance.timeOrigin ?? 0);
		/** @type {OfflineEintrag} */
		const ausleihe = {
			id: 'ausleihe',
			art: 'ausleihe',
			barcode: 'B-10234',
			leser_id: 'L-1',
			gescannt_am: Date.now(),
			mono: anker - 20000,
			ursprung
		};
		// Zehn Sekunden später gescannt, aber die Wanduhr ging da fünf Minuten nach.
		/** @type {OfflineEintrag} */
		const rueckgabe = {
			id: 'rueckgabe',
			art: 'rueckgabe',
			barcode: 'B-10234',
			leser_id: null,
			gescannt_am: Date.now() - 5 * 60 * 1000,
			mono: anker - 10000,
			ursprung
		};

		// So liefert ladeWarteschlange die beiden: nach der Wanduhr, die Rückgabe zuerst.
		const { eintraege } = baueNachbuchPayload([rueckgabe, ausleihe]);

		expect(eintraege.map((e) => e.schluessel)).toEqual(['ausleihe', 'rueckgabe']);
		expect(Date.parse(eintraege[1].gescannt_am) - Date.parse(eintraege[0].gescannt_am)).toBe(10000);
	});
});
