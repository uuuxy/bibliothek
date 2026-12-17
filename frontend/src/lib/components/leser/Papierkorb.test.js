import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within } from '@testing-library/svelte';
import Papierkorb from './Papierkorb.svelte';
import { apiFetch } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({
	snackbars: { addToast: vi.fn() }
}));

/**
 * Der Papierkorb, Rasterdurchgang 06.09.2026 (Frage 5, stille Fehler; Frage 10, Rückweg).
 *
 * Drei Zusicherungen, die vorher keine waren:
 *  1. An einer anonymisierten Zeile steht KEIN Wiederherstellen-Knopf. Der Server
 *     antwortet dort mit 409; ein Knopf, der nur scheitern kann, ist eine Falle.
 *  2. Ein gescheiterter Abruf zeigt den Fehler — nicht „Der Papierkorb ist leer".
 *     Diese Zeile war eine falsche Auskunft über gelöschte Schülerdaten.
 *  3. Ein abgelehntes Wiederherstellen sagt, warum. Vorher passierte NICHTS.
 */

const NORMAL = {
	id: 's-1',
	barcode_id: 'B-1',
	vorname: 'Anna',
	nachname: 'Muster',
	klasse: '07H1',
	deleted_at: '2026-09-01T10:00:00Z',
	anonymized_at: null
};

const ANONYM = {
	id: 's-2',
	barcode_id: 'ANON-s-2',
	vorname: 'a1b2c3d4',
	nachname: 'Anonym',
	klasse: '',
	deleted_at: '2026-01-05T10:00:00Z',
	anonymized_at: '2026-07-04T02:00:00Z'
};

/** @param {any} body @param {{ok?: boolean, status?: number, grenze?: number}} opts */
function antwort(body, opts = {}) {
	const ok = opts.ok ?? true;
	return {
		ok,
		status: opts.status ?? (ok ? 200 : 409),
		headers: new Headers(opts.grenze ? { 'X-Grenze': String(opts.grenze) } : {}),
		json: async () => body,
		text: async () => (typeof body === 'string' ? body : JSON.stringify(body))
	};
}

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(snackbars.addToast).mockReset();
});

describe('Papierkorb', () => {
	it('bietet Wiederherstellen nur an, wo es gehen kann', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([NORMAL, ANONYM])));
		render(Papierkorb, { props: {} });

		await waitFor(() => expect(screen.getAllByRole('row')).toHaveLength(3)); // Kopf + 2

		// Genau EIN Knopf für zwei Zeilen — der der wiederherstellbaren.
		const knoepfe = screen.getAllByRole('button', { name: 'Wiederherstellen' });
		expect(knoepfe).toHaveLength(1);

		// Und die andere Zeile sagt, warum sie keinen hat, dem Screenreader im ganzen Satz.
		expect(screen.getByText('anonymisiert (DSGVO)')).toBeTruthy();
		expect(screen.getByText(/^anonymisiert \(DSGVO\)\. Der nächtliche DSGVO-Lauf/)).toBeTruthy();
	});

	// Der Server zeigt die jüngsten Löschungen bis zu seiner Grenze. Ohne den Satz sähe eine
	// gekappte Liste aus wie der ganze Papierkorb.
	it('sagt, dass der Papierkorb gekappt ist', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (antwort([NORMAL, ANONYM], { grenze: 2 }))
		);
		render(Papierkorb, { props: {} });
		expect(
			await screen.findByText(
				/^Die 2 zuletzt gelöschten Leser\. Ältere Löschungen sind hier nicht sichtbar\.$/
			)
		).toBeTruthy();
	});

	// Der Reiter heißt schon „Papierkorb“: Die Überschrift gliedert nur, sichtbar stünde sie doppelt.
	it('nennt den Reiter nicht ein zweites Mal sichtbar', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([NORMAL])));
		render(Papierkorb, { props: {} });
		const kopf = screen.getByRole('heading', { name: 'Papierkorb' });
		expect(kopf.tagName).toBe('H2');
		expect(kopf.className).toContain('sr-only');
		expect(document.querySelector('.border-l-error')).toBeNull();
	});

	it('schweigt ohne Grenze (Gegenprobe)', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([NORMAL, ANONYM])));
		render(Papierkorb, { props: {} });
		await waitFor(() => expect(screen.getAllByRole('row')).toHaveLength(3));
		expect(screen.queryByText(/zuletzt gelöschten Leser/)).toBeNull();
	});

	it('nennt einen Ladefehler einen Ladefehler, nicht einen leeren Papierkorb', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (
				antwort({ error: 'Datenbank nicht erreichbar' }, { ok: false, status: 500 })
			)
		);
		render(Papierkorb, { props: {} });

		await waitFor(() => expect(screen.getByText('Datenbank nicht erreichbar')).toBeTruthy());
		expect(screen.queryByText('Der Papierkorb ist leer')).toBeNull();
	});

	it('meldet ein abgelehntes Wiederherstellen, statt es zu verschlucken', async () => {
		vi.mocked(apiFetch).mockImplementation(async (_url, opts) => {
			if (opts?.method === 'POST') {
				return /** @type {any} */ (
					antwort({ error: 'dieser Datensatz ist bereits anonymisiert (DSGVO)' }, { ok: false })
				);
			}
			return /** @type {any} */ (antwort([NORMAL]));
		});
		render(Papierkorb, { props: {} });

		const knopf = await screen.findByRole('button', { name: 'Wiederherstellen' });
		knopf.click();

		await waitFor(() =>
			expect(vi.mocked(snackbars.addToast)).toHaveBeenCalledWith(
				'dieser Datensatz ist bereits anonymisiert (DSGVO)',
				'error'
			)
		);
	});

	// M3 Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“ Die Rückfrage bleibt stehen.
	it('nennt ein gescheitertes endgültiges Löschen im Dialog „Nicht gelöscht“', async () => {
		bestaetigungStore.antworten(null);
		vi.mocked(apiFetch).mockImplementation(async (_url, opts) =>
			opts?.method === 'DELETE'
				? /** @type {any} */ (antwort({ error: 'Endgültiges Löschen blockiert' }, { ok: false }))
				: /** @type {any} */ (antwort([NORMAL]))
		);
		render(Papierkorb, { props: { darfEndgueltigLoeschen: true } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Endgültig löschen' }));
		const frage = screen.getByRole('dialog', { name: 'Endgültig löschen?' });
		await fireEvent.click(within(frage).getByRole('button', { name: 'Endgültig löschen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gelöscht'));
		expect(bestaetigungStore.anfrage?.text).toBe('Endgültiges Löschen blockiert');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(screen.getByRole('dialog', { name: 'Endgültig löschen?' })).toBeTruthy();
		expect(snackbars.addToast).not.toHaveBeenCalledWith('Endgültiges Löschen blockiert', 'error');
		bestaetigungStore.antworten(null);
	});

	// Ein Doppelklick schickte zwei Anfragen; die zweite meldete „Schüler nicht im Papierkorb
	// gefunden", obwohl die erste den Leser zurückgeholt hatte.
	it('schickt bei einem zweiten Klick vor der Antwort keine zweite Anfrage', async () => {
		/** @type {(antwort: any) => void} */
		let liefere = () => {};
		vi.mocked(apiFetch).mockImplementation(async (_url, opts) => {
			if (opts?.method === 'POST') return new Promise((fertig) => (liefere = fertig));
			return /** @type {any} */ (antwort([NORMAL]));
		});
		render(Papierkorb, { props: {} });

		const knopf = /** @type {HTMLButtonElement} */ (
			await screen.findByRole('button', { name: 'Wiederherstellen' })
		);
		await fireEvent.click(knopf);
		await fireEvent.click(knopf);

		const posts = () => vi.mocked(apiFetch).mock.calls.filter(([, o]) => o?.method === 'POST');
		expect(posts()).toHaveLength(1);
		expect(knopf.disabled).toBe(true);

		liefere(antwort({ error: 'Datenbank nicht erreichbar' }, { ok: false, status: 503 }));
		await waitFor(() =>
			expect(
				/** @type {HTMLButtonElement} */ (screen.getByRole('button', { name: 'Wiederherstellen' }))
					.disabled
			).toBe(false)
		);
	});
});

// Die Liste bleibt beim Nachladen stehen, sonst begänne die Seite nach jedem Wiederherstellen wieder
// oben. Wer gleich den nächsten zurückholt, hat dann zwei Abrufe nebeneinander.
describe('Papierkorb: zwei Abrufe zugleich', () => {
	it('bringt die ältere Antwort einen wiederhergestellten Leser nicht zurück', async () => {
		const zweite = { ...NORMAL, id: 's-3', barcode_id: 'B-3', vorname: 'Ole' };
		/** @type {((liste: any[]) => void)[]} */
		const abrufe = [];
		vi.mocked(apiFetch).mockImplementation(async (_url, opts) =>
			opts?.method === 'POST'
				? /** @type {any} */ (antwort({}))
				: new Promise((fertig) =>
						abrufe.push((liste) => fertig(/** @type {any} */ (antwort(liste))))
					)
		);
		render(Papierkorb, { props: {} });
		await waitFor(() => expect(abrufe).toHaveLength(1));
		abrufe[0]([NORMAL, zweite]);

		const knoepfe = await screen.findAllByRole('button', { name: 'Wiederherstellen' });
		await fireEvent.click(knoepfe[0]);
		await waitFor(() => expect(abrufe).toHaveLength(2));
		expect(screen.getAllByRole('button', { name: 'Wiederherstellen' })).toEqual(knoepfe);
		await fireEvent.click(knoepfe[1]);
		await waitFor(() => expect(abrufe).toHaveLength(3));

		abrufe[2]([]);
		expect(await screen.findByText('Der Papierkorb ist leer')).toBeTruthy();
		abrufe[1]([zweite]);
		await new Promise((r) => setTimeout(r));
		expect(screen.queryByText(/Ole/)).toBeNull();
	});
});

// Wie in der Leserdatei: Ein gelöschter Kollege stand als „Klasse unbekannt“ und ohne Ausweiszeile da.
describe('Papierkorb: Kollegium', () => {
	it('nennt beim Kollegen die Art statt einer Klasse und „ohne Ausweis“', async () => {
		const kollege = { ...NORMAL, id: 'k-1', art: 'lehrkraft', klasse: '', barcode_id: '' };
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([kollege, NORMAL])));
		render(Papierkorb, { props: {} });

		await waitFor(() => expect(screen.getAllByRole('row')).toHaveLength(3));
		expect(screen.getByText('Lehrkraft')).toBeTruthy();
		expect(screen.getByText('ohne Ausweis')).toBeTruthy();
		expect(screen.getByText('Kl. 07H1')).toBeTruthy();
		expect(screen.queryByText('Klasse unbekannt')).toBeNull();
	});
});

// Der Server schickt die jüngsten Löschungen zuerst, das sagt der Pfeil an „Gelöscht am“. Ein
// anderer Kopf ordnet im Browser; in der Spalte „Klasse“ steht beim Kollegium die Art.
describe('Papierkorb: Sortieren', () => {
	it('ordnet nach Löschdatum, Name und Klasse', async () => {
		const LEHRKRAFT = {
			...NORMAL,
			id: 's-3',
			vorname: 'Lea',
			nachname: 'Adam',
			art: 'lehrkraft',
			klasse: '',
			deleted_at: '2026-08-01T10:00:00Z'
		};
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ (antwort([ANONYM, NORMAL, LEHRKRAFT]))
		);
		render(Papierkorb);
		await screen.findByText(/Muster/);
		const reihe = () =>
			screen
				.getAllByRole('row')
				.slice(1)
				.map((z) => ['Muster', 'Adam', 'Anonym'].find((n) => z.textContent?.includes(n)));
		/** @param {string} name */
		const klicke = (name) => fireEvent.click(screen.getByRole('button', { name }));

		expect(reihe()).toEqual(['Muster', 'Adam', 'Anonym']);
		expect(
			screen.getByRole('columnheader', { name: /Gelöscht am/ }).getAttribute('aria-sort')
		).toBe('descending');
		await klicke('Nach Name sortieren');
		expect(reihe()).toEqual(['Adam', 'Anonym', 'Muster']);
		await klicke('Nach Klasse sortieren');
		expect(reihe()).toEqual(['Anonym', 'Muster', 'Adam']);
		await klicke('Nach Gelöscht am sortieren');
		expect(reihe()).toEqual(['Anonym', 'Adam', 'Muster']);
	});
});
