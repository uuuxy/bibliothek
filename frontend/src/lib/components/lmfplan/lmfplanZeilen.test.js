import { describe, it, expect } from 'vitest';
import {
	einordnen,
	nachbarZeile,
	festWechseln,
	klassenTeile,
	klasseRaus,
	klasseTauschen,
	tagGehtWeiter,
	verschiebe,
	zusammenlegen
} from './lmfplanZeilen.js';
import pruefung from './lmfplanZeilen.faelle.json';

// Die Nachbar-Regel (06.09.2026): Eine Klasse, die in den Plan kommt, landet hinter der
// letzten Klasse desselben Jahrgangs und Zweigs — nicht am Ende, von wo man sie durch
// sechzig Zeilen schieben müsste. Das ist die Antwort auf „es steht oben was und unten
// was" , nach dem Vorbild von Google Forms und Slides (Neues kommt hinter das,
// woran man arbeitet).
const z = (/** @type {string[]} */ ...klassen) => ({ klassen, vermerk: '', fest: null });

describe('lmfplanZeilen.einordnen', () => {
	const plan = [z('10R1', '10R2'), z('09H1'), z('06F1'), z('06F2'), z('06G1'), z('05F1')];

	it('setzt die Klasse hinter die letzte des gleichen Jahrgangs und Zweigs', () => {
		const { zeilen, index } = einordnen(plan, '06F3');
		expect(index).toBe(4);
		expect(zeilen[4].klassen).toEqual(['06F3']);
		expect(zeilen[3].klassen).toEqual(['06F2']);
		expect(zeilen[5].klassen).toEqual(['06G1']);
	});

	it('ohne gleichen Zweig hinter die letzte des Jahrgangs', () => {
		const { index } = einordnen(plan, '06H1');
		expect(index).toBe(5); // hinter 06G1
	});

	// Auf die erste Zeile gezogen, steht die Klasse ganz oben, nicht nach der Nachbar-Regel.
	it('setzt eine auf die erste Zeile gezogene Klasse ganz oben ein', () => {
		const { zeilen, index } = einordnen(plan, '06F3', 0);
		expect(index).toBe(0);
		expect(zeilen[0].klassen).toEqual(['06F3']);
	});

	it('ohne Jahrgang im Plan hinter die letzte Klasse — auch Klassen ohne Jahrgangszahl', () => {
		expect(einordnen(plan, '08G1').index).toBe(plan.length);
		expect(einordnen(plan, 'ET1').index).toBe(plan.length);
	});

	// Die Pläne der Schule enden mit Zeilen ohne Klasse; eine Klasse dahinter wäre nach dem
	// Aufräumen dran. Neue Jahrgänge und die Oberstufe kommen deshalb davor.
	it('setzt eine Klasse ohne Nachbarn vor die Zeilen ohne Klasse am Schluss', () => {
		const schluss = { klassen: [], vermerk: 'Aufräumen', fest: null };
		const mitSchluss = [...plan, { ...schluss, vermerk: 'Nachzügler' }, schluss];
		expect(einordnen(mitSchluss, '08G1').index).toBe(plan.length);
		expect(einordnen(mitSchluss, 'E1').index).toBe(plan.length);
		expect(einordnen([schluss], '05G1').index).toBe(0);
		expect(einordnen([], '05G1').index).toBe(0);
	});

	// „ET1“ hat keine Jahrgangszahl. Steht so eine Klasse schon im Plan, zählt sie für die
	// Nachbar-Regel nicht mit und hält das Einordnen der übrigen nicht auf.
	it('übergeht Klassen ohne Jahrgangszahl, die schon im Plan stehen', () => {
		const mitEt = [z('ET1'), z('06F1'), z('12T', 'ET2'), z('06F2')];
		expect(nachbarZeile(mitEt, '06F3')).toBe(3);
		expect(einordnen(mitEt, '06F3').index).toBe(4);
	});

	it('findet den Jahrgang auch in einer geteilten Stunde und ohne führende Null', () => {
		expect(nachbarZeile(plan, '10R3')).toBe(0);
		expect(nachbarZeile(plan, '5f2')).toBe(5);
		expect(klassenTeile('5f2')).toEqual({ jahrgang: 5, zweig: 'F' });
	});

	// Dieselben Fälle rechnet der Vorschlag des Servers fürs nächste Schuljahr
	// (lmf_plan_reihenfolge_test.go): Eine neue Klasse steht dort, wo der Planer sie hinsetzt.
	it('wählt in den geteilten Fällen dieselbe Stelle wie der Vorschlag des Servers', () => {
		expect(pruefung.faelle.length).toBeGreaterThanOrEqual(15);
		for (const f of pruefung.faelle) {
			const zeilen = f.zeilen.map((klassen) => z(...klassen));
			expect(nachbarZeile(zeilen, f.klasse), JSON.stringify(f)).toBe(f.nachbar);
		}
	});

	it('nimmt eine ausdrückliche Stelle vor der Regel (Ziehen auf eine Zeile)', () => {
		const { zeilen, index } = einordnen(plan, '06F3', 1);
		expect(index).toBe(1);
		expect(zeilen[1].klassen).toEqual(['06F3']);
		expect(zeilen).toHaveLength(plan.length + 1);
	});

	it('verändert die Eingabe nicht', () => {
		const vorher = JSON.stringify(plan);
		einordnen(plan, '06F3');
		verschiebe(plan, 0, 3);
		zusammenlegen(plan, 1);
		expect(JSON.stringify(plan)).toBe(vorher);
	});
});

describe('lmfplanZeilen.klasseRaus', () => {
	it('lässt die Zeile stehen, solange eine Klasse oder ein Vermerk bleibt', () => {
		const plan = [z('A', 'B'), { klassen: ['C'], vermerk: 'Raum 12', fest: null }];
		expect(klasseRaus(plan, 0, 'A')[0].klassen).toEqual(['B']);
		expect(klasseRaus(plan, 1, 'C')).toHaveLength(2);
		expect(klasseRaus(plan, 1, 'C')[1].klassen).toEqual([]);
	});

	it('nimmt die Zeile weg, wenn weder Klasse noch Vermerk bleibt', () => {
		const plan = [z('A'), z('B')];
		expect(klasseRaus(plan, 0, 'A').map((x) => x.klassen[0])).toEqual(['B']);
	});
});

describe('lmfplanZeilen.verschiebe', () => {
	it('lässt die Zeilen stehen, wenn Start oder Ziel nicht taugen', () => {
		const plan = [z('A'), z('B')];
		for (const [von, nach] of [
			[1, 1],
			[0, -1],
			[0, 2],
			[-1, 0],
			[2, 0]
		]) {
			expect(verschiebe(plan, von, nach), `von ${von} nach ${nach}`).toBe(plan);
		}
	});

	it('an den Anfang und ans Ende — die weiten Wege aus dem Zeilenmenü', () => {
		const plan = [z('A'), z('B'), z('C'), z('D')];
		expect(verschiebe(plan, 3, 0).map((x) => x.klassen[0])).toEqual(['D', 'A', 'B', 'C']);
		expect(verschiebe(plan, 0, 3).map((x) => x.klassen[0])).toEqual(['B', 'C', 'D', 'A']);
		expect(verschiebe(plan, 1, 9)).toBe(plan);
	});
});

// bewusstDraussen: Gespeicherte Auslassungen UND die Regel der Art klappen ein — auch bei
// einem laufenden Plan, der die Klassen nie kannte (06.09.2026: ein Plan mit alten
// Klassennamen bot sonst 60 Chips offen an). Was keine Regel hat, bleibt offen.
describe('lmfplanDienst.bewusstDraussen', () => {
	it('klappt gespeicherte Auslassungen und die Regel ein, lässt den Rest offen', async () => {
		const { bewusstDraussen } = await import('./lmfplanDienst.js');
		const laufend = bewusstDraussen(
			/** @type {any} */ ({
				plan: { id: 'p' },
				vorbei: false,
				ausgelassen: ['12T1'],
				vorschlag: { ausgelassen: ['13T1'] },
				ausgelassen_regel: ['06F1', 'ET1']
			})
		);
		expect(laufend('12T1')).toBe(true); // gespeichert
		expect(laufend('6f1')).toBe(true); // Regel, über den Normschlüssel
		expect(laufend('13T1')).toBe(false); // Vorschlag zählt bei laufendem Plan nicht
		expect(laufend('05F1')).toBe(false); // keine Regel: offen
		const neu = bewusstDraussen(
			/** @type {any} */ ({ plan: null, vorschlag: { ausgelassen: ['13T1'] } })
		);
		expect(neu('13T1')).toBe(true);
		expect(neu('05F1')).toBe(false);
	});
});

describe('lmfplanZeilen.klasseTauschen', () => {
	// Klick auf die Klasse in der Tabelle (06.09.2026): die Zelle überschreiben, Platz
	// und Vermerk bleiben — auch in einer geteilten Stunde nur die eine Klasse.
	const plan = [
		{ klassen: ['10R1', '10R2'], vermerk: 'zusammen', fest: { datum: '2027-06-28', stunde: 3 } },
		z('09H1')
	];

	it('ersetzt genau die eine Klasse und lässt den Rest der Zeile', () => {
		const neu = klasseTauschen(plan, 0, '10R2', '10R4');
		expect(neu[0]).toEqual({ ...plan[0], klassen: ['10R1', '10R4'] });
		expect(neu[1]).toBe(plan[1]);
		expect(plan[0].klassen).toEqual(['10R1', '10R2']);
	});

	it('tut nichts, wenn die alte fehlt oder die neue schon in der Zeile steht', () => {
		expect(klasseTauschen(plan, 0, '09H1', '10R4')).toBe(plan);
		expect(klasseTauschen(plan, 0, '10R1', '10R2')).toBe(plan);
		expect(klasseTauschen(plan, 5, '10R1', '10R4')).toBe(plan);
	});
});

describe('lmfplanDienst.klasseTauschen', () => {
	it('nimmt die neue Klasse aus dem Vorrat und legt die alte dorthin', async () => {
		const { klasseTauschen: tausche, leererEntwurf } = await import('./lmfplanDienst.js');
		const e = { ...leererEntwurf(), zeilen: [z('10R1'), z('09H1')], ausgelassen: ['10R4', '12T1'] };
		const neu = tausche(e, 0, '10R1', '10R4');
		expect(neu.zeilen.map((x) => x.klassen)).toEqual([['10R4'], ['09H1']]);
		expect(neu.ausgelassen).toEqual(['10R1', '12T1']);
		// Gleiche Klasse oder eine, die nicht in der Zeile steht: unverändert.
		expect(tausche(e, 0, '10R1', '10r1')).toBe(e);
		expect(tausche(e, 1, '10R1', '10R4')).toBe(e);
	});
});

describe('lmfplanZeilen.festWechseln', () => {
	// „Fest ohne Datum" kannte nur das Frontend: Der Server nimmt zwei Zustände (fließt,
	// oder fester Platz MIT Datum) und antwortet sonst 400. Das Fenster ohne Plätze ist
	// echt — nach jedem Laden, bis die erste Vorschau da ist (Rasterdurchgang 06.09.2026).
	const zeilen = [z('10R1'), z('09H1')];

	it('legt ohne gerechneten Platz nichts fest', () => {
		expect(festWechseln(zeilen, 0, undefined)).toBe(zeilen);
		expect(festWechseln(zeilen, 0, { datum: '', stunde: 1 })).toBe(zeilen);
	});

	it('legt mit Platz fest und löst wieder — auch ohne Platz (Gegenprobe)', () => {
		const fest = festWechseln(zeilen, 0, { datum: '2027-06-28', stunde: 3 });
		expect(fest[0].fest).toEqual({ datum: '2027-06-28', stunde: 3 });
		expect(festWechseln(fest, 0, undefined)[0].fest).toBeNull();
	});
});

describe('lmfplanDienst.klasseRaus', () => {
	// Eine Klasse darf mehrfach im Plan stehen (nachgeschobener Termin). Wird sie in EINER
	// Zeile getauscht, ist sie deshalb noch nicht draußen — sonst stünde sie gleichzeitig
	// im Plan und unter „Noch nicht im Plan" (Rasterdurchgang 06.09.2026).
	it('merkt die Klasse nur, wenn sie in keiner Zeile mehr steht', async () => {
		const { klasseRaus, klasseTauschen, leererEntwurf } = await import('./lmfplanDienst.js');
		const zweimal = {
			...leererEntwurf(),
			zeilen: [z('10R1'), z('09H1'), z('10R1')],
			ausgelassen: ['10R4']
		};
		// Tausch in der ersten Zeile: 10R1 steht noch in Zeile 3, bleibt also im Plan.
		const nachTausch = klasseTauschen(zweimal, 0, '10R1', '10R4');
		expect(nachTausch.zeilen.map((x) => x.klassen)).toEqual([['10R4'], ['09H1'], ['10R1']]);
		expect(nachTausch.ausgelassen).toEqual([]);
		// Aus der letzten Zeile genommen, ist sie wirklich draußen.
		const raus = klasseRaus({ ...leererEntwurf(), zeilen: [z('09H1')] }, '10R1');
		expect(raus.ausgelassen).toEqual(['10R1']);
	});
});

describe('tagGehtWeiter', () => {
	// Ohne ersten Tag hat der Planer keine Plätze (undefined): dann nirgends eine Lücke.
	it('sagt ja nur, wenn auf den Eintrag derselbe Tag folgt', () => {
		const liste = [{ datum: '2027-06-21' }, { datum: '2027-06-21' }, { datum: '2027-06-22' }];
		expect([0, 1, 2].map((i) => tagGehtWeiter(liste, i))).toEqual([true, false, false]);
		expect(tagGehtWeiter([undefined, undefined], 0)).toBe(false);
	});
});
