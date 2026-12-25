import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import Katalogseite from './KatalogSuche.svelte';
import { holeBuecherListe } from '$lib/admin_api.js';
import { vergissTitelListen } from '$lib/titelListe.svelte.js';
import { beginneKatalogVorn } from '$lib/store.svelte.js';
import { apiClient } from '../../lib/apiFetch.js';
import { authStore } from '../../lib/stores/authStore.svelte.js';
import { bestaetigungStore } from '../../lib/stores/bestaetigung.svelte.js';
import { snackbars } from '../../lib/stores/snackbars.svelte.js';

vi.mock('../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { put: vi.fn() },
	apiFetch: vi.fn(async (/** @type {string} */ pfad) => ({
		ok: true,
		json: async () =>
			pfad.startsWith('/api/schlagworte')
				? [{ wort: 'Steinzeit', titel: 4 }]
				: pfad.startsWith('/api/signaturen')
					? []
					: { treffer: null }
	}))
}));
vi.mock('$lib/admin_api.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	holeBuecherListe: vi.fn()
}));

const titel = (
	/** @type {string} */ id,
	/** @type {string} */ title,
	/** @type {any} */ felder
) => ({
	id,
	title,
	author: 'Nachname, Vorname',
	...felder
});
// „Die Höhle“ steht in zwei Auflagen im Bestand: eine Kachel, zwei Titel.
const KATALOG = [
	titel('h2', 'Die Höhle', { werkId: 'w1', werkRang: 0 }),
	titel('h1', 'Die Höhle', { werkId: 'w1', werkRang: 1 }),
	titel('m1', 'Mammutjäger', {})
];

const antwort = (/** @type {any} */ daten) =>
	/** @type {any} */ ({ ok: true, json: async () => daten });
const abgelehnt = (/** @type {string} */ satz) =>
	/** @type {any} */ ({
		ok: false,
		status: 404,
		text: async () => JSON.stringify({ error: satz })
	});
const gesendet = () => vi.mocked(apiClient.put).mock.lastCall;
const leiste = () => screen.getByRole('region', { name: 'Aktionen für die ausgewählten Bücher' });
const dialog = () => screen.getByRole('dialog', { name: 'Schlagwort hinzufügen' });

beforeEach(() => {
	vergissTitelListen();
	beginneKatalogVorn();
	snackbars.toasts = [];
	authStore.currentUser = /** @type {any} */ ({ permissions: ['edit_books'] });
	vi.mocked(holeBuecherListe).mockReset().mockResolvedValue(KATALOG);
	vi.mocked(apiClient.put).mockReset();
});

async function kreuzeBeideAn() {
	render(Katalogseite);
	for (const name of ['Die Höhle', 'Mammutjäger']) {
		await fireEvent.click(await screen.findByRole('checkbox', { name: `${name} auswählen` }));
	}
}
async function oeffneDialog() {
	await kreuzeBeideAn();
	await fireEvent.click(within(leiste()).getByRole('button', { name: 'Schlagwort hinzufügen' }));
}
const feld = () => within(dialog()).getByRole('combobox', { name: /Schlagwort/ });
const bestaetige = () =>
	fireEvent.click(within(dialog()).getByRole('button', { name: 'Hinzufügen' }));

describe('Suche & Filter: ein Schlagwort für die angekreuzten Bücher', () => {
	it('gibt es allen Auflagen, lädt die Liste neu und lässt die Kreuze stehen', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(
			antwort({ wort: 'Steinzeit', titel_ids: ['h1', 'h2', 'm1'] })
		);
		await oeffneDialog();
		expect(dialog().textContent).toContain('Gilt für 2 Bücher');
		await fireEvent.input(feld(), { target: { value: ' steinzeit ' } });
		await bestaetige();

		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(gesendet()?.[0]).toBe('/api/buecher/titel/schlagwort');
		expect(gesendet()?.[1]).toEqual({
			wort: 'steinzeit',
			titel_ids: ['h2', 'h1', 'm1'],
			entfernen: false
		});
		// Die gespeicherte Schreibweise und die Zahl der Bücher, nicht der Auflagen.
		expect(snackbars.toasts[0].message).toBe('„Steinzeit“ zu 2 Büchern hinzugefügt');
		expect(holeBuecherListe).toHaveBeenCalledTimes(2);
		expect(leiste().textContent).toContain('2 ausgewählt');
	});

	it('„Rückgängig“ nimmt es nur den Titeln, die es hier bekommen haben', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(antwort({ wort: 'Steinzeit', titel_ids: ['m1'] }));
		await oeffneDialog();
		await fireEvent.input(feld(), { target: { value: 'Steinzeit' } });
		await bestaetige();
		await waitFor(() =>
			expect(snackbars.toasts[0]?.message).toBe('„Steinzeit“ zu 1 Buch hinzugefügt')
		);
		expect(snackbars.toasts[0].aktion?.label).toBe('Rückgängig');

		snackbars.toasts[0].aktion?.onClick();
		await waitFor(() => expect(snackbars.toasts[0].message).toBe('„Steinzeit“ wieder entfernt'));
		expect(gesendet()?.[1]).toEqual({ wort: 'Steinzeit', titel_ids: ['m1'], entfernen: true });
		expect(holeBuecherListe).toHaveBeenCalledTimes(3);
	});

	it('hatten es alle schon, gibt es nichts rückgängig zu machen', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(antwort({ wort: 'Steinzeit', titel_ids: [] }));
		await oeffneDialog();
		await fireEvent.input(feld(), { target: { value: 'Steinzeit' } });
		await bestaetige();
		await waitFor(() =>
			expect(snackbars.toasts[0]?.message).toBe('„Steinzeit“ war schon eingetragen')
		);
		expect(snackbars.toasts[0].aktion).toBeUndefined();
	});

	it('ein leeres Feld nennt sich selbst, gesendet wird nichts', async () => {
		await oeffneDialog();
		await bestaetige();
		expect(feld().getAttribute('aria-invalid')).toBe('true');
		expect(dialog().textContent).toContain('Bitte ein Schlagwort eintragen');
		expect(apiClient.put).not.toHaveBeenCalled();
	});

	it('eine Ablehnung nennt den Grund des Servers, und der Dialog bleibt mit der Eingabe stehen', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(abgelehnt('Ein gewähltes Buch gibt es nicht mehr'));
		await oeffneDialog();
		await fireEvent.input(feld(), { target: { value: 'Steinzeit' } });
		await bestaetige();
		await waitFor(() =>
			expect(bestaetigungStore.anfrage).toMatchObject({
				titel: 'Nicht hinzugefügt',
				text: 'Ein gewähltes Buch gibt es nicht mehr'
			})
		);
		expect(snackbars.toasts).toHaveLength(0);
		expect(/** @type {HTMLInputElement} */ (feld()).value).toBe('Steinzeit');
	});

	it('wer Titel nicht bearbeiten darf, druckt nur die Liste', async () => {
		authStore.currentUser = /** @type {any} */ ({ permissions: ['view_books'] });
		await kreuzeBeideAn();
		expect(within(leiste()).queryByRole('button', { name: /Schlagwort/ })).toBeNull();
		expect(within(leiste()).getByRole('button', { name: /Liste drucken/ })).toBeTruthy();
	});
});
