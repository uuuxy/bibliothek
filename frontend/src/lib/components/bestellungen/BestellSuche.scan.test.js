import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] }))
}));
vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: {
		searchResults: [{ source: 'local', id: 't-1', isbn: '9783661720018', titel: 'Kolleg Politik' }],
		showDropdown: true,
		searchLoading: false,
		searchQuery: '',
		handleSearchInput: vi.fn(),
		resetSearch: vi.fn(),
		sucheSofort: vi.fn(async () => [])
	}
}));

import BestellSuche from './BestellSuche.svelte';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import { escapeSchliesst } from '../ui/escapeSchliesst.js';

// Beim Bestellen scannt man Buch um Buch und klickt dazwischen in die Karte und in den Warenkorb. Den Weg
// im Browser prüft e2e/scan-ohne-feld.spec.js.
describe('BestellSuche: ein Scan gilt der Suche, wo auch immer der Fokus steht', () => {
	/** @type {HTMLButtonElement} */
	let plus;
	beforeEach(() => {
		vi.mocked(bestellStore.sucheSofort).mockClear();
		plus = document.body.appendChild(document.createElement('button'));
	});
	afterEach(() => plus.remove());

	it('sucht nach dem Buch, statt „+“ im Warenkorb noch einmal zu drücken', () => {
		const screen = render(BestellSuche);
		plus.focus();
		expect(tippe(plus, '9783161484100').defaultPrevented).toBe(true);
		expect(vi.mocked(bestellStore.sucheSofort).mock.calls).toEqual([['9783161484100']]);
		expect(document.activeElement).toBe(screen.getByRole('searchbox'));
	});

	it('lässt die Menge stehen, in der der Cursor gerade steht', async () => {
		const screen = render(BestellSuche);
		await fireEvent.click(screen.getByRole('button', { name: /Kolleg Politik/ }));
		const menge = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Menge'));
		await fireEvent.input(menge, { target: { value: '30' } });
		menge.focus();
		tippe(menge, '9783161484100');
		expect(menge.value).toBe('30');
		expect(vi.mocked(bestellStore.sucheSofort).mock.calls).toEqual([['9783161484100']]);
	});

	it('überlässt den Scan einem Fenster, das darüber offen steht', () => {
		render(BestellSuche);
		const schliesse = escapeSchliesst(() => {})();
		expect(tippe(plus, '9783161484100').defaultPrevented).toBe(false);
		expect(bestellStore.sucheSofort).not.toHaveBeenCalled();
		schliesse();
	});

	it('hört auf einer anderen Seite nicht mehr zu', () => {
		render(BestellSuche).unmount();
		expect(tippe(plus, '9783161484100').defaultPrevented).toBe(false);
		expect(bestellStore.sucheSofort).not.toHaveBeenCalled();
	});
});
