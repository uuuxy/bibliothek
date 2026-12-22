import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup } from '@testing-library/svelte';

// Bei offener Akte erwartet die Theke eine Ausleihe. Ein Buch, das auf jemand anderen verbucht oder
// abgeschrieben war, nimmt der Scan nur zurück; ausgeliehen ist es erst nach dem nächsten. Das
// sagen Blitz, Ton, Meldung und eine Zeile über dem Konto, außer das Buch liegt jetzt für jemand
// anderen bereit: Dann lehnte der Server den nächsten Scan ab.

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

const MIA = { id: 'l-1', vorname: 'Mia', nachname: 'Muster', klasse: '07A', art: 'schueler' };
const RUECKKEHR = { type: 'info', message: 'Buch reaktiviert', book: { titel: 'Sternenfahrt' } };
const FREMD = {
	type: 'rueckgabe',
	fremdrueckgabe: true,
	vorbesitzer: { vorname: 'Tom', nachname: 'Test' },
	book: { titel: 'Sternenfahrt' }
};
const FREMD_SATZ = '„Sternenfahrt“ war auf Tom Test verbucht und wurde dort zurückgegeben';
const FREMD_ANFANG =
	'Fremdrückgabe: Buch war auf Tom Test verbucht und wurde dort zurückgegeben und';
const RUECKKEHR_ANFANG = 'Buch reaktiviert: Es ist wieder im Bestand und';
const FACH = 'Vorgemerkt für Nora Eiche, 07A: nicht ins Regal stellen, ins Abholfach legen';

beforeEach(() => vi.clearAllMocks());
afterEach(() => {
	cleanup();
	omniboxStore.aktiverLeser = null;
	omniboxStore.nichtAusgeliehen = null;
	omniboxStore.vormerkungHinweis = null;
	omniboxStore.stoppeZeitgeber();
});

/** Scannt bei offener Akte und liefert die Zeile über dem Konto. @param {any} daten */
async function scanneBeiMia(daten) {
	vi.mocked(apiClient.post).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => daten })
	);
	omniboxStore.aktiverLeser = { ...MIA };
	omniboxStore.eingabe = 'B-1';
	const neuLaden = vi.fn();
	await omniboxStore.fuehreAktionAus(null, neuLaden);
	expect(neuLaden, 'die Akte lädt neu').toHaveBeenCalledTimes(1);
	const zeile = render(OmniboxThekeHinweise).container.textContent;
	return zeile
		?.replace(/warning/, '')
		.replace(/\s+/g, ' ')
		.trim();
}

const meldung = () => vi.mocked(snackbars.addToast).mock.calls;

describe('Theke: der Scan hat das Buch nicht ausgeliehen', () => {
	it.each([
		['ein abgeschriebenes Buch', RUECKKEHR, 'Buch reaktiviert', RUECKKEHR_ANFANG],
		['ein fremdes Buch', FREMD, FREMD_SATZ, FREMD_ANFANG]
	])('%s: orange, Fehlerton, Meldung und Zeile', async (_, daten, satz, anfang) => {
		const zeile = await scanneBeiMia(daten);

		expect(zeile).toBe(`${anfang} nicht auf Mia gebucht. Erneut scannen, um es auszuleihen.`);
		expect(meldung()).toEqual([[`${satz}. Erneut scannen, um es an Mia auszuleihen.`, 'warning']]);
		expect(omniboxStore.rueckmeldung.bildschirmLeuchten).toBe('warning');
		expect(omniboxStore.rueckmeldung.randLeuchten).toBe('orange');
		expect(spieleFehlerton).toHaveBeenCalledTimes(1);
		expect(spieleErfolgston).not.toHaveBeenCalled();
	});

	it('nennt dabei, was mit der Forderung geschah', async () => {
		const storno = 'Buch reaktiviert. Die Forderung über 12,00 € ist storniert.';
		await scanneBeiMia({ ...RUECKKEHR, message: storno, aufsicht_informieren: 'Bitte melden' });

		expect(meldung()).toEqual([
			[`${storno} Bitte melden. Erneut scannen, um es an Mia auszuleihen.`, 'warning']
		]);
	});

	it.each([
		['ein abgeschriebenes Buch', RUECKKEHR, 'Buch reaktiviert', RUECKKEHR_ANFANG],
		['ein fremdes Buch', FREMD, FREMD_SATZ, FREMD_ANFANG]
	])('%s, auf das jemand anderes wartet: keine Aufforderung', async (_, daten, satz, anfang) => {
		const wartet = { has_vormerkung: true, vormerkung_user: 'Nora Eiche, 07A' };
		const zeile = await scanneBeiMia({ ...daten, ...wartet });

		expect(zeile).toBe(`${anfang} nicht auf Mia gebucht. ${FACH}.`);
		expect(meldung()).toEqual([[satz, 'warning']]);
		expect(omniboxStore.vormerkungHinweis?.user).toBe('Nora Eiche, 07A');
	});

	it('wartet der Leser selbst darauf, leiht es ihm der nächste Scan aus', async () => {
		const wartet = { has_vormerkung: true, vormerkung_user: 'Mia Muster, 07A' };

		expect(await scanneBeiMia({ ...RUECKKEHR, ...wartet })).toMatch(/Erneut scannen/);
		expect(meldung()[0][0]).toMatch(/Erneut scannen, um es an Mia auszuleihen/);
	});
});
