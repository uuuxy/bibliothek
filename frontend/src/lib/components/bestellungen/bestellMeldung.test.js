import { describe, it, expect } from 'vitest';
import { bestellFrage, ohnePreisSatz } from './bestellMeldung.js';
import { formatEuro } from '../../utils/format.js';

const LIEFERANT = { name: 'Musterbuch', email: 'bestellung@muster.example' };

/** Die Töpfe und der Warenkorb, aus dem sie stammen. @param {any[]} gruppen */
const korb = (gruppen) => ({ gruppen, cart: gruppen.flatMap((g) => g.items) });

// Die Rückfrage vor dem Senden nennt in Zeilen, was in der Zusammenfassung steht: ohne
// Preiserfassung die Menge allein, denn eine Summe von 0,00 € sähe wie ein Betrag aus und wäre keiner.
describe('bestellFrage', () => {
	it('nennt Adresse, Topf und Exemplare, ohne Preiserfassung keine Summe', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			...korb([{ label: 'Lernmittelfreiheit', menge: 1, netto: 0, items: [{ preis: 0 }] }]),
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
			...korb([
				{
					label: 'Lernmittelfreiheit',
					menge: 11,
					netto: 122,
					items: [{ preis: 12 }, { preis: 14 }]
				}
			]),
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

	// Ein Titel ohne Preis zählt in der Summe als 0,00 €. Fehlen alle Preise, sähe sie wie der Preis aus.
	it('sagt neben der Summe, wie viele Titel keinen Preis haben', () => {
		const summe = (/** @type {number[]} */ preise, /** @type {number} */ total) =>
			bestellFrage({
				selectedSupplier: LIEFERANT,
				...korb([
					{
						label: 'Lernmittelfreiheit',
						menge: preise.length,
						netto: total,
						items: preise.map((preis) => ({ preis }))
					}
				]),
				total,
				totalQty: preise.length,
				preiseErfassen: true
			}).zeilen?.at(-1);
		expect(summe([12, 0, 0], 12)).toEqual({
			name: 'Summe',
			wert: `${formatEuro(12)} · 2 Titel ohne Preis`
		});
		expect(summe([0], 0)).toEqual({ name: 'Summe', wert: `${formatEuro(0)} · 1 Titel ohne Preis` });
	});

	// Number(undefined) ist NaN, und NaN <= 0 ist falsch: Ein so gefragter Preis fiele aus der Zahl.
	it('zählt auch einen Titel, dessen Preis gar nicht da ist', () => {
		const positionen = /** @type {any[]} */ ([{ preis: 12 }, {}, { preis: null }]);
		expect(ohnePreisSatz(positionen)).toBe('2 Titel ohne Preis');
	});

	it('nennt bei drei Töpfen die drei Mails und je Topf Exemplare und Summe', () => {
		const frage = bestellFrage({
			selectedSupplier: LIEFERANT,
			...korb([
				{ label: 'Lernmittelfreiheit', menge: 5, netto: 80, items: [{ preis: 16 }] },
				{
					label: 'Schülerbücherei',
					menge: 3,
					netto: 30.5,
					items: [{ preis: 15.25 }, { preis: 0 }]
				},
				{ label: 'Spende', menge: 1, netto: 10, items: [{ preis: 10 }] }
			]),
			total: 120.5,
			totalQty: 9,
			preiseErfassen: true
		});
		expect(frage.titel).toBe('Bestellungen an Musterbuch senden?');
		expect(frage.text).toBe('Drei Mails, je Topf eine');
		expect(frage.zeilen).toEqual([
			{ name: 'An', wert: 'bestellung@muster.example' },
			{ name: 'Lernmittelfreiheit', wert: `5 Exemplare · ${formatEuro(80)}` },
			{ name: 'Schülerbücherei', wert: `3 Exemplare · ${formatEuro(30.5)} · 1 Titel ohne Preis` },
			{ name: 'Spende', wert: `1 Exemplar · ${formatEuro(10)}` }
		]);
		expect(frage.aktion).toBe('Bestellungen senden');
	});
});
