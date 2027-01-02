import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../../../lib/apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../../lib/stores/bestaetigung.svelte.js', () => ({ bestaetigen: vi.fn() }));
vi.mock('$lib/store.svelte.js', () => ({ appState: { bookToEdit: null }, melde: vi.fn() }));

import { apiFetch } from '../../../../lib/apiFetch.js';
import { snackbars } from '../../../../lib/stores/snackbars.svelte.js';
import { tippe } from '../../../../lib/utils/scanTippen.js';
import BuchFormular from './BuchFormular.svelte';
import { leeresBuchFormular } from './buchFormularRegeln.js';

const ISBN = '9783060130764';

/** @param {number} status @param {any} koerper */
const antwort = (status, koerper) =>
	/** @type {any} */ ({ ok: status < 400, status, json: async () => koerper });

/** @param {any} formular @param {Record<string, any>} [weitere] */
function maske(formular, weitere = {}) {
	const onSave = vi.fn();
	const screen = render(BuchFormular, {
		formular,
		onClose: () => {},
		onSave,
		onCoverUpload: () => {},
		onCoverNeuHolen: () => {},
		onAssignClass: () => {},
		...weitere
	});
	return { screen, onSave };
}
const kurz = () => new Promise((r) => setTimeout(r, 20));

beforeEach(() => {
	vi.clearAllMocks();
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const u = String(url);
		if (u.startsWith('/api/books/vorhanden')) return antwort(200, { vorhanden: null });
		if (u.startsWith('/api/lookup/')) return antwort(404, {});
		return antwort(200, []);
	});
});

// Die Felder hängen ihr onkeydown über Svelte an die Wurzel der Seite. Die Aktion der Maske
// muss deren preventDefault sehen, sonst speicherte das Enter der ISBN-Abfrage mit.
describe('BuchFormular: Enter speichert', () => {
	it('aus dem Titel wie der Klick auf „Speichern"', async () => {
		const formular = $state({ ...leeresBuchFormular(), title: 'Krabat', signatur: 'Pre' });
		const { screen, onSave } = maske(formular);
		await fireEvent.keyDown(screen.getByLabelText('Titel*'), { key: 'Enter' });
		await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
	});

	it('im ISBN-Feld fragt Enter ab und speichert nicht, auch im leeren Feld', async () => {
		const formular = $state({
			...leeresBuchFormular(),
			title: 'Krabat',
			signatur: 'Pre',
			isbn: ISBN
		});
		const { screen, onSave } = maske(formular);
		const isbn = screen.getByLabelText('ISBN');
		await fireEvent.keyDown(isbn, { key: 'Enter' });
		await kurz();
		expect(vi.mocked(apiFetch).mock.calls.some(([u]) => String(u).includes(ISBN))).toBe(true);

		formular.isbn = '';
		await fireEvent.keyDown(isbn, { key: 'Enter' });
		await kurz();
		expect(onSave).not.toHaveBeenCalled();
	});

	it('im Feld der Schlagworte übernimmt Enter das Wort und speichert nicht', async () => {
		const formular = $state({ ...leeresBuchFormular(), title: 'Krabat', signatur: 'Pre' });
		const { screen, onSave } = maske(formular);
		const schlagworte = screen.getByLabelText('Schlagworte');
		await fireEvent.input(schlagworte, { target: { value: 'Sorben' } });
		await fireEvent.keyDown(schlagworte, { key: 'Enter' });
		await kurz();
		expect(formular.schlagworte).toEqual(['Sorben']);
		expect(onSave).not.toHaveBeenCalled();
	});
});

// Gescannt wird in der Buchmaske die ISBN. In jedem anderen Feld hing die Nummer danach am Text, im Titel
// stand „KrabatB-00123“, und auf „Speichern“ drückte das Enter den Knopf.
describe('BuchFormular: Scan', () => {
	const krabat = () => ({ ...leeresBuchFormular(), title: 'Krabat', signatur: 'Pre', isbn: ISBN });
	const meldungen = () => snackbars.toasts.map((t) => t.message);
	const INS_ISBN_FELD = 'Der Scan zählt nicht: Erst in das Feld „ISBN“ klicken, dann scannen';
	beforeEach(() => void (snackbars.toasts = []));

	/** Der Scanner tippt in das Element mit dem Fokus. @param {HTMLElement} ziel @param {string} nummer */
	function scanne(ziel, nummer) {
		ziel.focus();
		return tippe(ziel, nummer);
	}

	it('der Titel bleibt, gespeichert wird nichts, und eine Meldung nennt das Feld', async () => {
		const formular = $state(krabat());
		const { screen, onSave } = maske(formular);
		scanne(screen.getByLabelText('Titel*'), 'B-00123');
		await kurz();
		expect(formular.title).toBe('Krabat');
		expect(onSave).not.toHaveBeenCalled();
		expect(meldungen()).toEqual([INS_ISBN_FELD]);
	});

	it('auf „Speichern“ drückt er den Knopf nicht', () => {
		const formular = $state(krabat());
		const { screen } = maske(formular);
		const enter = scanne(screen.getByRole('button', { name: 'Speichern' }), 'B-00123');
		expect(enter.defaultPrevented).toBe(true);
		expect(meldungen()).toEqual([INS_ISBN_FELD]);
	});

	it('im ISBN-Feld ersetzt er die Nummer und fragt nach ihr', async () => {
		const formular = $state(krabat());
		const { screen, onSave } = maske(formular);
		scanne(screen.getByLabelText('ISBN'), '9783161484100');
		await kurz();
		expect(formular.isbn).toBe('9783161484100');
		expect(vi.mocked(apiFetch).mock.calls.some(([u]) => String(u).includes('9783161484100'))).toBe(
			true
		);
		expect(onSave).not.toHaveBeenCalled();
		expect(meldungen()).toEqual([]);
	});

	it('ein Fenster über der Maske regelt seine Scans selbst', async () => {
		const formular = $state({ ...krabat(), id: 't-1' });
		const { screen } = maske(formular, { onZusammengefuehrt: () => {} });
		await fireEvent.click(screen.getByRole('button', { name: /Zusammenführen/ }));
		scanne(screen.getByRole('button', { name: 'Abbrechen' }), 'B-00123');
		expect(meldungen()).toHaveLength(1);
		expect(meldungen()[0]).not.toBe(INS_ISBN_FELD);
	});
});
