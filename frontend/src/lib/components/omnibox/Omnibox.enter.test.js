import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup, waitFor, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { spieleFehlerton } from '../../utils/audio.js';
import { tippe, tippeText } from '../../utils/scanTippen.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import Omnibox from './Omnibox.svelte';

// Enter im Scanfeld, mit den Tasten eines Menschen und eines Handscanners. Was der Store daraus macht,
// steht in stores/omniboxUnbekannteNummer.test.js; hier geht es um das Feld: ob es den Scanner erkennt,
// was markiert ist und wohin der nächste Scan schreibt.

const MIA = { id: 'l-1', vorname: 'Mia', nachname: 'Muster', art: 'schueler' };
const TOM = { id: 'l-2', vorname: 'Tom', nachname: 'Muster', art: 'schueler' };
const MENSCH = 120;

beforeEach(() => {
	vi.clearAllMocks();
	document.elementFromPoint = () => null;
	vi.mocked(apiFetch).mockImplementation(async () =>
		serverAntwort(200, { students: [MIA, TOM], books: [] })
	);
	vi.mocked(apiClient.post).mockImplementation(async (_pfad, rumpf) =>
		serverAntwort(
			200,
			/** @type {any} */ (rumpf).query === 'B-4711'
				? { type: 'rueckgabe', book: { titel: 'Momo' } }
				: { type: 'search_results' }
		)
	);
});
afterEach(() => {
	omniboxStore.suche.leere();
	omniboxStore.rueckmeldung.clearFehlerBanner();
	cleanup();
	omniboxStore.stoppeZeitgeber();
});

const feld = () => /** @type {HTMLInputElement} */ (document.getElementById('omnibox-input'));
const liste = () => document.getElementById('omnibox-dropdown');
const gesendet = () =>
	vi.mocked(apiClient.post).mock.calls.map((c) => /** @type {any} */ (c[1]).query);

/** Die Theke, und ein Mensch hat „Muster“ getippt und Enter gedrückt. */
async function musterGesucht() {
	render(Omnibox, { props: { onSelectBook: vi.fn() } });
	await waitFor(() => expect(document.activeElement).toBe(feld()));
	tippe(feld(), 'Muster', MENSCH);
	await waitFor(() => expect(liste()?.textContent).toContain('Mia Muster'));
	// Ein Scan, der vor dem Ende dieses Auftrags käme, stünde als nicht gebucht da.
	await new Promise((fertig) => setTimeout(fertig));
}

// Jemand beginnt einen Namen zu tippen, da liegt die Karte schon da: Gesendet wurde „MülB-4711“.
describe('Scanfeld: Scan hinter angefangenem Text', () => {
	it('bucht genau die gescannte Nummer', async () => {
		render(Omnibox, { props: { onSelectBook: vi.fn() } });
		await waitFor(() => expect(document.activeElement).toBe(feld()));
		tippeText(feld(), 'Mül', MENSCH);
		tippe(feld(), 'B-4711');
		await waitFor(() => expect(gesendet()).toEqual(['B-4711']));
		await waitFor(() => expect(feld().value).toBe(''));
		expect(spieleFehlerton).not.toHaveBeenCalled();
	});
});

describe('Scanfeld: Enter nach einem getippten Namen', () => {
	it('lässt die Liste offen und den Namen stehen; der nächste Scan ersetzt ihn und bucht', async () => {
		await musterGesucht();
		const { value, selectionStart, selectionEnd } = feld();
		expect([value, selectionStart, selectionEnd]).toEqual(['Muster', 0, 6]);
		expect(spieleFehlerton).not.toHaveBeenCalled();

		tippe(feld(), 'B-4711');

		await waitFor(() => expect(gesendet()).toEqual(['Muster', 'B-4711']));
		await waitFor(() => expect(feld().value).toBe(''));
		expect(liste()).toBeNull();
	});

	it('nimmt mit Pfeil und Enter den markierten Leser', async () => {
		await musterGesucht();

		await fireEvent.keyDown(feld(), { key: 'ArrowDown' });
		await fireEvent.keyDown(feld(), { key: 'ArrowDown' });
		await fireEvent.keyDown(feld(), { key: 'Enter' });

		await waitFor(() => expect(gesendet()).toEqual(['Muster', 'leser:l-2']));
	});

	it('bucht den nächsten Scan auch, wenn in der Liste schon jemand markiert ist', async () => {
		await musterGesucht();
		await fireEvent.keyDown(feld(), { key: 'ArrowDown' });
		expect(omniboxStore.suche.markierterTreffer).toBe(0);

		// Zwischen zwei Tasten eines Scanners zeichnet Svelte neu.
		for (const zeichen of 'B-4711') {
			feld().setRangeText(zeichen, feld().selectionStart ?? 0, feld().selectionEnd ?? 0, 'end');
			await fireEvent.input(feld());
		}
		await fireEvent.keyDown(feld(), { key: 'Enter' });

		expect(omniboxStore.suche.markierterTreffer).toBe(-1);
		expect(gesendet(), 'Enter nahm den markierten Leser').toEqual(['Muster']);
	});
});

describe('Scanfeld: Enter nach einem Scan', () => {
	it('gibt den Fehlerton und leert das Feld, wenn niemand die Nummer kennt', async () => {
		render(Omnibox, { props: { onSelectBook: vi.fn() } });
		await waitFor(() => expect(document.activeElement).toBe(feld()));

		tippe(feld(), '9783161484100');
		await waitFor(() => expect(spieleFehlerton).toHaveBeenCalledTimes(1));
		await tick();

		expect(feld().value).toBe('');
		expect(liste()).toBeNull();
		expect(document.querySelector('[role=alert]')?.textContent).toContain('ISBN vom Verlag');
	});
});
