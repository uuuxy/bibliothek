import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiClient: { patch: vi.fn() },
	apiGet: vi.fn(),
	apiPost: vi.fn(),
	apiDelete: vi.fn()
}));
vi.mock('./snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../liveEvents.js', () => ({ abonniereNeuladen: vi.fn(() => () => {}) }));

import { apiClient, apiDelete, apiGet } from '../apiFetch.js';
import { abonniereNeuladen } from '../liveEvents.js';
import { snackbars } from './snackbars.svelte.js';
import { warenkorb } from './warenkorb.svelte.js';

/** @param {string} id @param {number} [menge] */
const zeile = (id, menge = 1) =>
	/** @type {any} */ ({ id, titel: id, menge, preis: 0, preis_vorschlag: 0, mittel: 'land' });

/** Eine Antwort, die erst kommt, wenn der Test sie gibt. */
function spaeteAntwort() {
	/** @type {(wert: any) => void} */
	let gib = () => {};
	const antwort = new Promise((fertig) => (gib = fertig));
	return { antwort, gib };
}

/** @param {any[]} liste */
const korbAntwort = (liste) => /** @type {any} */ ({ ok: true, json: async () => liste });

beforeEach(() => {
	vi.clearAllMocks();
	warenkorb.verwirf();
});

// Zwei Klicks auf „+“ gehen nacheinander hinaus: Kämen sie in anderer Reihenfolge an, bliebe die
// Menge des ersten stehen. Was dazwischen antwortet, ersetzt die Anzeige nicht.
describe('warenkorb: Änderungen nacheinander', () => {
	it('schickt die zweite erst nach der ersten und zeigt danach den Stand des Servers', async () => {
		warenkorb.positionen = [zeile('a', 1)];
		const erste = spaeteAntwort();
		const zweite = spaeteAntwort();
		vi.mocked(apiClient.patch)
			.mockImplementationOnce(() => erste.antwort)
			.mockImplementationOnce(() => zweite.antwort);

		void warenkorb.aendere(warenkorb.positionen[0], { menge: 2 });
		void warenkorb.aendere(warenkorb.positionen[0], { menge: 3 });
		await Promise.resolve();
		expect(apiClient.patch).toHaveBeenCalledTimes(1);

		erste.gib(korbAntwort([zeile('a', 2)]));
		await vi.waitFor(() => expect(apiClient.patch).toHaveBeenCalledTimes(2));
		expect(warenkorb.positionen[0].menge).toBe(3);

		zweite.gib(korbAntwort([zeile('a', 3)]));
		expect(await warenkorb.abgeschlossen()).toBe(true);
		expect(vi.mocked(apiClient.patch).mock.calls.map((c) => c[1])).toEqual([
			{ menge: 2 },
			{ menge: 3 }
		]);
		expect(warenkorb.positionen[0].menge).toBe(3);
	});

	it('nennt den Grund einer abgelehnten Änderung und zeigt wieder den Stand des Servers', async () => {
		warenkorb.positionen = [zeile('a', 200)];
		vi.mocked(apiClient.patch).mockResolvedValueOnce(
			/** @type {any} */ (
				new Response(JSON.stringify({ error: 'Die Menge muss zwischen 1 und 200 liegen' }), {
					status: 400
				})
			)
		);
		vi.mocked(apiGet).mockResolvedValueOnce([zeile('a', 200)]);

		const kam = await warenkorb.aendere(warenkorb.positionen[0], { menge: 201 });
		await warenkorb.abgeschlossen();

		expect(kam).toBe(false);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Die Menge muss zwischen 1 und 200 liegen',
			'error'
		);
		expect(apiGet).toHaveBeenCalledWith('/api/warenkorb');
		expect(warenkorb.positionen[0].menge).toBe(200);
	});

	// Scheitert eine Änderung, während die Bestellung wartet, kommt erst der Stand des Servers zurück,
	// und abgeschlossen() sagt es: Sonst bestellte das Fenster, was der Server eben abgelehnt hat.
	it('wartet vor der Bestellung auch das Neuladen nach einer gescheiterten Änderung ab', async () => {
		warenkorb.positionen = [zeile('a', 5), zeile('b', 2)];
		const aenderung = spaeteAntwort();
		const neu = spaeteAntwort();
		vi.mocked(apiClient.patch).mockImplementationOnce(() => aenderung.antwort);
		vi.mocked(apiGet).mockImplementationOnce(() => neu.antwort);

		void warenkorb.aendere(warenkorb.positionen[0], { menge: 6 });
		let fertig = false;
		const bestellbar = warenkorb.abgeschlossen().then((ja) => ((fertig = true), ja));
		aenderung.gib(new Response(JSON.stringify({ error: 'Nicht im Warenkorb' }), { status: 404 }));
		await vi.waitFor(() => expect(apiGet).toHaveBeenCalledTimes(1));
		expect(fertig).toBe(false);

		neu.gib([zeile('b', 2)]);
		expect(await bestellbar).toBe(false);
		expect(warenkorb.positionen.map((p) => p.id)).toEqual(['b']);
	});

	// Was nur im Speicher unterwegs ist, verwürfe ein Neuladen ohne Meldung; ein Laden nicht.
	it('lässt den Browser vor dem Neuladen fragen, solange eine Änderung unterwegs ist', async () => {
		const fragt = () => {
			const ereignis = new Event('beforeunload', { cancelable: true });
			window.dispatchEvent(ereignis);
			return ereignis.defaultPrevented;
		};
		const abruf = spaeteAntwort();
		vi.mocked(apiGet).mockImplementationOnce(() => abruf.antwort);
		const laden = warenkorb.lade();
		expect(fragt()).toBe(false);
		abruf.gib([zeile('a', 1)]);
		await laden;

		const aenderung = spaeteAntwort();
		vi.mocked(apiClient.patch).mockImplementationOnce(() => aenderung.antwort);
		void warenkorb.aendere(warenkorb.positionen[0], { menge: 2 });
		expect(fragt()).toBe(true);
		aenderung.gib(korbAntwort([zeile('a', 2)]));
		await warenkorb.abgeschlossen();
		expect(fragt()).toBe(false);
	});

	// Der erste Posten steht an der Stelle 0; auch er geht weg.
	it('nimmt einen Posten sofort heraus, auch den ersten', async () => {
		warenkorb.positionen = [zeile('a'), zeile('b')];
		vi.mocked(apiDelete).mockResolvedValueOnce([zeile('b')]);
		const weg = warenkorb.entferne(warenkorb.positionen[0]);
		expect(warenkorb.positionen.map((p) => p.id)).toEqual(['b']);
		await weg;
		expect(apiDelete).toHaveBeenCalledWith('/api/warenkorb/a');
		expect(warenkorb.positionen.map((p) => p.id)).toEqual(['b']);
	});
});

describe('warenkorb: Laden', () => {
	it('wartet hinter einer Änderung und fragt für zwei Signale einmal', async () => {
		warenkorb.positionen = [zeile('a', 1)];
		const aenderung = spaeteAntwort();
		vi.mocked(apiClient.patch).mockImplementationOnce(() => aenderung.antwort);
		vi.mocked(apiGet).mockResolvedValue([zeile('a', 2), zeile('b')]);

		void warenkorb.aendere(warenkorb.positionen[0], { menge: 2 });
		const erstes = warenkorb.lade();
		const zweites = warenkorb.lade();
		expect(zweites).toBe(erstes);
		await Promise.resolve();
		expect(apiGet).not.toHaveBeenCalled();

		aenderung.gib(korbAntwort([zeile('a', 2)]));
		expect(await erstes).toBe(true);
		expect(apiGet).toHaveBeenCalledTimes(1);
		expect(warenkorb.positionen.map((p) => [p.id, p.menge])).toEqual([
			['a', 2],
			['b', 1]
		]);
	});

	it('lässt jede Zeile an ihrem Objekt und einen gescheiterten Abruf ohne Wirkung', async () => {
		warenkorb.positionen = [zeile('a', 1)];
		const vorher = warenkorb.positionen[0];
		vi.mocked(apiGet).mockResolvedValueOnce([zeile('a', 4)]);
		await warenkorb.lade();
		expect(warenkorb.positionen[0]).toBe(vorher);
		expect(vorher.menge).toBe(4);

		vi.mocked(apiGet).mockRejectedValueOnce(
			Object.assign(new Error('kein Netz'), { handled: true })
		);
		expect(await warenkorb.lade()).toBe(false);
		expect(warenkorb.positionen.map((p) => p.menge)).toEqual([4]);
	});

	it('vergisst beim Abmelden, was noch unterwegs ist', async () => {
		const abruf = spaeteAntwort();
		vi.mocked(apiGet).mockImplementationOnce(() => abruf.antwort);
		const laden = warenkorb.lade();
		await vi.waitFor(() => expect(apiGet).toHaveBeenCalledTimes(1));
		warenkorb.verwirf();
		abruf.gib([zeile('a')]);
		await laden;
		expect(warenkorb.positionen).toEqual([]);
	});

	// Was vor dem Abmelden angereiht war, liefe sonst unter der Anmeldung des nächsten Kontos, und
	// dessen Laden hinge an einem, dessen Antwort nicht mehr gilt.
	it('schickt nach dem Abmelden nichts Angereihtes mehr, und das nächste Konto lädt selbst', async () => {
		warenkorb.positionen = [zeile('a', 1)];
		const aenderung = spaeteAntwort();
		vi.mocked(apiClient.patch).mockImplementationOnce(() => aenderung.antwort);
		void warenkorb.aendere(warenkorb.positionen[0], { menge: 2 });
		void warenkorb.aendere(warenkorb.positionen[0], { menge: 3 });
		void warenkorb.lade();
		await vi.waitFor(() => expect(apiClient.patch).toHaveBeenCalledTimes(1));
		warenkorb.verwirf();

		vi.mocked(apiGet).mockResolvedValueOnce([zeile('a', 2)]);
		const naechstes = warenkorb.lade();
		aenderung.gib(korbAntwort([zeile('a', 2)]));
		expect(await naechstes).toBe(true);
		// Was hinter der ersten Änderung wartete, hätte jetzt Zeit hinauszugehen.
		await new Promise((weiter) => setTimeout(weiter));
		expect(apiClient.patch).toHaveBeenCalledTimes(1);
		expect(apiGet).toHaveBeenCalledTimes(1);
		expect(warenkorb.positionen.map((p) => [p.id, p.menge])).toEqual([['a', 2]]);
	});

	it('lädt auf „warenkorb“ und auf „bestellstand“ neu', () => {
		const abmelden = warenkorb.abonniere();
		expect(vi.mocked(abonniereNeuladen).mock.calls.map((c) => c[0])).toEqual([
			'warenkorb',
			'bestellstand'
		]);
		abmelden();
	});
});
