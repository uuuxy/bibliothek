import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import ErreichbarkeitKategorie from './ErreichbarkeitKategorie.svelte';

// Am Katalog steht, wer ihn wie benutzt. Mit dem Schülerkonto wäre „ohne Anmeldung“ nur die halbe Auskunft.
describe('ErreichbarkeitKategorie, öffentliche Seiten', () => {
	const beimKatalog = (/** @type {Record<string, any>} */ daten) =>
		render(ErreichbarkeitKategorie, { daten })
			.getByText('Katalog (OPAC)')
			.nextElementSibling?.textContent?.trim();

	it('nennt die Anmeldung der Schüler, sobald das Schülerkonto an ist', () => {
		expect(beimKatalog({ schuelerkonto_aktiv: true })).toBe(
			'für Schüler, Eltern und Kollegium; unter „Deine Ausleihen“ melden sich Schüler an'
		);
	});

	it('sagt ohne Schülerkonto, dass es ohne Anmeldung geht', () => {
		expect(beimKatalog({})).toBe('für Schüler, Eltern und Kollegium, ohne Anmeldung');
	});
});
