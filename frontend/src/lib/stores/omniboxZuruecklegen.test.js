import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup } from '@testing-library/svelte';

// Ein Kind hat ein Buch vorgemerkt, jemand holt es aus dem Regal und scannt es an der Theke: Der
// Server legt es für das Kind zurück („abholfach“). Das Fenster sagt, für wen. Ein anderes Konto, das
// gerade offen ist, bekommt es nicht.

vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiClient } from '../apiFetch.js';
import { spieleErfolgston, spieleFehlerton } from '../utils/audio.js';
import { snackbars } from './snackbars.svelte.js';
import { omniboxStore } from './omnibox.svelte.js';
import OmniboxThekeHinweise from '../components/omnibox/OmniboxThekeHinweise.svelte';

const ZURUECKGELEGT = {
	type: 'abholfach',
	book: { id: 'e-1', titel: 'Sternenfahrt' },
	has_vormerkung: true,
	vormerkung_titel: 'Sternenfahrt',
	vormerkung_user: 'Nora Eiche, 07A'
};
const SATZ = 'Vorgemerkt für Nora Eiche, 07A: nicht ins Regal stellen, ins Abholfach legen';

beforeEach(() => vi.clearAllMocks());
afterEach(() => {
	cleanup();
	omniboxStore.aktiverLeser = null;
	omniboxStore.nichtAusgeliehen = null;
	omniboxStore.vormerkungHinweis = null;
	omniboxStore.stoppeZeitgeber();
});

/** Scannt das Buch, mit oder ohne offenes Konto. @param {any} leser */
async function scanne(leser) {
	vi.mocked(apiClient.post).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => ZURUECKGELEGT })
	);
	omniboxStore.aktiverLeser = leser;
	omniboxStore.eingabe = 'B-1';
	await omniboxStore.fuehreAktionAus(null, null);
	return render(OmniboxThekeHinweise).container.textContent?.replace(/\s+/g, ' ').trim();
}

describe('Theke: ein vorgemerktes Buch aus dem Regal', () => {
	it('ohne Konto: grün, Fenster und Meldung, für wen es ist', async () => {
		const zeile = await scanne(null);

		expect(omniboxStore.vormerkungHinweis).toEqual({
			titel: 'Sternenfahrt',
			user: 'Nora Eiche, 07A'
		});
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([[SATZ, 'success']]);
		expect(omniboxStore.rueckmeldung.bildschirmLeuchten).toBe('success');
		expect(spieleErfolgston).toHaveBeenCalledTimes(1);
		expect(spieleFehlerton).not.toHaveBeenCalled();
		expect(omniboxStore.aktiverLeser, 'kein Konto geht auf').toBeNull();
		expect(zeile).toBe('');
	});

	it('am offenen Konto: nicht ausgeliehen, und kein „Erneut scannen“', async () => {
		const zeile = await scanne({ id: 'l-1', vorname: 'Mia', nachname: 'Muster', klasse: '07A' });

		expect(zeile).toBe(
			`Buch vorgemerkt: Es ist für jemand anderen reserviert und nicht auf Mia gebucht. ${SATZ}.`
		);
		expect(vi.mocked(snackbars.addToast).mock.calls).toEqual([[SATZ, 'warning']]);
		expect(omniboxStore.rueckmeldung.bildschirmLeuchten).toBe('warning');
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
		expect(omniboxStore.vormerkungHinweis?.user).toBe('Nora Eiche, 07A');
	});
});
