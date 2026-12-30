import { describe, it, expect } from 'vitest';
import { zuPruefendeFuer } from './offlinePruefung.js';

// Am Netz hat der Scan ein abgeschriebenes Buch zurückgeholt, die Antwort kam nicht an. Ein Scan mit
// Person wollte es ausleihen: Das fehlt noch, und das Kind ist mit dem Buch weg.
describe('zuPruefendeFuer: das Buch kam am Netz zurück', () => {
	const AUFSICHT = 'Die Schulaufsicht ist unverzüglich zu informieren.';
	/** @param {string} art @param {Record<string, any>} [daten] */
	const pruefe = (art, daten = {}) =>
		zuPruefendeFuer(/** @type {any} */ ({ art, barcode: 'B-1', leser_id: 's1' }), {
			ergebnis: 'bereits_gebucht',
			daten: { type: 'info', message: 'Buch reaktiviert', ...daten }
		});
	const nichtAusgeliehen = {
		barcode: 'B-1',
		meldung: 'war abgeschrieben und ist wieder im Umlauf, ausgeliehen ist es nicht'
	};

	it('eine Ausleihe nennt, dass sie fehlt', () => {
		expect(pruefe('ausleihe')).toEqual([nichtAusgeliehen]);
	});

	it('eine Rückgabe ist damit erledigt', () => {
		expect(pruefe('rueckgabe')).toEqual([]);
	});

	it('was die Aufsicht erfahren muss, steht bei beiden', () => {
		const aufsicht = { barcode: 'B-1', meldung: AUFSICHT };
		expect(pruefe('ausleihe', { aufsicht_informieren: AUFSICHT })).toEqual([
			nichtAusgeliehen,
			aufsicht
		]);
		expect(pruefe('rueckgabe', { aufsicht_informieren: AUFSICHT })).toEqual([aufsicht]);
	});
});

// Am Netz ging das Buch an ein Kind, das es vorgemerkt hat, die Antwort kam nicht an: Die Theke hat den
// Hinweis nie gezeigt.
describe('zuPruefendeFuer: das Buch ging am Netz an einen Wartenden', () => {
	/** @param {string} art @param {string} type */
	const pruefe = (art, type) =>
		zuPruefendeFuer(/** @type {any} */ ({ art, barcode: 'B-1', leser_id: 's1' }), {
			ergebnis: 'bereits_gebucht',
			daten: { type, has_vormerkung: true, vormerkung_user: 'Ben Zweiter, 07B' }
		}).map((p) => p.meldung);
	const INS_FACH = 'Vorgemerkt für Ben Zweiter, 07B: nicht ins Regal stellen, ins Abholfach legen';

	it.each(['rueckgabe', 'abholfach', 'info'])('„%s“ sagt, wohin es gehört', (type) => {
		expect(pruefe('rueckgabe', type)).toEqual([INS_FACH]);
	});

	it('wollte der Scan es ausleihen, sagt die Meldung auch, dass die Ausleihe fehlt', () => {
		expect(pruefe('ausleihe', 'abholfach')).toEqual([
			'ist für jemand anderen vorgemerkt, ausgeliehen ist es nicht',
			INS_FACH
		]);
		expect(pruefe('ausleihe', 'info')).toEqual([
			'war abgeschrieben und ist wieder im Umlauf, ausgeliehen ist es nicht',
			INS_FACH
		]);
	});
});
