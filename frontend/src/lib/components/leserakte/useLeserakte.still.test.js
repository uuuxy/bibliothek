import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../../apiFetch.js', async (original) => ({
	...(await original()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { useLeserakte } from './useLeserakte.svelte.js';

// Die Live-Leitung lädt die offene Akte still neu: Niemand an diesem Platz hat etwas getan. Scheiterte ein
// solches Laden, verschwand die Akte samt allem, was darüber offen war, und mit ihr jede angefangene Eingabe.

const ok = (/** @type {any} */ koerper) => () => serverAntwort(200, koerper);
const fehler503 = () => serverAntwort(503, { error: 'Datenbank nicht erreichbar' });
const ohneVerbindung = () => Promise.reject(new Error('Keine Verbindung zum Server'));
const unlesbar = () => ({
	ok: true,
	status: 200,
	json: () => Promise.reject(new SyntaxError('<'))
});

/** Was der Server je Teil antwortet; ohne Angabe Anna mit je einem Eintrag. @param {Record<string, (id?: string) => any>} [teile] */
function antworte(teile = {}) {
	vi.mocked(apiFetch).mockImplementation(async (url) => {
		const id = /schueler(?:_id=|\/)(\w+)/.exec(String(url))?.[1];
		const teil = /vormerkungen|schadensfaelle|bescheide/.exec(String(url))?.[0] ?? 'profil';
		const vorgabe = teil === 'profil' ? { id, vorname: 'Anna' } : [{ id: `${teil}-${id}` }];
		return (teile[teil] ?? ok(vorgabe))(id);
	});
}

/** Eine Akte von A, über der alles offen ist, was über ihr stehen kann. */
async function offeneAkte() {
	antworte();
	const st = useLeserakte();
	await st.ladeAkte('A');
	st.oeffneSchaden({ id: 'exemplar', ausleihe_id: 'ausleihe' });
	[st.sperreOffen, st.loeschfrageOffen, st.kameraOffen] = [true, true, true];
	return st;
}

/** @param {ReturnType<typeof useLeserakte>} st */
const offen = (st) => [st.schadenOffen, st.sperreOffen, st.loeschfrageOffen, st.kameraOffen];
/** @param {ReturnType<typeof useLeserakte>} st */
const listen = (st) => [st.vormerkungen, st.gebuehren, st.bescheide].map((l) => l.map((z) => z.id));
const LISTEN_VON_A = [['vormerkungen-A'], ['schadensfaelle-A'], ['bescheide-A']];

beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	vi.mocked(apiFetch).mockReset();
});

describe('Akte still nachladen', () => {
	for (const [name, antwort] of /** @type {[string, () => any][]} */ ([
		['eine Fehlantwort', fehler503],
		['keine Verbindung', ohneVerbindung],
		['ein unlesbarer Körper', unlesbar]
	])) {
		it(`${name}: Akte, Listen und offene Dialoge bleiben, und es meldet false`, async () => {
			const st = await offeneAkte();
			antworte({
				profil: antwort,
				vormerkungen: antwort,
				schadensfaelle: antwort,
				bescheide: antwort
			});
			expect(await st.ladeNeu({ still: true })).toBe(false);
			expect(st.akte?.id).toBe('A');
			expect(listen(st)).toEqual(LISTEN_VON_A);
			expect(offen(st)).toEqual([true, true, true, true]);
			expect([st.ladefehler, st.fehlendeListen, st.laedt]).toEqual(['', [], false]);
		});
	}

	it('zeigt, was kam, und meldet true, wenn alles kam', async () => {
		const st = await offeneAkte();
		antworte({ profil: ok({ id: 'A', vorname: 'Annika' }), schadensfaelle: ok([]) });
		expect(await st.ladeNeu({ still: true })).toBe(true);
		expect(st.akte?.vorname).toBe('Annika');
		expect(listen(st)).toEqual([['vormerkungen-A'], [], ['bescheide-A']]);
		expect(offen(st)).toEqual([true, true, true, true]);
	});

	it('eine Liste, die nicht kam, bleibt stehen, und es meldet false', async () => {
		const st = await offeneAkte();
		antworte({ profil: ok({ id: 'A', vorname: 'Annika' }), schadensfaelle: fehler503 });
		expect(await st.ladeNeu({ still: true })).toBe(false);
		expect(st.akte?.vorname).toBe('Annika');
		expect(listen(st)).toEqual(LISTEN_VON_A);
		expect(st.fehlendeListen, 'die Liste steht da').toEqual([]);
	});

	// Was schon vorher fehlte, steht nicht da: Der Vermerk bleibt, bis die Liste kommt.
	it('der Vermerk einer Liste, die schon fehlte, bleibt, bis sie kommt', async () => {
		antworte({ schadensfaelle: fehler503 });
		const st = useLeserakte();
		expect(await st.ladeAkte('A')).toBe(false);
		const vermerk = [{ name: 'Gebühren', grund: 'Datenbank nicht erreichbar' }];
		expect(st.fehlendeListen).toEqual(vermerk);

		antworte({ schadensfaelle: fehler503, bescheide: ohneVerbindung });
		await st.ladeNeu({ still: true });
		expect(st.fehlendeListen).toEqual(vermerk);

		antworte();
		expect(await st.ladeNeu({ still: true })).toBe(true);
		expect([st.fehlendeListen, listen(st)]).toEqual([[], LISTEN_VON_A]);
	});

	// Gelöscht, zusammengeführt oder das Recht entzogen: Die Akte ist nicht mehr da, und ein Dialog über ihr
	// schriebe auf einen Leser, den es nicht gibt. Die Antwort kam, also kein neuer Versuch.
	for (const status of [403, 404]) {
		it(`${status} nimmt die Akte und alles, was darüber offen ist`, async () => {
			const st = await offeneAkte();
			antworte({ profil: () => serverAntwort(status, { error: 'Leser nicht gefunden' }) });
			expect(await st.ladeNeu({ still: true })).toBe(true);
			expect([st.akte, st.ladefehler]).toEqual([null, 'Leser nicht gefunden']);
			expect(offen(st)).toEqual([false, false, false, false]);
		});
	}

	// Nach dem eigenen Scan sähe die alte Akte aus, als wäre nichts gebucht.
	it('lautes Scheitern zeigt den Fehler und schließt, was offen ist', async () => {
		const st = await offeneAkte();
		antworte({ profil: fehler503 });
		expect(await st.ladeNeu()).toBe(false);
		expect([st.akte, st.ladefehler]).toEqual([null, 'Datenbank nicht erreichbar']);
		expect(offen(st)).toEqual([false, false, false, false]);
	});

	// Der eigene Scan lädt laut, sein Rundruf gleich darauf still. Gälte das stille, bliebe die alte Akte.
	it('überholt ein stilles Laden ein lautes, gilt es als laut', async () => {
		const st = await offeneAkte();
		antworte({ profil: fehler503 });
		const laut = st.ladeNeu();
		expect(await st.ladeNeu({ still: true })).toBe(false);
		expect(st.akte, 'die Akte von vor dem Scan').toBeNull();
		await laut;

		// Danach ist ein stilles wieder still.
		antworte();
		await st.ladeNeu();
		antworte({ profil: fehler503 });
		await st.ladeNeu({ still: true });
		expect(st.akte?.id).toBe('A');
	});

	// Es gibt nichts, was stehen bleiben könnte: Der Grund gehört auf den Bildschirm.
	it('ohne Akte nennt auch das stille Laden den Grund', async () => {
		antworte({ profil: ohneVerbindung });
		const st = useLeserakte();
		await st.ladeAkte('A');
		antworte({ profil: fehler503 });
		expect(await st.ladeNeu({ still: true })).toBe(false);
		expect([st.akte, st.ladefehler]).toEqual([null, 'Datenbank nicht erreichbar']);

		antworte();
		expect(await st.ladeNeu({ still: true })).toBe(true);
		expect(st.akte?.id).toBe('A');
	});
});

// Wer neu lädt, meint den Leser, der zuletzt geöffnet wurde, auch wenn noch der vorige zu sehen ist.
describe('Akte neu laden, während der nächste Leser lädt', () => {
	/** Anna steht da, Ben lädt noch. */
	async function annaOffenBenLaedt() {
		antworte();
		const st = useLeserakte();
		await st.ladeAkte('A');
		const ben = st.ladeAkte('B');
		vi.mocked(apiFetch).mockClear();
		return { st, ben };
	}
	const abrufeVonA = () =>
		vi.mocked(apiFetch).mock.calls.filter(([url]) => /schueler(_id=|\/)A/.test(String(url)));

	it('eine Meldung der Leitung holt den vorigen nicht zurück', async () => {
		const { st, ben } = await annaOffenBenLaedt();
		await Promise.all([st.ladeNeu({ still: true }), ben]);
		expect([st.akte?.id, st.laedt, abrufeVonA()]).toEqual(['B', false, []]);
	});

	it('eine gespeicherte Maske, ein Foto und eine Sperre des vorigen holen ihn nicht zurück', async () => {
		const { st, ben } = await annaOffenBenLaedt();
		st.nachBearbeiten('A', true);
		st.nachFoto('/p.jpg', true);
		st.nachSperre({ id: 'A', is_manually_blocked: true, ist_gesperrt: true });
		await ben;
		await vi.waitFor(() => expect(st.laedt).toBe(false));
		expect([st.akte?.id, abrufeVonA()]).toEqual(['B', []]);
	});

	it('ein gemeldeter Schaden des vorigen holt ihn nicht zurück', async () => {
		antworte();
		vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, { status: 'ok' }));
		const st = useLeserakte();
		await st.ladeAkte('A');
		st.oeffneSchaden({ id: 'exemplar', ausleihe_id: 'ausleihe' });
		const schaden = st.meldeSchaden('A', 'nass', 5, 'beschaedigt');
		/** @type {(() => void)[]} */
		const gib = [];
		antworte({
			profil: (id) => new Promise((ja) => gib.push(() => ja(serverAntwort(200, { id }))))
		});
		const ben = st.ladeAkte('B');
		await schaden;
		expect(apiClient.post).toHaveBeenCalledOnce();
		for (const g of gib) g();
		await ben;
		await vi.waitFor(() => expect(st.laedt).toBe(false));
		expect([st.akte?.id, abrufeVonA().length]).toEqual(['B', 4]);
		expect(apiFetch, 'Anna und Ben je einmal').toHaveBeenCalledTimes(8);
	});
});
