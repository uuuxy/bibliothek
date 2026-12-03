import { describe, it, expect, vi } from 'vitest';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiFetch } from '../../apiFetch.js';
import { ausgangsEntwurf, neuImPlan, oberstufeDraussen } from './lmfplanEinplanen.js';
import { erzeugePlaner } from './lmfplanPlaner.svelte.js';

/** @typedef {import('./lmfplanDienst.js').PlanStand} PlanStand */

const PLAN = {
	id: 'p1',
	art: 'rueckgabe',
	erster_tag: '2027-06-21',
	startstunde: 1,
	letzter_tag: '2027-06-24',
	letzte_stunde: 4,
	stunden_je_tag: 6,
	freie_tage: [],
	veroeffentlicht_am: '2027-05-20T10:00:00+02:00',
	aktualisiert_am: '2027-05-20T10:00:00+02:00'
};
const platz = (/** @type {number} */ n, /** @type {string[]} */ klassen, vermerk = '') => ({
	position: n,
	datum: '2027-06-21',
	stunde: n,
	fest: false,
	klassen,
	vermerk
});

// Ein laufender Plan nach dem LUSD-Import: 05G2 ist neu, 07R1 hat die Bibliothek bewusst
// herausgenommen, 12A1 lässt die Regel aus (beim Büchertausch die Oberstufe).
/** @type {PlanStand} */
const STAND = {
	plan: PLAN,
	zeilen: [platz(1, ['05G1']), platz(2, [], 'Nachzügler')],
	ausgelassen: ['07R1'],
	vorbei: false,
	klassen: ['05G1', '05G2', '07R1', '12A1'],
	ausgelassen_regel: ['12A1']
};
const klassenDerZeilen = (/** @type {{ klassen: string[] }[]} */ zeilen) =>
	zeilen.map((z) => z.klassen.join('/'));

describe('lmfplanEinplanen.ausgangsEntwurf', () => {
	it('setzt eine neue Klasse an ihren Platz, was bewusst draußen ist, bleibt draußen', () => {
		const e = ausgangsEntwurf(STAND);
		expect(klassenDerZeilen(e.zeilen)).toEqual(['05G1', '05G2', '']);
		expect(e.ausgelassen).toEqual(['07R1', '12A1']);
	});

	it('ergänzt auch den Vorschlag für das nächste Jahr', () => {
		const e = ausgangsEntwurf({
			...STAND,
			plan: null,
			zeilen: [],
			ausgelassen: [],
			vorschlag: {
				quelle: 'vorjahr',
				zeilen: [{ klassen: ['05G1'], vermerk: '' }],
				ausgelassen: []
			}
		});
		expect(klassenDerZeilen(e.zeilen)).toEqual(['05G1', '05G2', '07R1']);
		expect(e.ausgelassen).toEqual(['12A1']);
	});
});

describe('lmfplanEinplanen.neuImPlan', () => {
	it('zählt die Klassen, die im gespeicherten Plan fehlen', () => {
		expect(neuImPlan(STAND, ausgangsEntwurf(STAND))).toBe(1);
	});

	it('zählt nichts, solange kein Plan gespeichert ist', () => {
		const vorschlag = {
			...STAND,
			plan: null,
			vorschlag: { quelle: 'regel', zeilen: [], ausgelassen: [] }
		};
		expect(neuImPlan(/** @type {PlanStand} */ (vorschlag), ausgangsEntwurf(STAND))).toBe(0);
		expect(neuImPlan({ ...STAND, vorbei: true }, ausgangsEntwurf(STAND))).toBe(0);
		expect(neuImPlan(null, ausgangsEntwurf(STAND))).toBe(0);
	});
});

describe('lmfplanEinplanen.oberstufeDraussen', () => {
	it('nennt beim Büchertausch die Klassen der Oberstufe, die draußen stehen', () => {
		expect(oberstufeDraussen('rueckgabe', STAND, ausgangsEntwurf(STAND))).toEqual(['12A1']);
	});

	it('nennt keine, wenn sie schon im Plan stehen oder der Plan die Ausgabe ist', () => {
		const e = ausgangsEntwurf(STAND);
		const drin = {
			...e,
			ausgelassen: ['07R1'],
			zeilen: [...e.zeilen, { klassen: ['12A1'], vermerk: '', fest: null }]
		};
		expect(oberstufeDraussen('rueckgabe', STAND, drin)).toEqual([]);
		expect(oberstufeDraussen('ausgabe', STAND, e)).toEqual([]);
	});
});

// Was der Planer beim Öffnen selbst einsetzt, entsteht beim nächsten Öffnen genauso wieder. Wer
// die Seite dann verlässt oder die Art wechselt, verliert nichts und wird nicht gefragt.
describe('LMF-Planer: neue Klassen beim Öffnen', () => {
	it('setzt sie ein, ohne dass das als ungespeicherte Arbeit gilt', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url, init) => {
			if (init?.method === 'PUT') return new Response('{"zeilen":[]}');
			return new Response(JSON.stringify(STAND), { status: 200 });
		});
		const planer = erzeugePlaner();
		await planer.lade();
		expect(klassenDerZeilen(planer.zustand.entwurf.zeilen)).toEqual(['05G1', '05G2', '']);
		expect(planer.hatUngespeichertes()).toBe(false);
		planer.klasseHinein('07R1');
		expect(planer.hatUngespeichertes()).toBe(true);
	});
});
