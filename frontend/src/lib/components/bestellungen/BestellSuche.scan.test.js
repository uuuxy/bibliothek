import { describe, it, expect, vi, beforeAll, beforeEach, afterEach } from 'vitest';
import { fireEvent, render, waitFor } from '@testing-library/svelte';

vi.mock('$lib/components/scanner/barcodeErkennung.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	erzeugeBarcodeErkenner: async () => ({
		name: 'test',
		detector: { detect: async () => [{ rawValue: '9783161484100' }] }
	})
}));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] })),
	apiPost: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../utils/audio.js', () => ({ spieleFehlerton: vi.fn() }));
vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: {
		searchResults: [],
		showDropdown: false,
		searchLoading: false,
		searchQuery: '',
		handleSearchInput: vi.fn(),
		resetSearch: vi.fn(),
		sucheSofort: vi.fn()
	}
}));

import BestellSuche from './BestellSuche.svelte';
import { apiPost } from '../../apiFetch.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { spieleFehlerton } from '../../utils/audio.js';
import { tippe } from '../../utils/scanTippen.js';
import { escapeSchliesst } from '../ui/escapeSchliesst.js';

const ISBN = '9783161484100';
const IM_KATALOG = { source: 'local', id: 't-1', isbn: ISBN, titel: 'Kolleg Politik' };
const IN_DER_DNB = { source: 'dnb', isbn: '978-3-16-148410-0', titel: 'Kolleg Politik (DNB)' };
const ABSAGE = 'Der Scan zählt nicht: Erst „In den Warenkorb“ oder „Abbrechen“ wählen';

beforeAll(() => {
	// Was jsdom für die Kamera fehlt, wie in inventur/routes/scanImKatalog.test.js.
	Object.defineProperty(navigator, 'mediaDevices', {
		configurable: true,
		value: { getUserMedia: async () => ({ getTracks: () => [] }) }
	});
	HTMLMediaElement.prototype.play = vi.fn().mockResolvedValue(undefined);
	Object.defineProperty(HTMLMediaElement.prototype, 'readyState', {
		configurable: true,
		get: () => 2
	});
});

// Beim Bestellen scannt man Buch um Buch und klickt dazwischen in die Karte und in den Warenkorb. Den Weg
// im Browser prüft e2e/scan-ohne-feld.spec.js.
describe('BestellSuche: ein Scan gilt der Suche, wo auch immer der Fokus steht', () => {
	/** @type {HTMLButtonElement} */
	let plus;
	beforeEach(() => {
		vi.clearAllMocks();
		bestellStore.searchQuery = '';
		vi.mocked(bestellStore.sucheSofort).mockResolvedValue([IM_KATALOG, IN_DER_DNB]);
		plus = document.body.appendChild(document.createElement('button'));
	});
	afterEach(() => plus.remove());

	it('legt das Buch auf die Karte, statt „+“ im Warenkorb noch einmal zu drücken', async () => {
		const screen = render(BestellSuche);
		plus.focus();
		expect(tippe(plus, ISBN).defaultPrevented).toBe(true);
		expect(vi.mocked(bestellStore.sucheSofort).mock.calls).toEqual([[ISBN]]);
		expect(document.activeElement).toBe(screen.getByRole('searchbox'));
		expect(await screen.findByText('Kolleg Politik')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'In den Warenkorb' })).toBeTruthy();
		expect(apiPost, 'das Buch steht schon im Katalog').not.toHaveBeenCalled();
	});

	it('überlässt dir die Wahl, wenn die Nummer zu keinem Buch eindeutig gehört', async () => {
		vi.mocked(bestellStore.sucheSofort).mockResolvedValue([IN_DER_DNB, IN_DER_DNB]);
		const screen = render(BestellSuche);
		tippe(plus, ISBN);
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('button', { name: 'In den Warenkorb' })).toBeNull();
		expect(apiPost).not.toHaveBeenCalled();
	});

	it('zählt nicht, solange die Karte offen ist: Buch und Menge bleiben, und eine Meldung sagt es', async () => {
		const screen = render(BestellSuche);
		tippe(plus, ISBN);
		const menge = /** @type {HTMLInputElement} */ (await screen.findByLabelText('Menge'));
		await fireEvent.input(menge, { target: { value: '30' } });
		bestellStore.searchQuery = 'faust';
		vi.mocked(bestellStore.resetSearch).mockClear();
		menge.focus();
		tippe(menge, '9783060130764');
		expect(menge.value).toBe('30');
		expect(bestellStore.resetSearch, 'angefangener Text bleibt').not.toHaveBeenCalled();
		expect(vi.mocked(bestellStore.sucheSofort).mock.calls).toEqual([[ISBN]]);
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([[ABSAGE, 'error']]);
		expect(spieleFehlerton).toHaveBeenCalledOnce();

		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		tippe(plus, '9783060130764');
		expect(bestellStore.sucheSofort).toHaveBeenLastCalledWith('9783060130764');
	});

	it('zählt auch nicht, solange das vorige Buch aus der DNB noch angelegt wird', async () => {
		vi.mocked(bestellStore.sucheSofort).mockResolvedValue([IN_DER_DNB]);
		vi.mocked(apiPost).mockReturnValue(new Promise(() => {}));
		render(BestellSuche);
		tippe(plus, ISBN);
		await waitFor(() => expect(apiPost).toHaveBeenCalledOnce());
		tippe(plus, '9783060130764');
		expect(bestellStore.sucheSofort).toHaveBeenCalledOnce();
		expect(snackbars.addToast).toHaveBeenCalledWith(ABSAGE, 'error');
	});

	it('gilt für die Kamera ebenso, und ihre Nummer bleibt bei offener Karte nicht im Feld', async () => {
		const screen = render(BestellSuche);
		const kamera = screen.getByRole('button', { name: /Kamera-Barcode-Scanner/ });
		await fireEvent.click(kamera);
		expect(
			await screen.findByRole('button', { name: 'In den Warenkorb' }, { timeout: 4000 })
		).toBeTruthy();
		vi.mocked(bestellStore.resetSearch).mockClear();

		await fireEvent.click(kamera);
		await waitFor(() => expect(snackbars.addToast).toHaveBeenCalledWith(ABSAGE, 'error'), {
			timeout: 4000
		});
		expect(bestellStore.sucheSofort).toHaveBeenCalledOnce();
		expect(bestellStore.resetSearch).toHaveBeenCalledOnce();
	});

	it('überlässt den Scan einem Fenster, das darüber offen steht', () => {
		render(BestellSuche);
		const schliesse = escapeSchliesst(() => {})();
		expect(tippe(plus, ISBN).defaultPrevented).toBe(false);
		expect(bestellStore.sucheSofort).not.toHaveBeenCalled();
		schliesse();
	});

	it('hört auf einer anderen Seite nicht mehr zu', () => {
		render(BestellSuche).unmount();
		expect(tippe(plus, ISBN).defaultPrevented).toBe(false);
		expect(bestellStore.sucheSofort).not.toHaveBeenCalled();
	});
});
