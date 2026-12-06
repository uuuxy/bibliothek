import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import SchuelerDokumente from './SchuelerDokumente.svelte';

// Stehen alle offenen Forderungen eines Kindes auf einem Bescheid, druckt die Ersatzforderung keine
// Zeile (internal/api/schaden/rechnung.go). Der Knopf ist dann grau und sagt beim Zeigen, warum, wie
// ohne offenen Schaden; sonst käme der Grund erst nach dem Klick als Fehlermeldung.
describe('Knopf „Ersatzforderung“', () => {
	/** @param {object} forderungen */
	const knopf = (forderungen) => {
		const k = render(SchuelerDokumente, {
			leser: { id: 'l1', entliehene_buecher: [], ...forderungen },
			kontoauszugLaedt: false,
			rechnungLaedt: false,
			zeigeKontoauszug: vi.fn(),
			zeigeRechnung: vi.fn()
		});
		const b = /** @type {HTMLButtonElement} */ (k.getByRole('button', { name: /Ersatzforderung/ }));
		return { gesperrt: b.disabled, hinweis: b.closest('[data-tip]')?.getAttribute('data-tip') };
	};

	it('ist grau, wenn jede offene Forderung auf einem Bescheid steht, und nennt den Bescheid', () => {
		expect(
			knopf({
				has_open_damages: true,
				offene_forderungen: { anzahl: 2, ohne_bescheid: 0, summe: 2400 }
			})
		).toEqual({
			gesperrt: true,
			hinweis:
				'Die offenen Forderungen stehen auf einem Schadensersatz-Bescheid. Dafür gilt der Bescheid, keine Ersatzforderung.'
		});
	});

	it('bleibt frei, solange eine offene Forderung auf keinem Bescheid steht', () => {
		expect(
			knopf({
				has_open_damages: true,
				offene_forderungen: { anzahl: 2, ohne_bescheid: 1, summe: 2400 }
			})
		).toEqual({ gesperrt: false, hinweis: 'Ersatzforderung über offene Schäden drucken' });
	});

	it('ist ohne offenen Schaden grau wie bisher', () => {
		expect(
			knopf({
				has_open_damages: false,
				offene_forderungen: { anzahl: 0, ohne_bescheid: 0, summe: 0 }
			})
		).toEqual({
			gesperrt: true,
			hinweis:
				'Kein offener Schadensfall: Eine Ersatzforderung gibt es erst, wenn ein Schaden erfasst ist'
		});
	});
});
