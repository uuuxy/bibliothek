import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import ErreichbarkeitKategorie from './ErreichbarkeitKategorie.svelte';

// Am Katalog steht, wer ihn wie benutzt: Mit dem Schülerkonto beginnt er mit der Anmeldung.
describe('ErreichbarkeitKategorie, öffentliche Seiten', () => {
	const beimKatalog = (/** @type {Record<string, any>} */ daten) =>
		render(ErreichbarkeitKategorie, { daten })
			.getByText('Katalog (OPAC)')
			.nextElementSibling?.textContent?.trim();

	it('nennt die Anmeldung der Schüler, sobald das Schülerkonto an ist', () => {
		expect(beimKatalog({ schuelerkonto_aktiv: true })).toBe(
			'für Schüler, mit den Zugangsdaten vom Schulportal'
		);
	});

	it('sagt ohne Schülerkonto, dass es ohne Anmeldung geht', () => {
		expect(beimKatalog({})).toBe('für Schüler, Eltern und Kollegium, ohne Anmeldung');
	});

	it('sagt nur an der Seite selbst, ob sie ohne Anmeldung geht, nicht über beiden', () => {
		const seite = render(ErreichbarkeitKategorie, { daten: { schuelerkonto_aktiv: true } });
		const angaben = seite.getAllByText(/ohne Anmeldung/i).map((e) => e.textContent?.trim());
		expect(angaben).toEqual(['Endlos-Slideshow für den Bildschirm im Flur, ohne Anmeldung']);
	});
});
