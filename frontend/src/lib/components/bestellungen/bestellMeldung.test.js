import { describe, it, expect } from 'vitest';
import { bestellFrage } from './bestellMeldung.js';
import { formatEuro } from '../../utils/format.js';

const LIEFERANT = { name: 'Musterbuch', email: 'bestellung@muster.example' };

// Die Rückfrage vor dem Senden nennt, was in der Zusammenfassung steht: ohne Preiserfassung die
// Menge allein, denn eine Summe von 0,00 € sähe wie ein Betrag aus und wäre keiner.
describe('bestellFrage', () => {
	it('nennt ohne Preiserfassung nur die Exemplare', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			gruppen: [{}],
			total: 0,
			totalQty: 1,
			preiseErfassen: false
		});
		expect(frage).toEqual({
			titel: 'Bestellung an Musterbuch senden?',
			text: '1 Exemplar, per Mail an bestellung@muster.example',
			aktion: 'Bestellung senden',
			unwiderruflich: true
		});
	});

	it('zählt bei drei Töpfen drei Mails', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			gruppen: [{}, {}, {}],
			total: 120.5,
			totalQty: 9,
			preiseErfassen: true
		});
		expect(frage.titel).toBe('Bestellungen an Musterbuch senden?');
		expect(frage.text).toBe(
			`9 Exemplare für ${formatEuro(120.5)}, in drei Mails an bestellung@muster.example, je Topf eine`
		);
		expect(frage.aktion).toBe('Bestellungen senden');
	});
});
