import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiClient: { post: vi.fn(), put: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import SignaturDialog from './SignaturDialog.svelte';

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});
const apiPost = apiClient.post;
const apiPut = apiClient.put;

const onclose = vi.fn();
const onfertig = vi.fn();

/** @param {any} auftrag */
const oeffne = (auftrag) => render(SignaturDialog, { props: { auftrag, onclose, onfertig } });
/** @param {RegExp} etikett */
const feld = (etikett) => /** @type {HTMLInputElement} */ (screen.getByLabelText(etikett));
/** @param {RegExp} etikett @param {string} wert */
const trage = (etikett, wert) => fireEvent.input(feld(etikett), { target: { value: wert } });
/** @param {string} name */
const knopf = (name) => /** @type {HTMLButtonElement} */ (screen.getByRole('button', { name }));

describe('SignaturDialog: anlegen', () => {
	beforeEach(() => vi.resetAllMocks());

	it('nennt beim Klick, was fehlt, und schickt nichts ab', async () => {
		oeffne({ art: 'anlegen' });
		await fireEvent.click(knopf('Anlegen'));
		expect(screen.getByText('Bitte ein Kürzel eintragen')).toBeTruthy();
		expect(screen.getByText('Bitte einen Namen eintragen')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(feld(/^Kürzel/)));

		await trage(/^Kürzel/, 'Kri');
		await fireEvent.click(knopf('Anlegen'));
		expect(screen.queryByText('Bitte ein Kürzel eintragen')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(feld(/^Name/)));
		expect(apiPost).not.toHaveBeenCalled();
	});

	it('schickt auch mit Namen nichts ab, solange das Kürzel fehlt', async () => {
		oeffne({ art: 'anlegen' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		expect(screen.getByText('Bitte ein Kürzel eintragen')).toBeTruthy();
		expect(apiPost).not.toHaveBeenCalled();
	});

	// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter; im Dialog legte das eine
	// Signatur mit der Nummer des Buchs an.
	it('nimmt einen Scan ins offene Feld nicht als Namen', async () => {
		oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		const name = feld(/^Name/);
		expect(tippe(name, 'B-00123').defaultPrevented).toBe(true);
		expect(name.value).toBe('');
	});

	it('zeigt ohne Buch ein Beispiel für den Buchrücken', async () => {
		oeffne({ art: 'anlegen' });
		expect(screen.getByText('Auf dem Buchrücken steht dann zum Beispiel „Kri / Mül“')).toBeTruthy();
		await trage(/^Kürzel/, 'Nat');
		expect(screen.getByText('Auf dem Buchrücken steht dann zum Beispiel „Nat / Mül“')).toBeTruthy();
	});

	it('zeigt zum Buch dessen Aufschrift, ohne Autor aus dem Titel', async () => {
		oeffne({ art: 'anlegen', kuerzel: 'Mag', buch: { autor: '', titel: 'Der Spiegel' } });
		expect(screen.getByText('Auf dem Buchrücken steht dann „Mag / Spi“')).toBeTruthy();
	});

	it('meldet die angelegte Signatur', async () => {
		vi.mocked(apiPost).mockResolvedValue(antwort({}));
		oeffne({ art: 'anlegen' });
		await trage(/^Kürzel/, ' Klima ');
		await trage(/^Name/, ' Klima und Umwelt ');
		await fireEvent.click(knopf('Anlegen'));
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Klima', true));
		expect(apiPost).toHaveBeenCalledWith('/api/signaturen', {
			signatur: 'Klima',
			name: 'Klima und Umwelt'
		});
		expect(snackbars.addToast).toHaveBeenCalledWith('Signatur angelegt', 'success');
	});

	// Gibt es das Kürzel schon, nennt der Dialog „Nicht angelegt“ den Grund (M3, Dialogs: „General
	// errors … should appear in a basic dialog when the confirming action fails.“); die Eingabe
	// bleibt stehen, und „Erneut versuchen“ schickt sie noch einmal.
	it('bleibt offen, wenn der Server ablehnt', async () => {
		bestaetigungStore.antworten(null);
		vi.mocked(apiPost).mockResolvedValue(
			antwort({ error: 'Diese Signatur gibt es schon' }, false, 409)
		);
		oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht angelegt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Diese Signatur gibt es schon');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(onfertig).not.toHaveBeenCalled();
		expect(feld(/^Name/).value).toBe('Krimi');

		vi.mocked(apiPost).mockResolvedValue(antwort({}));
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Kri', true));
		expect(apiPost).toHaveBeenCalledTimes(2);
	});

	it('schickt keinen zweiten Auftrag, solange der erste läuft', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(antwort({}))))
		);
		oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		expect(knopf('Anlegen').disabled).toBe(true);
		await fireEvent.submit(/** @type {HTMLFormElement} */ (feld(/^Name/).form));
		expect(apiPost).toHaveBeenCalledTimes(1);
		fertig();
		await waitFor(() => expect(onfertig).toHaveBeenCalledTimes(1));
	});

	// „Abbrechen“ ist nie gesperrt: Was danach ankommt, ändert das Feld am Buch nicht mehr.
	// Ging der Dialog vor der Antwort zu, erfährt das Feld, dass es die Signatur gibt, aber nicht,
	// dass es sie nehmen soll (SignaturWahl, Signaturen).
	it('sagt nach dem Abbrechen, dass der Dialog zu ist', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(antwort({}))))
		);
		const k = oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		await k.rerender({ auftrag: null });
		fertig();
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Signatur angelegt', 'success')
		);
		expect(onfertig).toHaveBeenCalledWith('Kri', false);
	});

	it('beginnt jeden Auftrag mit leeren Feldern', async () => {
		const k = oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await k.rerender({ auftrag: null });
		await k.rerender({ auftrag: { art: 'anlegen', kuerzel: 'Nat' } });
		expect(feld(/^Kürzel/).value).toBe('Nat');
		expect(feld(/^Name/).value).toBe('');
	});
});

describe('SignaturDialog: benennen', () => {
	beforeEach(() => vi.resetAllMocks());

	it('ändert nur den Namen; unverändert bleibt der Knopf gesperrt', async () => {
		vi.mocked(apiPut).mockResolvedValue(antwort({}));
		oeffne({ art: 'benennen', signatur: 'Kri', name: 'Krimi' });
		expect(screen.getByRole('dialog', { name: '„Kri“ umbenennen' })).toBeTruthy();
		expect(screen.queryByLabelText(/^Kürzel/)).toBeNull();
		expect(knopf('Umbenennen').disabled).toBe(true);

		await trage(/^Name/, 'Krimi und Thriller');
		await fireEvent.click(knopf('Umbenennen'));
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Kri', true));
		expect(apiPut).toHaveBeenCalledWith('/api/signaturen', {
			signatur: 'Kri',
			name: 'Krimi und Thriller'
		});
	});

	// Nach „Abbrechen“ ist der Auftrag leer; die Meldung nennt trotzdem, was geschah.
	it('meldet „Name gespeichert“ auch, wenn der Dialog vor der Antwort zuging', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPut).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter(antwort({}))))
		);
		const k = oeffne({ art: 'benennen', signatur: 'Kri', name: 'Krimi' });
		await trage(/^Name/, 'Krimi und Thriller');
		await fireEvent.click(knopf('Umbenennen'));
		await k.rerender({ auftrag: null });
		fertig();
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Kri', false));
		expect(snackbars.addToast).toHaveBeenCalledWith('Name gespeichert', 'success');
	});

	it('sagt „benennen“, wo noch kein Name steht', () => {
		oeffne({ art: 'benennen', signatur: 'Kri', name: '' });
		expect(screen.getByRole('dialog', { name: '„Kri“ benennen' })).toBeTruthy();
		expect(knopf('Benennen').disabled).toBe(true);
	});
});
