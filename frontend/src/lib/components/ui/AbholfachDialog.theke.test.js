import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { spieleFehlerton } from '../../utils/audio.js';
import { tippe } from '../../utils/scanTippen.js';
import { abholfachStore, erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import Omnibox from '../omnibox/Omnibox.svelte';
import AbholfachDialog from './AbholfachDialog.svelte';

// Wer nach „Einbuchen“ zur Ausleihe wechselt und weiterscannt, bekommt den Hinweis dort. Der Scanner
// tippt in das, was den Fokus hat, und endet mit Enter: Auf „Verstanden“ wäre der Hinweis ungelesen
// weg, das Buch käme ins Regal, und gebucht wäre der Scan auch nicht.

const anna = { barcode_id: 'B-7', titel: 'Sternenfahrt', abholfach: 'Anna Warte, 07B' };
const HINWEIS = { name: 'Ins Abholfach legen' };

beforeEach(() => {
	vi.clearAllMocks();
	abholfachStore.verwirf();
	// jsdom kennt keine Maße: Ohne Attrappe fände die Fokusfalle keinen Knopf.
	vi.spyOn(HTMLElement.prototype, 'getClientRects').mockReturnValue(/** @type {any} */ ([{}]));
	document.elementFromPoint = () => null;
});
afterEach(() => {
	cleanup();
	omniboxStore.stoppeZeitgeber();
	omniboxStore.sperrHinweis = null;
	omniboxStore.eingabe = '';
	vi.restoreAllMocks();
});

const scanfeld = () => /** @type {HTMLInputElement} */ (document.getElementById('omnibox-input'));
const mitFokus = () => /** @type {HTMLElement} */ (document.activeElement);

/** Die Ausleihe mit dem Fokus im Scanfeld. */
async function ausleihe() {
	const screen = render(AbholfachDialog);
	render(Omnibox, { props: { onSelectBook: vi.fn() } });
	await waitFor(() => expect(mitFokus()).toBe(scanfeld()));
	return screen;
}

/** Der Hinweis geht auf und hat den Fokus. */
async function hinweisGehtAuf() {
	void erzeugeAbholfachHinweis()([anna]);
	await tick();
	await tick();
}

/** Das Enter, das niemand anhält, drückt den Knopf mit dem Fokus, wie im Browser. @param {KeyboardEvent} enter */
function druecktDenKnopf(enter) {
	if (!enter.defaultPrevented) mitFokus().click();
}

describe('AbholfachDialog über der Ausleihe', () => {
	it('bleibt bei einem Scan stehen und gibt den Fehlerton; das Enter eines Menschen schließt ihn', async () => {
		const screen = await ausleihe();
		await hinweisGehtAuf();
		expect(mitFokus().textContent?.trim()).toBe('Verstanden');

		druecktDenKnopf(tippe(mitFokus(), 'B-4711'));
		await tick();

		expect(screen.queryByRole('dialog', HINWEIS), 'der Scan schloss den Hinweis').not.toBeNull();
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
		expect(apiClient.post).not.toHaveBeenCalled();

		druecktDenKnopf(tippe(mitFokus(), ''));
		await tick();
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(mitFokus(), 'der nächste Scan bucht wieder').toBe(scanfeld());
	});

	it('bleibt auch stehen, wenn er mitten in einem Scan aufgeht, und das Scanfeld ist danach leer', async () => {
		const screen = await ausleihe();
		let zeit = 1000;
		/** @param {string} key */
		const druecke = (key) => {
			const ziel = mitFokus();
			const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
			Object.defineProperty(e, 'timeStamp', { value: (zeit += 5) });
			ziel.dispatchEvent(e);
			if (ziel instanceof HTMLInputElement && !e.defaultPrevented) {
				ziel.value += key;
				ziel.dispatchEvent(new Event('input', { bubbles: true }));
			}
			return e;
		};
		for (const key of 'B-47') druecke(key);
		expect(scanfeld().value).toBe('B-47');
		await hinweisGehtAuf();
		for (const key of '11') druecke(key);
		druecktDenKnopf(druecke('Enter'));
		await tick();

		expect(screen.queryByRole('dialog', HINWEIS)).not.toBeNull();
		expect(scanfeld().value, 'der nächste Scan stünde dahinter').toBe('');
		expect(omniboxStore.eingabe).toBe('');
	});

	it('behält den Fokus, wenn unter ihm eine Buchung fertig wird', async () => {
		await ausleihe();
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.post).mockImplementation(() => new Promise((ja) => (antworte = ja)));
		tippe(scanfeld(), 'B-4711');
		await waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(1));
		await hinweisGehtAuf();

		antworte(serverAntwort(200, { type: 'ausleihe', book: { titel: 'Momo' } }));
		// Der Fokussprung ins Scanfeld wartet 50 ms.
		await new Promise((r) => setTimeout(r, 80));

		expect(mitFokus().textContent?.trim()).toBe('Verstanden');
	});

	it('tritt hinter die Rückfrage zurück, die der laufende Scan öffnet, und steht danach wieder da', async () => {
		const screen = await ausleihe();
		await hinweisGehtAuf();

		omniboxStore.sperrHinweis = { message: 'Zu viele überfällig', query: 'B-4711', art: 'leser' };
		await tick();
		await tick();
		expect(screen.queryByRole('dialog', HINWEIS), 'verdeckt die Rückfrage').toBeNull();
		expect(mitFokus().closest('[role="dialog"], [role="alertdialog"]')).not.toBeNull();

		omniboxStore.sperrHinweis = null;
		await tick();
		expect(screen.getByRole('dialog', HINWEIS).textContent).toContain('B-7');
	});
});
