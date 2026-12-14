import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import BuchakteKopf from './BuchakteKopf.svelte';

/** Ein Exemplar im Bestand. @param {Record<string, any>} [felder] */
const exemplar = (felder = {}) => ({ im_bestand: true, standort: 'Regal 3B', ...felder });

/** @param {any[]} exemplare */
const kopf = (exemplare) =>
	render(BuchakteKopf, {
		titel: { id: 't-1', title: 'Der kleine Prüfer', isbn: '9780000000002', signatur: 'PRU / Kle' },
		exemplare
	}).container.textContent?.replace(/\s+/g, ' ') ?? '';

// Gezählt wird gegen den Bestand, den die Zahl „x von y verfügbar“ darunter nennt: Ein bestelltes und
// ein ausgesondertes Exemplar stehen an keinem Ort und machen aus „alle dort“ kein „verteilt“.
describe('Buchakte, Kopf: der Standort', () => {
	it('nennt den Ort ohne Zahl, wenn alle Exemplare im Bestand dort stehen', () => {
		const text = kopf([
			exemplar(),
			exemplar(),
			exemplar({ im_bestand: false, standort: undefined }),
			exemplar({ im_bestand: false, ist_ausgesondert: true, standort: 'Keller' })
		]);
		expect(text).toContain('PRU / Kle · Regal 3B ');
		expect(text).not.toContain('Regal 3B:');
	});

	it('nennt je Ort die Exemplare, wenn sie verteilt stehen', () => {
		expect(kopf([exemplar(), exemplar(), exemplar({ standort: 'Keller' })])).toContain(
			'PRU / Kle · Regal 3B: 2 Exemplare · Keller: 1 Exemplar'
		);
	});
});
