import { describe, it, expect } from 'vitest';
import { exemplarStatus, exemplarZahlen } from './exemplarStatus.js';

describe('exemplarStatus', () => {
	const imRegal = { ist_ausleihbar: true, ist_verfuegbar: true, im_bestand: true };

	it('nennt ein Exemplar im Regal verfügbar, ein verliehenes ausgeliehen', () => {
		expect(exemplarStatus(imRegal)).toEqual({ ton: 'erfolg', text: 'Verfügbar' });
		expect(exemplarStatus({ ...imRegal, ist_verfuegbar: false })).toEqual({
			ton: 'warten',
			text: 'Ausgeliehen'
		});
	});

	it('nennt gesperrt nur, was im Bestand steht und nicht ausleihbar ist', () => {
		expect(exemplarStatus({ ...imRegal, ist_ausleihbar: false })).toEqual({
			ton: 'fehler',
			text: 'Gesperrt'
		});
	});

	// Ein bestelltes Exemplar ist nicht ausleihbar, ein ausgesondertes auch nicht: Beide
	// hießen „Gesperrt", solange nur ist_ausleihbar gelesen wurde.
	it('nennt ein bestelltes Exemplar bestellt und ein ausgesondertes ausgesondert', () => {
		const draussen = { ist_ausleihbar: false, ist_verfuegbar: true, im_bestand: false };
		expect(exemplarStatus(draussen)).toEqual({ ton: 'neutral', text: 'Bestellt' });
		expect(exemplarStatus({ ...draussen, ist_ausgesondert: true })).toEqual({
			ton: 'neutral',
			text: 'Ausgesondert'
		});
	});

	// Für eine Vormerkung zurückgelegt: nicht verliehen, aber auch nicht im Regal. Der Katalog
	// zählt es nicht als verfügbar; „Verfügbar" hieße, es stünde zum Ausleihen da.
	it('nennt ein Exemplar im Abholfach so und zählt es nicht als verfügbar', () => {
		expect(exemplarStatus({ ...imRegal, im_abholfach: true })).toEqual({
			ton: 'warten',
			text: 'Im Abholfach'
		});
		expect(exemplarZahlen([imRegal, { ...imRegal, im_abholfach: true }])).toEqual({
			bestand: 2,
			verfuegbar: 1,
			vorgemerkt: 0,
			bestellt: 0
		});
	});

	// Der Server ordnet jeder Vormerkung ein Exemplar zu, damit die Zahlen stimmen; zurückgelegt wird
	// irgendeins. Trüge eine von mehreren Karten das Wort, suchte jemand genau diese Nummer.
	it('nennt ein Exemplar vorgemerkt, sobald im Regal für andere keins übrig ist', () => {
		const vorgemerkt = { ...imRegal, ist_vorgemerkt: true };
		expect(exemplarStatus(vorgemerkt).text).toBe('Verfügbar');
		expect(exemplarStatus(vorgemerkt, true)).toEqual({ ton: 'warten', text: 'Vorgemerkt' });
		expect(exemplarStatus({ ...imRegal, ist_verfuegbar: false }, true).text).toBe('Ausgeliehen');
		expect(exemplarStatus({ ...imRegal, im_abholfach: true }, true).text).toBe('Im Abholfach');
	});

	it('zählt ein Exemplar ohne das Feld im_bestand zum Bestand', () => {
		expect(exemplarStatus({ ist_ausleihbar: false, ist_verfuegbar: true }).text).toBe('Gesperrt');
	});
});

describe('exemplarZahlen', () => {
	// Dieselbe Grenze wie die Wörter der Karten: Was „Bestellt" oder „Ausgesondert" heißt,
	// zählt nicht zum Bestand.
	it('zählt den Bestand und die bestellten getrennt, ausgesonderte in keiner der Zahlen', () => {
		const liste = [
			{ im_bestand: true, ist_ausleihbar: true, ist_verfuegbar: true },
			{ im_bestand: true, ist_ausleihbar: false, ist_verfuegbar: true },
			{ im_bestand: false, ist_ausleihbar: false, ist_verfuegbar: true },
			{ im_bestand: false, ist_ausgesondert: true }
		];
		expect(exemplarZahlen(liste)).toEqual({
			bestand: 2,
			verfuegbar: 1,
			vorgemerkt: 0,
			bestellt: 1
		});
	});

	// Wie der Katalog: Was im Regal für einen Schüler zurückzulegen ist, ist nicht mehr verfügbar.
	it('zählt die vorgemerkten im Regal für sich', () => {
		const imRegal = { im_bestand: true, ist_ausleihbar: true, ist_verfuegbar: true };
		expect(
			exemplarZahlen([
				imRegal,
				{ ...imRegal, ist_vorgemerkt: true },
				{ ...imRegal, ist_verfuegbar: false }
			])
		).toEqual({ bestand: 3, verfuegbar: 1, vorgemerkt: 1, bestellt: 0 });
	});

	// Verfügbar ist, was die Karte „Verfügbar" nennt: im Bestand, ausleihbar, nicht verliehen.
	it('zählt als verfügbar nur, was im Bestand steht, ausleihbar ist und niemand hat', () => {
		const liste = [
			{ im_bestand: true, ist_ausleihbar: true, ist_verfuegbar: true },
			{ im_bestand: true, ist_ausleihbar: true, ist_verfuegbar: false },
			{ im_bestand: true, ist_ausleihbar: false, ist_verfuegbar: true }
		];
		expect(exemplarZahlen(liste).verfuegbar).toBe(1);
		for (const ex of liste) {
			expect(exemplarStatus(ex).text === 'Verfügbar').toBe(ex === liste[0]);
		}
	});

	it('zählt ein Exemplar ohne das Feld im_bestand zum Bestand', () => {
		expect(exemplarZahlen([{}, { ist_ausgesondert: true }])).toEqual({
			bestand: 1,
			verfuegbar: 0,
			vorgemerkt: 0,
			bestellt: 0
		});
	});
});
