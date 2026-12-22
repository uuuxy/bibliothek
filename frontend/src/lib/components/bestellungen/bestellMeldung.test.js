import { describe, it, expect } from 'vitest';
import { bestellFrage } from './bestellMeldung.js';
import { formatEuro } from '../../utils/format.js';

const LIEFERANT = { name: 'Musterbuch', email: 'bestellung@muster.example' };

// Die Rückfrage vor dem Senden nennt in Zeilen, was in der Zusammenfassung steht: ohne
// Preiserfassung die Menge allein, denn eine Summe von 0,00 € sähe wie ein Betrag aus und wäre keiner.
describe('bestellFrage', () => {
	it('nennt Adresse, Topf und Exemplare, ohne Preiserfassung keine Summe', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			gruppen: [{ label: 'Lernmittelfreiheit', menge: 1, netto: 0 }],
			total: 0,
			totalQty: 1,
			preiseErfassen: false
		});
		expect(frage).toEqual({
			titel: 'Bestellung an Musterbuch senden?',
			zeilen: [
				{ name: 'An', wert: 'bestellung@muster.example' },
				{ name: 'Topf', wert: 'Lernmittelfreiheit' },
				{ name: 'Umfang', wert: '1 Exemplar' }
			],
			aktion: 'Bestellung senden'
		});
	});

	it('nennt mit Preiserfassung die Summe nach dem Nachlass', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			gruppen: [{ label: 'Lernmittelfreiheit', menge: 11, netto: 122 }],
			total: 122,
			totalQty: 11,
			preiseErfassen: true
		});
		expect(frage.zeilen).toEqual([
			{ name: 'An', wert: 'bestellung@muster.example' },
			{ name: 'Topf', wert: 'Lernmittelfreiheit' },
			{ name: 'Umfang', wert: '11 Exemplare' },
			{ name: 'Summe', wert: formatEuro(122) }
		]);
	});

	it('nennt bei drei Töpfen die drei Mails und je Topf Exemplare und Summe', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			gruppen: [
				{ label: 'Lernmittelfreiheit', menge: 5, netto: 80 },
				{ label: 'Schülerbücherei', menge: 3, netto: 30.5 },
				{ label: 'Spende', menge: 1, netto: 10 }
			],
			total: 120.5,
			totalQty: 9,
			preiseErfassen: true
		});
		expect(frage.titel).toBe('Bestellungen an Musterbuch senden?');
		expect(frage.text).toBe('Drei Mails, je Topf eine');
		expect(frage.zeilen).toEqual([
			{ name: 'An', wert: 'bestellung@muster.example' },
			{ name: 'Lernmittelfreiheit', wert: `5 Exemplare · ${formatEuro(80)}` },
			{ name: 'Schülerbücherei', wert: `3 Exemplare · ${formatEuro(30.5)}` },
			{ name: 'Spende', wert: `1 Exemplar · ${formatEuro(10)}` }
		]);
		expect(frage.aktion).toBe('Bestellungen senden');
	});
});
