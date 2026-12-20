import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiClient } from '../apiFetch.js';
import { erzeugeOmniboxStore } from './omnibox.svelte.js';

/**
 * Eine Trefferliste mit genau einem Leser.
 * @param {any} leser
 * @returns {Response}
 */
function trefferliste(leser) {
	return /** @type {any} */ ({
		ok: true,
		json: async () => ({ students: [leser], books: [] })
	});
}

/** Antwort von POST /api/action auf einen geladenen Leser. @param {any} leser */
function geladen(leser) {
	return /** @type {any} */ ({
		ok: true,
		json: async () => ({ type: 'student', student: leser })
	});
}

// Die Auswahl eines Treffers an der Theke muss den LESER laden — auch einen Kollegen
// ohne Ausweisnummer.
//
// Bis zum 16.09.2026 schrieb waehleTreffer die Ausweisnummer in die Scanleiste und
// schickte sie los. Bei einem Kollegen aus der Selbstanmeldung ist die leer: fuehreAktionAus
// bricht bei leerer Eingabe ab, und der Klick tat sichtbar gar nichts — kein Profil,
// keine Meldung. Seitdem geht die ID hinaus, die jeder Treffer hat.
describe('Omnibox: Auswahl aus der Trefferliste', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiClient.post).mockReset();
	});
	afterEach(() => vi.useRealTimers());

	/** @param {any} leser */
	async function waehleErstenTreffer(leser) {
		const store = erzeugeOmniboxStore();
		vi.mocked(apiFetch).mockImplementation(async () => trefferliste(leser));
		vi.mocked(apiClient.post).mockImplementation(async () => geladen(leser));

		store.eingabe = 'Wendlandt';
		store.suche.verarbeiteEingabe();
		await vi.advanceTimersByTimeAsync(300);
		expect(store.suche.trefferlisteOffen, 'die Trefferliste ist gar nicht aufgegangen').toBe(true);

		store.suche.waehleTreffer(0, null);
		await vi.advanceTimersByTimeAsync(0);
		return store;
	}

	it('lädt einen Kollegen ohne Ausweisnummer über seine ID', async () => {
		const store = await waehleErstenTreffer({
			id: 'l1',
			vorname: 'Hendrik',
			nachname: 'Wendlandt',
			art: 'liv',
			barcode_id: ''
		});

		expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(1);
		const [pfad, koerper] = vi.mocked(apiClient.post).mock.calls[0];
		expect(pfad).toBe('/api/action');
		expect(
			/** @type {any} */ (koerper).query,
			'ohne Ausweisnummer ging eine leere Eingabe hinaus — der Klick tat nichts'
		).toBe('leser:l1');
		expect(/** @type {any} */ (store.aktiverLeser)?.id).toBe('l1');
	});

	it('lädt auch einen Schüler über seine ID, nicht über die Ausweisnummer', async () => {
		await waehleErstenTreffer({
			id: 's1',
			vorname: 'Lena',
			nachname: 'Hoffmann',
			art: 'schueler',
			barcode_id: 'S-00012'
		});

		const [, koerper] = vi.mocked(apiClient.post).mock.calls[0];
		expect(/** @type {any} */ (koerper).query).toBe('leser:s1');
	});
});

// Enter ohne Markierung: Der Server kennt den Namen nicht als Nummer, und seine Titelsuche kennt nur
// Bücher. Zeigt die Liste genau einen Leser, ist er gemeint; neben einem Buch rät Enter nicht.
describe('Omnibox: Enter ohne Markierung', () => {
	const leser = {
		id: 's1',
		vorname: 'Lena',
		nachname: 'Hoffmann',
		art: 'schueler',
		barcode_id: 'S-1'
	};

	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiClient.post).mockReset();
	});
	afterEach(() => vi.useRealTimers());

	/** @param {any[]} buecher */
	async function druecke(buecher) {
		const store = erzeugeOmniboxStore();
		vi.mocked(apiFetch).mockImplementation(
			async () =>
				/** @type {any} */ ({ ok: true, json: async () => ({ students: [leser], books: buecher }) })
		);
		vi.mocked(apiClient.post).mockImplementation(async (_pfad, rumpf) =>
			/** @type {any} */ (rumpf).query === 'leser:s1'
				? geladen(leser)
				: /** @type {any} */ ({ ok: true, json: async () => ({ type: 'search_results' }) })
		);
		store.eingabe = 'Hoffmann';
		store.suche.verarbeiteEingabe();
		await vi.advanceTimersByTimeAsync(300);
		await store.fuehreAktionAus(new Event('submit'));
		return vi.mocked(apiClient.post).mock.calls.map((c) => /** @type {any} */ (c[1]).query);
	}

	it('nimmt den einen Leser, wenn die Liste nur ihn zeigt', async () => {
		expect(await druecke([])).toEqual(['Hoffmann', 'leser:s1']);
	});

	it('rät nicht, wenn daneben ein Buch steht', async () => {
		expect(await druecke([{ id: 'b1', titel: 'Hoffmanns Erzählungen' }])).toEqual(['Hoffmann']);
	});

	// Überholt eine neuere Suche die von Enter, bleibt ihre Liste stehen, und die gehört zu einem
	// anderen Text: zu „Schmit“, während im Feld wieder „Schmi“ steht.
	it('öffnet niemanden aus der Liste eines anderen Textes', async () => {
		const tim = {
			id: 't1',
			vorname: 'Tim',
			nachname: 'Schmit',
			art: 'schueler',
			barcode_id: 'S-2'
		};
		const store = erzeugeOmniboxStore();
		/** @type {(antwort: any) => void} */
		let gibErste = () => {};
		vi.mocked(apiFetch)
			.mockImplementationOnce(() => new Promise((ja) => (gibErste = ja)))
			.mockImplementation(
				async () =>
					/** @type {any} */ ({ ok: true, json: async () => ({ students: [tim], books: [] }) })
			);
		vi.mocked(apiClient.post).mockImplementation(async (_pfad, rumpf) =>
			/** @type {any} */ (rumpf).query === 'leser:t1'
				? geladen(tim)
				: /** @type {any} */ ({ ok: true, json: async () => ({ type: 'search_results' }) })
		);

		store.eingabe = 'Schmi';
		const enter = store.fuehreAktionAus(new Event('submit'));
		await vi.advanceTimersByTimeAsync(0);
		store.eingabe = 'Schmit';
		store.suche.verarbeiteEingabe();
		await vi.advanceTimersByTimeAsync(300);
		store.eingabe = 'Schmi';
		gibErste({ ok: true, json: async () => ({ students: [leser, tim], books: [] }) });
		await enter;

		const anfragen = vi
			.mocked(apiClient.post)
			.mock.calls.map((c) => /** @type {any} */ (c[1]).query);
		expect(anfragen, 'Enter auf „Schmi“ öffnete Tim aus der Liste zu „Schmit“').toEqual(['Schmi']);
	});
});

// Den markierten Treffer nimmt die Taste (actions/tastaturNavigation.js). Öffnet die Buchakte den
// Ausleiher an der Theke, während dort noch eine Liste mit einer Markierung steht, gilt der Ausleiher.
describe('Omnibox: ein Leser aus einem anderen Bildschirm', () => {
	const leser = {
		id: 's1',
		vorname: 'Lena',
		nachname: 'Hoffmann',
		art: 'schueler',
		barcode_id: 'S-1'
	};

	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiClient.post).mockReset();
	});
	afterEach(() => vi.useRealTimers());

	it('geht vor dem markierten Treffer der alten Liste', async () => {
		const store = erzeugeOmniboxStore();
		vi.mocked(apiFetch).mockImplementation(
			async () =>
				/** @type {any} */ ({
					ok: true,
					json: async () => ({
						students: [leser],
						books: [{ id: 'b1', titel: 'Hoffmanns Erzählungen' }]
					})
				})
		);
		vi.mocked(apiClient.post).mockImplementation(async () => geladen(leser));
		store.eingabe = 'Hoffmann';
		store.suche.verarbeiteEingabe();
		await vi.advanceTimersByTimeAsync(300);
		store.suche.markierterTreffer = 0;

		store.eingabe = 'S-2';
		await store.fuehreAktionAus(null);

		expect(/** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0]?.[1])?.query).toBe('S-2');
		expect(store.suche.trefferlisteOffen).toBe(false);
	});
});

// Enter und der Klick auf einen Treffer leeren das Feld, während zum letzten Buchstaben noch gesucht
// wird. Ginge die Liste mit dieser Antwort wieder auf, nähme das Enter des nächsten Scans den
// Schüler, der allein darin steht, und das Buch wäre nicht gebucht.
describe('Omnibox: das Feld ist geleert, die letzte Suche läuft noch', () => {
	const MIA = { id: 's1', vorname: 'Mia', nachname: 'Muster', art: 'schueler' };
	const TOM = { id: 's2', vorname: 'Tom', nachname: 'Musil', art: 'schueler' };

	beforeEach(() => {
		vi.useFakeTimers();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiClient.post).mockReset();
	});
	afterEach(() => vi.useRealTimers());

	/** @typedef {ReturnType<typeof erzeugeOmniboxStore>} Theke */
	it.each([
		['Enter', (/** @type {Theke} */ t) => t.fuehreAktionAus(null, null)],
		['Klick auf einen Schüler', (/** @type {Theke} */ t) => t.suche.waehleTreffer(0, null)],
		['Klick auf ein Buch', (/** @type {Theke} */ t) => t.suche.waehleTreffer(2, vi.fn())]
	])('%s: der nächste Scan bucht, und die Liste bleibt zu', async (_name, leere) => {
		const theke = erzeugeOmniboxStore();
		/** @type {(antwort: Response) => void} */
		let gib = () => {};
		vi.mocked(apiFetch)
			.mockImplementationOnce(
				async () =>
					/** @type {any} */ ({
						ok: true,
						json: async () => ({ students: [MIA, TOM], books: [{ id: 'b1', titel: 'Muster' }] })
					})
			)
			.mockImplementationOnce(() => new Promise((ja) => (gib = ja)));
		vi.mocked(apiClient.post).mockImplementation(async () => geladen(MIA));
		for (const text of ['Mus', 'Must']) {
			theke.eingabe = text;
			theke.suche.verarbeiteEingabe();
			await vi.advanceTimersByTimeAsync(150);
		}

		leere(theke);
		gib(trefferliste(MIA));
		await vi.advanceTimersByTimeAsync(0);
		const offen = theke.suche.trefferlisteOffen;
		theke.eingabe = 'B-4711';
		theke.fuehreAktionAus(null, null);
		await vi.advanceTimersByTimeAsync(0);

		expect(vi.mocked(apiClient.post).mock.lastCall?.[1]).toMatchObject({ query: 'B-4711' });
		expect(offen, 'die Liste ging unter dem leeren Feld auf').toBe(false);
		theke.stoppeZeitgeber();
	});
});
