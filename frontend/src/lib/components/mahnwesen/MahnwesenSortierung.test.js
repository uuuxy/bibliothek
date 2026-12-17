import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import MahnwesenTabelle from './MahnwesenTabelle.svelte';
import { apiFetch } from '../../apiFetch.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

/**
 * Die Spaltenköpfe der Mahnliste. Die Tage sind so gewählt, dass die Vorgabe (am längsten
 * überfällig zuerst), der Nachname und der Vorname drei verschiedene Reihenfolgen ergeben.
 */
/** @param {string} id @param {string} vorname @param {string} nachname @param {number} tage */
const kind = (id, vorname, nachname, tage) => ({
	schueler_id: id,
	name: `${vorname} ${nachname}`,
	nachname,
	klasse: '07H2',
	medien: [{ ausleihe_id: `a-${id}`, titel: 'Band', tage_ueberfaellig: tage, mahnstufe: 0 }]
});

beforeEach(async () => {
	/** @type {any} */ (apiFetch).mockResolvedValue({
		ok: true,
		json: async () => ({
			klassen: [
				{
					klasse: '07H2',
					schueler: [
						kind('s1', 'Anna', 'Zeidler', 30),
						kind('s2', 'Bodo', 'Ahrens', 5),
						kind('s3', 'Clara', 'Maier', 12)
					]
				}
			]
		})
	});
	await mahnwesenStore.lade();
});

/** @param {HTMLElement} container */
const nachnamen = (container) =>
	[...container.querySelectorAll('tbody tr')].map(
		(z) => z.textContent?.match(/Zeidler|Ahrens|Maier/)?.[0]
	);

describe('MahnwesenTabelle: Sortieren', () => {
	it('ordnet „Schüler“ nach dem Nachnamen und „Status“ nach Dringlichkeit', async () => {
		const liste = render(MahnwesenTabelle);
		expect(nachnamen(liste.container)).toEqual(['Zeidler', 'Maier', 'Ahrens']);

		await fireEvent.click(liste.getByRole('button', { name: 'Nach Schüler sortieren' }));
		expect(nachnamen(liste.container)).toEqual(['Ahrens', 'Maier', 'Zeidler']);

		await fireEvent.click(liste.getByRole('button', { name: 'Nach Status sortieren' }));
		expect(nachnamen(liste.container)).toEqual(['Zeidler', 'Maier', 'Ahrens']);

		await fireEvent.click(liste.getByRole('button', { name: 'Nach Status absteigend sortieren' }));
		expect(nachnamen(liste.container)).toEqual(['Ahrens', 'Maier', 'Zeidler']);
	});
});
