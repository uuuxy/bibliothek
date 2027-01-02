import { describe, it, expect } from 'vitest';
import { scanTreffer, scanUebernehmen } from './scanTreffer.js';

// Ein gescannter ISBN-Code soll den Titel ohne weiteren Handgriff in die Übernahme legen
// (Betreiber-Entscheidung 18.09.2026: „direkt in den Warenkorb, sonst macht es ja keinen
// Sinn — ob ich den Titel suche oder die ISBN scanne, ist sonst egal").
//
// Die Kehrseite ist der Grund für diese Datei: Wer ohne Rückfrage übernimmt, darf sich
// nicht irren. Deshalb steht hier beides — wann übernommen wird UND wann ausdrücklich
// nicht.
const buch = (isbn, titel = 'Titel') => ({ isbn, titel, source: 'local' });

describe('scanTreffer', () => {
	it('nimmt den Treffer, dessen ISBN dem Scan entspricht — auch mit Bindestrichen', () => {
		const liste = [buch('978-3-06-013076-4', 'Richtig'), buch('9783060999999', 'Falsch')];
		expect(scanTreffer('9783060130764', liste)?.titel).toBe('Richtig');
	});

	// So antwortet die Suche auf jedes Buch, das die Schule schon hat und die DNB kennt.
	it('nimmt den Titel des Katalogs, wenn die DNB dasselbe Buch noch einmal nennt', () => {
		const vonDNB = { ...buch('978-3-06-013076-4', 'Aus der DNB'), source: 'dnb' };
		expect(scanTreffer('9783060130764', [buch('9783060130764'), vonDNB])?.source).toBe('local');
		const andererSatz = { ...buch('9783060999999', 'Der Band davor'), source: 'dnb' };
		expect(scanTreffer('9783060130764', [andererSatz, vonDNB])?.titel).toBe('Aus der DNB');
		expect(scanTreffer('9783060130764', [vonDNB, vonDNB])).toBeNull();
	});

	// Ein Spiel oder ein Film trägt eine EAN, die keine ISBN ist.
	it('erkennt auch eine Nummer, die nicht mit 978 beginnt', () => {
		const liste = [buch('9783060999999', 'Falsch'), buch('4006381333931', 'Spiel')];
		expect(scanTreffer('4006381333931', liste)?.titel).toBe('Spiel');
	});

	it('erkennt das Buch auch, wenn sein Satz die ISBN zehnstellig nennt', () => {
		const liste = [buch('9783060999999', 'Falsch'), buch('3-06-013076-0', 'Richtig')];
		expect(scanTreffer('9783060130764', liste)?.titel).toBe('Richtig');
	});

	it('nimmt den einzigen Treffer, auch wenn er keine ISBN trägt', () => {
		expect(scanTreffer('9783060130764', [buch('', 'Einziger')])?.titel).toBe('Einziger');
	});

	it('übernimmt NICHTS, wenn mehrere Ausgaben dieselbe ISBN tragen', () => {
		const doppelt = [buch('9783060130764', 'Ausgabe A'), buch('9783060130764', 'Ausgabe B')];
		expect(scanTreffer('9783060130764', doppelt)).toBeNull();
	});

	it('übernimmt NICHTS bei mehreren Treffern ohne passende ISBN', () => {
		expect(scanTreffer('9783060130764', [buch('111'), buch('222')])).toBeNull();
	});

	it('übernimmt NICHTS ohne Treffer — und stolpert nicht über fehlende Listen', () => {
		expect(scanTreffer('9783060130764', [])).toBeNull();
		expect(scanTreffer('9783060130764', undefined)).toBeNull();
	});

	// Zu „B-45781“ nennt die DNB genau ein Buch, ein fremdes: Übernommen stünde es im Katalog.
	it('übernimmt zu einem Etikett oder Ausweis nichts, auch nicht den einzigen Treffer', () => {
		const fremd = { ...buch('978-3-319-45781-9', 'Advances on Mechanics'), source: 'dnb' };
		expect(scanTreffer('B-45781', [fremd])).toBeNull();
		expect(scanTreffer('20010037', [buch('9783200100374', 'Ein Stück der ISBN')])).toBeNull();
		expect(scanTreffer('SCHULE', [buch('', 'Ohne ISBN')])).toBeNull();
	});
});

describe('scanUebernehmen', () => {
	/** @param {any[]} treffer */
	const store = (treffer) => ({ showDropdown: true, sucheSofort: async () => treffer });

	it('sucht sofort und übergibt den eindeutigen Treffer zur Übernahme', async () => {
		const s = store([buch('9783060130764', 'Gescannt')]);
		let uebernommen = /** @type {any} */ (null);
		const direkt = await scanUebernehmen('9783060130764', s, (t) => (uebernommen = t));
		expect(direkt).toBe(true);
		expect(uebernommen?.titel).toBe('Gescannt');
		// Die Liste wird zugeklappt — sonst stünde sie über der offenen Übernahme.
		expect(s.showDropdown).toBe(false);
	});

	it('lässt die Trefferliste stehen, wenn der Scan nicht eindeutig ist', async () => {
		const s = store([buch('111', 'A'), buch('222', 'B')]);
		let uebernommen = /** @type {any} */ (null);
		const direkt = await scanUebernehmen('9783060130764', s, (t) => (uebernommen = t));
		expect(direkt).toBe(false);
		expect(uebernommen).toBeNull();
		expect(s.showDropdown).toBe(true);
	});
});
