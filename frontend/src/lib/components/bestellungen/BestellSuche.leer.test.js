import { describe, it, expect, vi, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: {
		searchResults: [],
		showDropdown: true,
		searchLoading: false,
		dnbAusfall: false,
		searchQuery: 'xyz',
		suppliers: [],
		handleSearchInput: vi.fn(),
		resetSearch: vi.fn()
	}
}));

import { bestellStore } from '../../stores/bestellStore.svelte.js';
import BestellSuche from './BestellSuche.svelte';

// Eine Suche ohne Treffer sagt es, wie die übrigen Titelsuchen; sonst sähe sie aus wie eine, die
// abbrach (OFFEN 5.228). Fiel die DNB aus, steht nur das da: Sie hätte den Titel kennen können.
describe('Bestellsuche ohne Treffer', () => {
	afterEach(() => (bestellStore.dnbAusfall = false));

	it.each([
		['sagt „Keine Titel gefunden“', false, true],
		['nennt bei einem Ausfall der DNB nur den Ausfall', true, false]
	])('%s', (_n, ausfall, satz) => {
		bestellStore.dnbAusfall = ausfall;
		const screen = render(BestellSuche);
		expect(!!screen.queryByText('Keine Titel gefunden')).toBe(satz);
		expect(!!screen.queryByText(/Die DNB ist nicht erreichbar/)).toBe(ausfall);
	});
});
