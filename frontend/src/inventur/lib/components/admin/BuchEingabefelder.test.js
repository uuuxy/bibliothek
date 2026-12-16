import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

// „Andere Auflagen" steht in derselben Gruppe und bringt seine Importe mit.
vi.mock('../../../../lib/apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiPut: vi.fn(),
	apiClient: { post: vi.fn() },
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => `Fehler ${res.status}`)
}));
vi.mock('$lib/store.svelte.js', () => ({ melde: vi.fn() }));

import { apiFetch } from '../../../../lib/apiFetch.js';
import BuchEingabefelder from './BuchEingabefelder.svelte';
import { erzeugeDnbSchlagwortVorschlag } from '../../../../lib/utils/dnbSchlagwortVorschlag.svelte.js';
import { leeresBuchFormular } from './buchFormularRegeln.js';
import { erzeugeIsbnAbfrage } from './isbnAbfrage.svelte.js';

const DNB = '/api/schlagworte/dnb-vorschlag?isbn=9783751200530';

// Der Schlagwort-Vorschlag der DNB im Buchformular (entschieden am 30.09.2026): Holt die ISBN
// Titel und Autor, kommen die Schlagworte der DNB von selbst dazu — ein neuer Titel entsteht
// so nicht mehr ohne Vorschlag. Ein Titel, den es schon gibt, bekommt den Vorschlag von selbst,
// solange er kein Schlagwort trägt; trägt er welche, fragt erst der Knopf, und angeboten wird nur,
// was er noch nicht trägt.
beforeEach(() => {
	vi.clearAllMocks();
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const u = String(url);
		if (u.startsWith('/api/lookup/')) {
			return /** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => ({ title: 'Dunkelnacht', author: 'Boie, Kirsten' })
			});
		}
		if (u === DNB) {
			return /** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => ({
					dnb_satz: true,
					schlagwort_vorschlaege: ['Freundschaft', 'Krieg'],
					schlagwort_vorschlaege_neu: ['Schulstress']
				})
			});
		}
		return /** @type {any} */ ({ ok: true, status: 200, json: async () => [] });
	});
});

/** @param {any} felder — über dem leeren Formular der Seite (leeresBuchFormular) */
function maske(felder) {
	const formular = { ...leeresBuchFormular(), ...felder };
	const dnbVorschlag = erzeugeDnbSchlagwortVorschlag();
	const abfrage = erzeugeIsbnAbfrage(
		() => formular,
		() => dnbVorschlag
	);
	return render(BuchEingabefelder, { formular, dnbVorschlag, abfrage });
}
const dnbGefragt = () => vi.mocked(apiFetch).mock.calls.some(([url]) => url === DNB);

describe('BuchEingabefelder: Schlagworte aus der DNB', () => {
	it('bringt sie nach der ISBN-Abfrage eines neuen Titels von selbst', async () => {
		const screen = maske({ isbn: '978-3-7512-0053-0', title: '', schlagworte: [] });
		expect(dnbGefragt(), 'erst die Abfrage, nicht schon das Öffnen').toBe(false);

		await fireEvent.click(
			screen.getByRole('button', { name: 'Daten aus dem Internet aktualisieren' })
		);

		const liste = await vi.waitFor(() =>
			screen.getByRole('group', { name: 'Vorschläge aus der DNB' })
		);
		expect(liste.textContent).toContain('Freundschaft');
		expect(
			screen.getByRole('group', { name: 'Neue Schlagworte aus der DNB' }).textContent
		).toContain('Schulstress');
		expect(screen.queryByRole('button', { name: 'Vorschläge aus der DNB holen' })).toBeNull();
	});

	it('bringt sie bei einem vorhandenen Titel ohne Schlagworte von selbst, ohne Knopf', async () => {
		const screen = maske({
			id: 't-2',
			isbn: '978-3-7512-0053-0',
			title: 'Dunkelnacht',
			schlagworte: []
		});

		const liste = await vi.waitFor(() =>
			screen.getByRole('group', { name: 'Vorschläge aus der DNB' })
		);
		expect(liste.textContent).toContain('Freundschaft');
		expect(vi.mocked(apiFetch).mock.calls.filter(([url]) => url === DNB)).toHaveLength(1);
		expect(screen.queryByRole('button', { name: 'Vorschläge aus der DNB holen' })).toBeNull();
	});

	it('fragt bei einem vorhandenen Titel mit Schlagworten erst auf Knopfdruck und nur nach dem, was fehlt', async () => {
		const screen = maske({
			id: 't-1',
			isbn: '978-3-7512-0053-0',
			title: 'Dunkelnacht',
			schlagworte: ['Krieg']
		});
		expect(screen.queryByRole('group', { name: 'Vorschläge aus der DNB' })).toBeNull();
		expect(dnbGefragt()).toBe(false);

		await fireEvent.click(screen.getByRole('button', { name: 'Vorschläge aus der DNB holen' }));

		const liste = await vi.waitFor(() =>
			screen.getByRole('group', { name: 'Vorschläge aus der DNB' })
		);
		expect(liste.textContent).toContain('Freundschaft');
		expect(liste.textContent, 'trägt der Titel schon').not.toContain('Krieg');
	});
});

// Der Import aus der bisherigen Bibliothekssoftware bringt Medientypen wie „Hörbuch". Der vorhandene Wert steht deshalb in der
// Liste, sonst sähe er aus wie nicht gesetzt; ein bekannter Wert steht darin nur einmal.
describe('BuchEingabefelder: Medientyp', () => {
	/** @param {string} medientyp */
	async function optionen(medientyp) {
		const screen = maske({ medientyp });
		await fireEvent.click(screen.getByLabelText('Medientyp'));
		return screen.getAllByRole('option').map((o) => o.textContent?.trim());
	}

	it('nimmt einen fremden Wert in die Liste auf', async () => {
		expect(await optionen('Hörbuch')).toContain('Hörbuch');
	});

	it('bietet Spiel und Zeitschrift an, so geschrieben wie im Import aus der bisherigen Bibliothekssoftware', async () => {
		expect(await optionen('')).toEqual(['Buch', 'CD', 'DVD', 'Spiel', 'Zeitschrift']);
	});

	it('nennt einen bekannten Wert nur einmal', async () => {
		const liste = await optionen('Buch');
		expect(liste.filter((o) => o === 'Buch')).toHaveLength(1);
	});

	it('bietet ohne Wert keine leere Zeile an', async () => {
		expect(await optionen('')).not.toContain('');
	});
});
