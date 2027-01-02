import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';

// Ein Fach oder ein Nummernbereich landet im Druckauftrag wie eine Lieferung aus dem Wareneingang;
// trifft die Wahl nichts, steht das da, und eine Ablehnung des Servers zeigt apiGet selbst.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn()
}));

import { apiGet } from '../../apiFetch.js';
import {
	druckWarteschlange,
	leereDruckwarteschlange
} from '../../stores/druckWarteschlange.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import EtikettFachBereich from './EtikettFachBereich.svelte';

const BIENE = [{ barcode_id: 'B-00012', titel: 'Die Biene', autor: 'Maja' }];
const FAECHER = [
	{ id: '1', bezeichnung: 'Biologie' },
	{ id: '2', bezeichnung: 'Deutsch' }
];

/**
 * Antwortet wie der Server: die Fächer und für jede Auswahl dieselbe Liste.
 * @param {any[]} auswahl
 */
function server(auswahl) {
	vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) =>
		url === '/api/systematics' ? FAECHER : auswahl
	);
}

/** @param {string} name */
async function waehleFach(name) {
	await fireEvent.click(screen.getByRole('combobox', { name: 'Ganzes Fach' }));
	await fireEvent.click(await screen.findByRole('option', { name }));
}

describe('Etiketten für ein ganzes Fach oder einen Nummernbereich', () => {
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		leereDruckwarteschlange();
	});

	it('legt die Exemplare eines Fachs in den Druckauftrag', async () => {
		server(BIENE);
		render(EtikettFachBereich);
		await waehleFach('Biologie');

		await vi.waitFor(() => expect(druckWarteschlange.copies).toEqual(BIENE));
		expect(apiGet).toHaveBeenCalledWith('/api/exemplare/etiketten-auswahl?fach=Biologie');
	});

	it('übernimmt einen Bereich erst mit beiden Nummern; Enter springt weiter wie beim Scannen', async () => {
		server(BIENE);
		render(EtikettFachBereich);
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Übernehmen' })
		);
		const von = screen.getByRole('textbox', { name: 'Erste Nummer' });
		const bis = screen.getByRole('textbox', { name: 'Letzte Nummer' });

		await fireEvent.input(von, { target: { value: ' B-00100 ' } });
		expect(knopf.disabled, 'ohne letzte Nummer ist der Bereich offen').toBe(true);
		await fireEvent.keyDown(von, { key: 'Enter' });
		expect(document.activeElement).toBe(bis);
		await fireEvent.input(bis, { target: { value: 'B 00150' } });
		await fireEvent.keyDown(bis, { key: 'Enter' });

		await vi.waitFor(() => expect(druckWarteschlange.copies).toEqual(BIENE));
		expect(apiGet).toHaveBeenCalledWith(
			'/api/exemplare/etiketten-auswahl?von=B-00100&bis=B%2000150'
		);
	});

	it('gleicht einen Scan mit US-Tastenbelegung an wie jedes Scanfeld', async () => {
		server(BIENE);
		render(EtikettFachBereich);
		const von = screen.getByRole('textbox', { name: 'Erste Nummer' });
		const bis = screen.getByRole('textbox', { name: 'Letzte Nummer' });
		await fireEvent.input(von, { target: { value: 'Bß00100' } });
		await fireEvent.input(bis, { target: { value: 'bß00150' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Übernehmen' }));

		await vi.waitFor(() => expect(druckWarteschlange.copies).toEqual(BIENE));
		expect(apiGet).toHaveBeenCalledWith('/api/exemplare/etiketten-auswahl?von=B-00100&bis=B-00150');
	});

	// Nach einem Bereich steht der Fokus in „Letzte Nummer“. Wer dort für den nächsten weiterscannt, hatte
	// „B-98002B-98003“ im Feld, und der Server lehnte sie ab.
	it.each(['Erste Nummer', 'Letzte Nummer'])('%s: der nächste Scan ersetzt den vorigen', (name) => {
		server(BIENE);
		render(EtikettFachBereich);
		const feld = /** @type {HTMLInputElement} */ (screen.getByRole('textbox', { name }));
		tippe(feld, 'B-98002');
		tippe(feld, 'B-98003');
		expect(feld.value).toBe('B-98003');
	});

	it('sagt, wenn nichts zutrifft, und lässt den Druckauftrag leer', async () => {
		server([]);
		render(EtikettFachBereich);
		await waehleFach('Deutsch');

		expect(await screen.findByText('Keine Exemplare im Fach „Deutsch“')).toBeTruthy();
		expect(druckWarteschlange.copies).toBeNull();
	});

	it('lässt nach einer Ablehnung des Servers den Druckauftrag leer und den Knopf frei', async () => {
		vi.mocked(apiGet).mockImplementation(async (/** @type {string} */ url) => {
			if (url === '/api/systematics') return FAECHER;
			throw Object.assign(new Error('„Biene“ ist keine Exemplarnummer'), { handled: true });
		});
		render(EtikettFachBereich);
		await fireEvent.input(screen.getByRole('textbox', { name: 'Erste Nummer' }), {
			target: { value: 'Biene' }
		});
		await fireEvent.input(screen.getByRole('textbox', { name: 'Letzte Nummer' }), {
			target: { value: 'B-00100' }
		});
		const knopf = /** @type {HTMLButtonElement} */ (
			screen.getByRole('button', { name: 'Übernehmen' })
		);
		await fireEvent.click(knopf);

		await vi.waitFor(() => expect(knopf.disabled).toBe(false));
		expect(apiGet).toHaveBeenCalledTimes(2);
		expect(druckWarteschlange.copies).toBeNull();
		expect(screen.queryByRole('status'), 'kein Hinweis neben der Meldung des Servers').toBeNull();
	});
});
