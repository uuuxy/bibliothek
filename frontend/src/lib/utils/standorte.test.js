import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../apiFetch.js', () => ({ apiFetch: vi.fn() }));

import { apiFetch } from '../apiFetch.js';
import {
	gemeinsamerStandort,
	ladeStandorte,
	standortAufteilung,
	standorteAusExemplaren,
	standorteZusammen,
	standortZeile
} from './standorte.js';

// Der Standort steht am Exemplar. Kopf der Buchakte und Titel-Verwaltung
// nennen die Standorte eines Titels in derselben Zeile; der Kopf zählt sie aus den Karten, die
// Titel-Verwaltung bekommt sie gezählt vom Server. Beide zählen nur den Bestand.

describe('standorteAusExemplaren', () => {
	it('zählt je Standort die Exemplare im Bestand', () => {
		const exemplare = [
			{ standort: 'Bibliothek, Regal 3B', im_bestand: true },
			{ standort: 'Lehrerschrank', im_bestand: true },
			{ standort: 'Bibliothek, Regal 3B', im_bestand: true },
			{ standort: '', im_bestand: true },
			{ im_bestand: true }
		];
		expect(standorteAusExemplaren(exemplare)).toEqual([
			{ standort: 'Bibliothek, Regal 3B', anzahl: 2 },
			{ standort: 'Lehrerschrank', anzahl: 1 }
		]);
	});

	it('zählt ausgesonderte und bestellte Exemplare nicht mit', () => {
		const exemplare = [
			{ standort: 'Keller', im_bestand: false },
			{ standort: 'Lehrerschrank', im_bestand: true }
		];
		expect(standorteAusExemplaren(exemplare)).toEqual([{ standort: 'Lehrerschrank', anzahl: 1 }]);
	});

	it('liefert ohne Exemplare eine leere Liste', () => {
		expect(standorteAusExemplaren([])).toEqual([]);
		expect(standorteAusExemplaren(/** @type {any} */ (null))).toEqual([]);
	});
});

describe('standorteZusammen', () => {
	it('zählt gleiche Standorte zusammen, in der Reihenfolge ihres ersten Vorkommens', () => {
		expect(
			standorteZusammen([
				{ standort: 'Regal 10', anzahl: 1 },
				{ standort: 'Lehrerschrank', anzahl: 2 },
				{ standort: 'Regal 10', anzahl: 3 }
			])
		).toEqual([
			{ standort: 'Regal 10', anzahl: 4 },
			{ standort: 'Lehrerschrank', anzahl: 2 }
		]);
	});
});

describe('standortZeile', () => {
	it('nennt den häufigsten Standort zuerst und trennt mit dem Punkt', () => {
		expect(
			standortZeile([
				{ standort: 'Lehrerschrank', anzahl: 1 },
				{ standort: 'Bibliothek, Regal 3B', anzahl: 2 }
			])
		).toBe('Bibliothek, Regal 3B:\u00a02 · Lehrerschrank:\u00a01');
	});

	it('ordnet gleich häufige nach dem Namen, Umlaute wie im Deutschen', () => {
		expect(
			standortZeile([
				{ standort: 'Zimmer 12', anzahl: 1 },
				{ standort: 'Ärztezimmer', anzahl: 1 },
				{ standort: 'Bibliothek', anzahl: 1 }
			])
		).toBe('Ärztezimmer:\u00a01 · Bibliothek:\u00a01 · Zimmer 12:\u00a01');
	});

	it('ändert die übergebene Liste nicht', () => {
		const liste = [
			{ standort: 'B', anzahl: 1 },
			{ standort: 'A', anzahl: 5 }
		];
		standortZeile(liste);
		expect(liste[0].standort).toBe('B');
	});

	it('ist ohne Standorte leer', () => {
		expect(standortZeile([])).toBe('');
		expect(standortZeile(undefined)).toBe('');
		expect(standortZeile(null)).toBe('');
	});
});

describe('ladeStandorte', () => {
	// Mit Klammern: Gäbe der Haken den Mock zurück, riefe Vitest ihn nach dem Test als Aufräumer auf.
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('liefert die Liste des Servers', async () => {
		const liste = [{ standort: 'Lehrerschrank', anzahl: 3 }];
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => liste })
		);
		expect(await ladeStandorte()).toEqual(liste);
		expect(apiFetch).toHaveBeenCalledWith('/api/exemplare/standorte');
	});

	it('bleibt leer, wenn der Server nicht antwortet oder ablehnt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false }));
		expect(await ladeStandorte()).toEqual([]);
		vi.mocked(apiFetch).mockImplementation(() => Promise.reject(new Error('offline')));
		expect(await ladeStandorte()).toEqual([]);
	});
});

// Das Feld „Standort" der Titelmaske zeigt den Ort, den alle Exemplare im Bestand tragen,
// dieselbe Bedingung wie das Erbe eines neuen Exemplars. Stehen sie verschieden, bleibt es leer,
// und der Text darunter nennt die Aufteilung.
describe('gemeinsamerStandort und standortAufteilung', () => {
	/** @param {number} anzahl */
	const schrank = (anzahl) => ({ standort: 'Lehrerschrank', anzahl });

	it('alle am selben Ort: das Feld nennt ihn, kein Text darunter', () => {
		expect(gemeinsamerStandort([schrank(4)], 4)).toBe('Lehrerschrank');
		expect(standortAufteilung([schrank(4)], 4)).toBe('');
	});

	it('eines ohne Standort: Feld leer, der Text zählt es mit', () => {
		expect(gemeinsamerStandort([schrank(3)], 4)).toBe('');
		expect(standortAufteilung([schrank(3)], '4')).toBe(
			'Verschieden: Lehrerschrank:\u00a03 · ohne Standort:\u00a01. Ein Eintrag gilt für alle Exemplare.'
		);
	});

	it('zwei Orte: der häufigste zuerst, ohne Zeile für „ohne Standort“', () => {
		const zwei = [schrank(1), { standort: 'DAZ', anzahl: 2 }];
		expect(gemeinsamerStandort(zwei, 3)).toBe('');
		expect(standortAufteilung(zwei, 3)).toBe(
			'Verschieden: DAZ:\u00a02 · Lehrerschrank:\u00a01. Ein Eintrag gilt für alle Exemplare.'
		);
	});

	it('kein Standort oder kein Bestand: Feld leer, kein Text', () => {
		/** @type {[import('./standorte.js').StandortZahl[] | undefined, number | undefined][]} */
		const faelle = [
			[[], 4],
			[undefined, 4],
			[[], 0],
			[undefined, undefined]
		];
		for (const [standorte, bestand] of faelle) {
			expect(gemeinsamerStandort(standorte, bestand)).toBe('');
			expect(standortAufteilung(standorte, bestand)).toBe('');
		}
	});
});
