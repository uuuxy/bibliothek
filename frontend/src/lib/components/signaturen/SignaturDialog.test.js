import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiPost: vi.fn(),
	apiPut: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiPost, apiPut } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import SignaturDialog from './SignaturDialog.svelte';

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
		const druecke = (/** @type {string} */ key, /** @type {number} */ zeit) => {
			const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
			Object.defineProperty(e, 'timeStamp', { value: zeit });
			name.dispatchEvent(e);
			return e;
		};
		for (const [i, key] of [...'B-00123'].entries()) {
			druecke(key, 1000 + i * 5);
			await fireEvent.input(name, { target: { value: name.value + key } });
		}
		expect(druecke('Enter', 1040).defaultPrevented).toBe(true);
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
		vi.mocked(apiPost).mockResolvedValue({});
		oeffne({ art: 'anlegen' });
		await trage(/^Kürzel/, ' Klima ');
		await trage(/^Name/, ' Klima und Umwelt ');
		await fireEvent.click(knopf('Anlegen'));
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Klima'));
		expect(apiPost).toHaveBeenCalledWith('/api/signaturen', {
			signatur: 'Klima',
			name: 'Klima und Umwelt'
		});
		expect(snackbars.addToast).toHaveBeenCalledWith('Signatur angelegt', 'success');
	});

	// Gibt es das Kürzel schon, nennt die Meldung von apiFetch den Grund; die Eingabe bleibt stehen.
	it('bleibt offen, wenn der Server ablehnt', async () => {
		vi.mocked(apiPost).mockRejectedValue(
			Object.assign(new Error('Diese Signatur gibt es schon'), { handled: true })
		);
		oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		await waitFor(() => expect(knopf('Anlegen').disabled).toBe(false));
		expect(onfertig).not.toHaveBeenCalled();
		expect(feld(/^Name/).value).toBe('Krimi');
	});

	it('schickt keinen zweiten Auftrag, solange der erste läuft', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter({})))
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
	it('ändert nach dem Abbrechen nichts mehr am Feld', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			() => new Promise((weiter) => (fertig = () => weiter({})))
		);
		const k = oeffne({ art: 'anlegen', kuerzel: 'Kri' });
		await trage(/^Name/, 'Krimi');
		await fireEvent.click(knopf('Anlegen'));
		await k.rerender({ auftrag: null });
		fertig();
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Signatur angelegt', 'success')
		);
		expect(onfertig).not.toHaveBeenCalled();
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
		vi.mocked(apiPut).mockResolvedValue({});
		oeffne({ art: 'benennen', signatur: 'Kri', name: 'Krimi' });
		expect(screen.getByRole('dialog', { name: '„Kri“ umbenennen' })).toBeTruthy();
		expect(screen.queryByLabelText(/^Kürzel/)).toBeNull();
		expect(knopf('Umbenennen').disabled).toBe(true);

		await trage(/^Name/, 'Krimi und Thriller');
		await fireEvent.click(knopf('Umbenennen'));
		await waitFor(() => expect(onfertig).toHaveBeenCalledWith('Kri'));
		expect(apiPut).toHaveBeenCalledWith('/api/signaturen', {
			signatur: 'Kri',
			name: 'Krimi und Thriller'
		});
	});

	it('sagt „benennen“, wo noch kein Name steht', () => {
		oeffne({ art: 'benennen', signatur: 'Kri', name: '' });
		expect(screen.getByRole('dialog', { name: '„Kri“ benennen' })).toBeTruthy();
		expect(knopf('Benennen').disabled).toBe(true);
	});
});
