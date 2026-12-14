import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => [])
}));

import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { warenkorb } from '../../stores/warenkorb.svelte.js';
import BestellZusammenfassung from './BestellZusammenfassung.svelte';
import Warenkorb from './Warenkorb.svelte';
import { flushSync } from 'svelte';

const HAUPT = {
	id: 's1',
	name: 'Haupt',
	email: '',
	customerNumber: 'K1',
	ist_hauptlieferant: true
};
const ANDERER = { id: 's2', name: 'Anderer', email: '', customerNumber: 'K2' };
const BUCH = /** @type {any} */ ({
	id: 't1',
	titel: 'Faust',
	isbn: '',
	menge: 2,
	preis: 0,
	preis_vorschlag: 0,
	mittel: 'land'
});

describe('Bestellung: der eine Haken „Barcodes mitschicken“', () => {
	beforeEach(() => {
		bestellStore.suppliers = [HAUPT, ANDERER];
		bestellStore.selectedSupplierId = 's1';
		warenkorb.positionen = [BUCH];
	});
	afterEach(() => {
		warenkorb.positionen = [];
		bestellStore.suppliers = [];
		bestellStore.selectedSupplierId = '';
	});

	const haken = () =>
		/** @type {HTMLInputElement} */ (
			screen.getByRole('checkbox', { name: 'Barcodes mitschicken' })
		);

	it('folgt dem Lieferanten, lässt sich von Hand setzen, und jedes Buch zeigt es', async () => {
		render(BestellZusammenfassung);
		render(Warenkorb);
		expect(haken().checked).toBe(true);
		expect(screen.queryByText('2 Barcodes')).not.toBeNull();

		flushSync(() => (bestellStore.selectedSupplierId = 's2'));
		expect(haken().checked).toBe(false);
		expect(screen.queryByText('2 Barcodes')).toBeNull();

		await fireEvent.click(haken());
		expect(haken().checked).toBe(true);
		expect(bestellStore.attachBarcodes).toBe(true);
		expect(screen.queryByText('2 Barcodes')).not.toBeNull();
	});
});
