import { describe, it, expect, vi, afterEach } from 'vitest';
import { Schule } from './schule.svelte.js';

/** @param {object | null} angaben null: Der Server lehnt ab. */
function stelleSchule(angaben) {
	const leer = { name: '', strasse: '', plz: '', ort: '' };
	vi.stubGlobal('fetch', async () => ({
		ok: !!angaben,
		status: angaben ? 200 : 503,
		headers: new Headers(),
		json: async () => ({ ...leer, ...angaben })
	}));
}

const TAG = new Date(2026, 2, 5);

describe('Schule: Name und Anschrift für Katalog, Monitor und Quittung', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('nennt Name, Anschrift und den Ort vor dem Tag', async () => {
		stelleSchule({ name: 'Testschule', strasse: 'Schulweg 1', plz: '12345', ort: 'Musterstadt' });
		const schule = new Schule();
		await schule.lade();
		expect(schule.name).toBe('Testschule');
		expect(schule.anschrift).toBe('Schulweg 1 · 12345 Musterstadt');
		expect(schule.ortUndTag(TAG)).toBe('Musterstadt, den 05.03.2026');
	});

	it('heißt ohne Angaben „Schulbibliothek“ und nennt nur den Tag', async () => {
		stelleSchule({ plz: '12345' });
		const schule = new Schule();
		await schule.lade();
		expect(schule.name).toBe('Schulbibliothek');
		expect(schule.anschrift).toBe('');
		expect(schule.ortUndTag(TAG)).toBe('05.03.2026');
	});

	// Der Monitor fragt mit jedem Nachladen neu; ein Ausfall darf den Namen nicht vom Schirm nehmen.
	it('behält den Namen, wenn der Server später nicht antwortet', async () => {
		stelleSchule({ name: 'Testschule' });
		const schule = new Schule();
		await schule.lade();

		stelleSchule(null);
		await schule.lade();
		expect(schule.name).toBe('Testschule');

		vi.stubGlobal('fetch', async () => {
			throw new TypeError('Failed to fetch');
		});
		await schule.lade();
		expect(schule.name).toBe('Testschule');
	});

	it('heißt „Schulbibliothek“, wenn schon die erste Antwort ausbleibt', async () => {
		stelleSchule(null);
		const schule = new Schule();
		await schule.lade();
		expect(schule.name).toBe('Schulbibliothek');
	});

	it('hat bis zur ersten Antwort keinen Namen', () => {
		expect(new Schule().name).toBe('');
	});
});
