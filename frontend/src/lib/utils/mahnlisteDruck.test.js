import { describe, it, expect } from 'vitest';
import { baueMahnliste } from './mahnlisteDruck.js';

const ALLES = { ansicht: 'Alle', klasse: '', suche: '' };

/** @param {any[]} kinder */
const zellen = (kinder) =>
	/** @type {any[]} */ (baueMahnliste(kinder, ALLES).zeilen).map((z) => z.zellen);

describe('baueMahnliste', () => {
	it('nennt je Ausleihe Klasse, Kind, Titel, Frist und wie oft gemahnt', () => {
		const kind = {
			name: 'Lena Groß',
			klasse: '08H3',
			medien: [
				{ titel: 'Die Räuber', faellig_am: '24.09.2026', mahnstufe: 0 },
				{
					titel: 'Emil und die Detektive',
					faellig_am: '01.09.2026',
					mahnstufe: 2,
					letztes_mahndatum: '2026-09-26'
				}
			]
		};
		expect(baueMahnliste([kind], ALLES).spalten.map((s) => s.kopf)).toEqual([
			'Klasse',
			'Schüler',
			'Titel',
			'Fällig seit',
			'Gemahnt'
		]);
		expect(zellen([kind])).toEqual([
			['08H3', 'Lena Groß', 'Die Räuber', '24.09.2026', 'noch nicht gemahnt'],
			[
				'08H3',
				'Lena Groß',
				'Emil und die Detektive',
				'01.09.2026',
				'2× gemahnt, zuletzt 26.09.2026'
			]
		]);
	});

	// Die Liste am Bildschirm ordnet nach Dringlichkeit; auf dem Blatt sucht man ein Kind
	// über seine Klasse.
	it('ordnet nach Klasse und Name, Zahlen in der Klasse als Zahl', () => {
		const kind = (/** @type {string} */ name, /** @type {string} */ klasse) => ({
			name,
			klasse,
			medien: [{ titel: 'Buch', faellig_am: '01.09.2026' }]
		});
		expect(
			zellen([
				kind('Zoe', '10R'),
				kind('Ben', '9A'),
				kind('Anna', '10R'),
				kind('Erik', 'Ehemalige')
			]).map((z) => `${z[0]} ${z[1]}`)
		).toEqual(['9A Ben', '10R Anna', '10R Zoe', 'Ehemalige Erik']);
	});

	// Ein Blatt aus einem Reiter oder einer Klasse sähe ohne diese Zeile aus wie die ganze Liste.
	it('nennt den Ausschnitt und zählt Kinder und Ausleihen, auch Geräte', () => {
		const kinder = [
			{ name: 'A', klasse: '5a', medien: [{ titel: 'X' }, { titel: 'Y' }] },
			{ name: 'B', klasse: '5a', medien: [{ titel: 'Z' }] }
		];
		expect(baueMahnliste(kinder, ALLES)).toMatchObject({
			titel: 'Mahnliste',
			nebenzeile: 'alle Klassen · 2 Kinder, 3 Ausleihen'
		});
		expect(
			baueMahnliste([kinder[1]], { ansicht: 'Mahnung', klasse: '5a', suche: ' b ' }).nebenzeile
		).toBe('Eskaliert · Klasse 5a · Suche: b · 1 Kind, 1 Ausleihe');
	});
});
