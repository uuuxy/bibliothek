import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiGet: vi.fn(),
	apiClient: { post: vi.fn(), put: vi.fn() },
	apiDelete: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', async (original) => ({
	.../** @type {any} */ (await original()),
	loeschenBestaetigen: vi.fn(async () => true)
}));

import { apiGet, apiClient, apiDelete } from '../../apiFetch.js';
import { loeschenBestaetigen, bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import Faecher from './Faecher.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPost = apiClient.post;
const apiPut = apiClient.put;
const DEUTSCH = { id: 'f1', bezeichnung: 'Deutsch' };
/** @param {string} name */
const knopf = (name) => /** @type {HTMLButtonElement} */ (screen.getByRole('button', { name }));
const feld = () => /** @type {HTMLInputElement} */ (screen.getByLabelText(/^Name/));
/** @param {string} wert */
const trage = (wert) => fireEvent.input(feld(), { target: { value: wert } });

async function oeffne() {
	render(Faecher);
	await screen.findByText('Deutsch');
}

// Die Fächer, aus denen das Buchformular wählt. Ein Fach braucht nur seinen Namen; an den Büchern
// zieht ein neuer Name mit.
describe('Fächer', () => {
	beforeEach(() => {
		vi.resetAllMocks();
		bestaetigungStore.antworten(null);
		vi.mocked(apiGet).mockResolvedValue([DEUTSCH]);
		vi.mocked(loeschenBestaetigen).mockResolvedValue(true);
	});

	it('legt ein Fach mit seinem Namen an und lädt die Liste neu', async () => {
		vi.mocked(apiPost).mockResolvedValue(antwort({}));
		await oeffne();
		expect(screen.getByRole('heading', { name: '1 Fach' })).toBeTruthy();
		vi.mocked(apiGet).mockResolvedValue([DEUTSCH, { id: 'f2', bezeichnung: 'Klimakunde' }]);

		await fireEvent.click(knopf('Fach anlegen'));
		await trage(' Klimakunde ');
		await fireEvent.click(knopf('Anlegen'));
		expect(apiPost).toHaveBeenCalledWith('/api/systematics', { bezeichnung: 'Klimakunde' });
		expect(await screen.findByText('Klimakunde')).toBeTruthy();
		expect(screen.getByRole('heading', { name: '2 Fächer' })).toBeTruthy();
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(snackbars.addToast).toHaveBeenCalledWith('Fach angelegt', 'success');
	});

	it('nennt beim Klick den fehlenden Namen und schickt nichts ab', async () => {
		await oeffne();
		await fireEvent.click(knopf('Fach anlegen'));
		await fireEvent.click(knopf('Anlegen'));
		expect(screen.getByText('Bitte einen Namen eintragen')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(feld()));
		expect(apiPost).not.toHaveBeenCalled();
	});

	it('benennt um und sagt, an wie vielen Büchern der Name mitgeht', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ titel_mitgezogen: 12 }));
		await oeffne();
		await fireEvent.click(knopf('„Deutsch“ umbenennen'));
		expect(screen.getByRole('dialog', { name: '„Deutsch“ umbenennen' })).toBeTruthy();
		expect(feld().value).toBe('Deutsch');
		expect(knopf('Umbenennen').disabled, 'unverändert ist noch keine Wahl').toBe(true);

		await trage('Germanistik');
		await fireEvent.click(knopf('Umbenennen'));
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Fach umbenannt, auch an 12 Büchern',
				'success'
			)
		);
		expect(apiPut).toHaveBeenCalledWith('/api/systematics/f1', { bezeichnung: 'Germanistik' });
	});

	it('sagt ohne Bücher nur, dass es umbenannt ist', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({ titel_mitgezogen: 0 }));
		await oeffne();
		await fireEvent.click(knopf('„Deutsch“ umbenennen'));
		await trage('Germanistik');
		await fireEvent.click(knopf('Umbenennen'));
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Fach umbenannt', 'success')
		);
	});

	// Die Meldung des Servers („Dieses Fach gibt es schon") steht im Dialog „Nicht angelegt“ (M3,
	// Dialogs: „General errors … should appear in a basic dialog when the confirming action
	// fails.“); die Eingabe bleibt.
	it('bleibt offen, wenn der Server ablehnt, und beginnt danach wieder leer', async () => {
		vi.mocked(apiPost).mockResolvedValue(
			antwort({ error: 'Dieses Fach gibt es schon' }, false, 409)
		);
		await oeffne();
		await fireEvent.click(knopf('Fach anlegen'));
		await trage('Deutsch');
		await fireEvent.click(knopf('Anlegen'));
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht angelegt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Dieses Fach gibt es schon');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		bestaetigungStore.antworten(false);
		await waitFor(() => expect(knopf('Anlegen').disabled).toBe(false));
		expect(feld().value).toBe('Deutsch');
		expect(apiPost).toHaveBeenCalledTimes(1);

		await fireEvent.click(knopf('Abbrechen'));
		await fireEvent.click(knopf('Fach anlegen'));
		expect(feld().value).toBe('');
	});

	it('schickt keinen zweiten Auftrag, solange der erste läuft', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(antwort({}))))
		);
		await oeffne();
		await fireEvent.click(knopf('Fach anlegen'));
		await trage('Klimakunde');
		await fireEvent.click(knopf('Anlegen'));
		expect(knopf('Anlegen').disabled).toBe(true);
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld().form));
		expect(apiPost).toHaveBeenCalledTimes(1);
		fertig();
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});

	// Ein zweiter Auftrag zum Löschen vor der Antwort schickte ein zweites DELETE: Nach „Fach
	// gelöscht" stand „Dieses Fach gibt es nicht mehr".
	it('löscht nach der Rückfrage, und nur einmal', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiDelete).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(null)))
		);
		await oeffne();
		const loeschen = knopf('„Deutsch“ löschen');
		await fireEvent.click(loeschen);
		expect(loeschenBestaetigen).toHaveBeenCalledWith('Fach „Deutsch“ löschen?');
		await waitFor(() => expect(apiDelete).toHaveBeenCalledWith('/api/systematics/f1'));
		await fireEvent.click(loeschen);
		expect(apiDelete).toHaveBeenCalledTimes(1);
		expect(loeschen.disabled).toBe(true);

		vi.mocked(apiGet).mockResolvedValue([]);
		fertig();
		expect(await screen.findByText('Noch kein Fach angelegt')).toBeTruthy();
		expect(snackbars.addToast).toHaveBeenCalledWith('Fach gelöscht', 'success');
	});

	it('löscht nichts, wenn die Rückfrage verneint wird', async () => {
		vi.mocked(loeschenBestaetigen).mockResolvedValue(false);
		await oeffne();
		await fireEvent.click(knopf('„Deutsch“ löschen'));
		expect(apiDelete).not.toHaveBeenCalled();
	});

	it('zeigt den Grund, wenn die Liste nicht kommt, und lädt auf Wunsch neu', async () => {
		vi.mocked(apiGet).mockRejectedValueOnce(new Error('Die Datenbank antwortet nicht'));
		render(Faecher);
		expect(await screen.findByText('Fächer nicht geladen')).toBeTruthy();
		expect(screen.getByText('Die Datenbank antwortet nicht')).toBeTruthy();
		expect(screen.queryByText('Noch kein Fach angelegt')).toBeNull();
		await fireEvent.click(knopf('Erneut versuchen'));
		expect(await screen.findByText('Deutsch')).toBeTruthy();
	});

	it('sagt, wenn es noch kein Fach gibt', async () => {
		vi.mocked(apiGet).mockResolvedValue([]);
		render(Faecher);
		expect(await screen.findByText('Noch kein Fach angelegt')).toBeTruthy();
		expect(knopf('Fach anlegen')).toBeTruthy();
	});
});

// Der Kopf „Fach“ ordnet nach dem Alphabet, Umlaute bei ihrem Grundbuchstaben; der zweite Klick
// dreht die Liste um.
describe('Fächer: Sortieren', () => {
	beforeEach(() => {
		vi.resetAllMocks();
		vi.mocked(apiGet).mockResolvedValue([
			DEUTSCH,
			{ id: 'f2', bezeichnung: 'Biologie' },
			{ id: 'f3', bezeichnung: 'Ästhetik' }
		]);
	});

	it('ordnet nach dem Namen und dreht mit einem Klick um', async () => {
		await oeffne();
		const folge = () =>
			screen
				.getAllByRole('row')
				.slice(1)
				.map((z) => z.querySelector('td')?.textContent?.trim())
				.join(' ');

		expect(folge()).toBe('Ästhetik Biologie Deutsch');
		await fireEvent.click(knopf('Nach Fach absteigend sortieren'));
		expect(folge()).toBe('Deutsch Biologie Ästhetik');
	});
});
