import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import DruckCenter from './DruckCenter.svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { apiFetch, apiGet } from '../../apiFetch.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

// Die Reiter laden beim Öffnen; hier zählt nur, welche es gibt.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(() => Promise.resolve({ ok: false, status: 403, json: async () => ({}) })),
	apiGet: vi.fn(() => Promise.resolve(null)),
	apiPost: vi.fn(() => Promise.resolve(null))
}));

// Der Menüpunkt öffnet mit jedem Recht eines Reiters (menue.js). Dahinter steht nur, was die
// Rolle öffnen darf: Ein Reiter, dessen Routen mit 403 antworten, wäre eine Tür ins Leere.
describe('Druck-Center', () => {
	// Attrappe und Zähler je Test neu: Die CI mischt die Reihenfolge.
	beforeEach(() => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: [] });
		vi.mocked(apiFetch).mockReset();
		uiStore.offeneEtiketten = 0;
	});

	/** @param {string[]} rechte */
	const reiter = (rechte) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
		const screen = render(DruckCenter);
		return screen.queryAllByRole('tab').map((t) => t.textContent?.trim().replace(/\s*\d+$/, ''));
	};

	it('zeigt mit edit_copies nur die fehlenden Etiketten', () => {
		expect(reiter(['edit_copies'])).toEqual(['Fehlende Etiketten']);
	});

	it('zeigt die Buch-Etiketten nur mit view_books und edit_copies', () => {
		// Gedruckt wird mit view_books, vermerkt mit edit_copies; der Helfer ab Werk hat nur das
		// erste und sieht das Druck-Center nicht (menue.test.js).
		expect(reiter(['view_books', 'edit_copies'])).toEqual(['Buch-Etiketten', 'Fehlende Etiketten']);
		expect(reiter(['view_books', 'edit_books'])).toEqual([]);
	});

	// Den Weg in den Druck gibt es nur mit dem Reiter „Buch-Etiketten“ (OFFEN 5.227).
	it.each([
		[['edit_copies'], false],
		[['view_books', 'edit_copies'], true]
	])('mit %j bieten die fehlenden Etiketten den Druck an: %s', async (rechte, druck) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
			url.includes('/anzahl') ? { anzahl: 1 } : [{ barcode_id: 'B-1', titel: 'Natura 2' }]
		);
		const screen = render(DruckCenter);
		await fireEvent.click(screen.getByRole('tab', { name: /Fehlende Etiketten/ }));
		// Der Knopf steht in der Auswahlleiste, also erst mit einem Haken.
		await fireEvent.click(await screen.findByLabelText('B-1 von „Natura 2“ auswählen'));
		expect(!!screen.queryByRole('button', { name: /an den Druck übergeben/i })).toBe(druck);
		vi.mocked(apiGet).mockImplementation(() => Promise.resolve(null));
	});

	// Bestellen, Anlegen, Aussondern und Löschen ändern die Zahl, und der Takt der Seitenleiste holt
	// sie nur alle zwei Minuten: Wer gerade fünf Exemplare angelegt hat, sähe hier noch die alte.
	it('holt beim Öffnen die Zahl der fehlenden Etiketten neu', async () => {
		const abruf = '/api/exemplare/etiketten-offen/anzahl';
		uiStore.offeneEtiketten = 2;
		reiter(['view_books']);
		expect(apiFetch).not.toHaveBeenCalledWith(abruf);

		// Nur auf diese Frage: Die Klassen des Reiters „Buch-Etiketten“ sind eine Liste.
		const sonst = vi.mocked(apiFetch).getMockImplementation();
		vi.mocked(apiFetch).mockImplementation(async (url, ...rest) =>
			url === abruf
				? /** @type {any} */ ({ ok: true, json: async () => ({ anzahl: 5 }) })
				: /** @type {any} */ (sonst)(url, ...rest)
		);
		reiter(['view_books', 'edit_copies']);
		await vi.waitFor(() => expect(uiStore.offeneEtiketten).toBe(5));
		expect(apiFetch).toHaveBeenCalledWith(abruf);
	});

	// Gedruckt wird zu jedem Schuljahr, das Design einmal eingerichtet: Wer nur Leser sieht, landet
	// beim Druck und nicht im Designer.
	it('zeigt mit view_students zuerst die Ausweise je Klasse, dahinter das Ausweis-Design', () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_students']
		});
		const screen = render(DruckCenter);
		const namen = screen.getAllByRole('tab').map((t) => t.textContent?.trim());
		expect(namen).toEqual(['Ausweise je Klasse', 'Ausweis-Design']);
		const gewaehlt = screen.getByRole('tab', { selected: true });
		expect(gewaehlt.textContent?.trim()).toBe('Ausweise je Klasse');
	});
});
