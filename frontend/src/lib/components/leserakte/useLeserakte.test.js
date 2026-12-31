import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { useLeserakte } from './useLeserakte.svelte.js';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';
import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';

// Die Akte lädt vier Dinge nebeneinander: Stammdaten, Vormerkungen, Gebühren, Bescheide.
//
// Bis zum Rasterdurchgang am 06.09.2026 stand dort dreimal `if (res.ok)` ohne `else` und
// ohne Sequenznummer. Fiel genau eine der drei Anfragen aus — 500, oder 429 vom
// Rate-Limiter, es sind drei parallele Anfragen je Akte —, behielt dieser Teil die Werte
// des VORHER geöffneten Schülers, während Kopf und Ausleihen schon zum neuen gehörten.
//
// Bei den Gebühren ist das nicht nur Anzeige: LeserGebuehrenKarte schreibt auf die
// Fall-ID der Zeile („Zahlung verbucht", „Storno"). Ein Klick auf der Akte von B hätte
// die Zahlung einem Schadensfall von A gutgeschrieben — Kopf, Ausdruck und Audit zeigen B.
vi.mock('../../apiFetch.js', async (original) => ({
	// leseApiFehler bleibt die ECHTE Funktion: Der Test unten prüft genau, was sie aus
	// einer Fehlerantwort macht.
	...(await original()),
	apiFetch: vi.fn()
}));

/** @param {any} body */
const ok = (body) => ({ ok: true, json: async () => body });
const fehler = { ok: false, status: 500, json: async () => ({}) };

describe('useLeserakte.ladeAkte', () => {
	// Mit Klammern, ohne Rückgabe: mockReset() gibt das Mock zurück, und Vitest ruft einen
	// zurückgegebenen Funktionswert nach dem Test als Aufräumer auf — apiFetch() ohne
	// Argumente. Solange jede Implementierung auflöste, fiel das nicht auf; die erste
	// ablehnende (Netzwerkfehler-Fall, 15.09.2026) ließ den Aufräumer werfen.
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
	});

	// Die Warteliste hängt an manage_vormerkungen; das Recht der Akte öffnet sie nicht.
	it('fragt ohne das Recht nicht nach der Warteliste und vermerkt nichts', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_students']
		});
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			String(url).includes('/schadensfaelle') || String(url).includes('/bescheide')
				? /** @type {any} */ (ok([]))
				: /** @type {any} */ (ok({ id: 'A', vorname: 'Anna' }))
		);
		const st = useLeserakte();
		await st.ladeAkte('A');

		const pfade = vi.mocked(apiFetch).mock.calls.map(([pfad]) => String(pfad));
		expect(pfade.some((p) => p.includes('vormerkungen'))).toBe(false);
		expect(st.vormerkungen).toEqual([]);
		expect(st.fehlendeListen).toEqual([]);
	});

	it('lässt die Gebühren des vorigen Schülers nicht stehen', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			if (u.includes('schadensfaelle')) return /** @type {any} */ (ok([{ id: 'f-A' }]));
			if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: 'A', vorname: 'Anna' }));
		});
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.gebuehren).toEqual([{ id: 'f-A' }]);

		// Schüler B: die Gebühren-Anfrage scheitert.
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			if (u.includes('schadensfaelle')) return /** @type {any} */ (fehler);
			if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: 'B', vorname: 'Ben' }));
		});
		await st.ladeAkte('B');
		expect(st.akte?.id).toBe('B');
		expect(st.gebuehren, 'Gebühren von A stehen unter dem Namen von B').toEqual([]);
	});

	// Dieselbe Klasse für die Bescheide (seit 12.09.2026 in der Akte): Ein Bescheid nennt
	// Referenznummer, Betrag und Frist. Der von A unter dem Namen von B wäre die Auskunft,
	// mit der Eltern in der Bibliothek stehen.
	it('lässt die Bescheide des vorigen Schülers nicht stehen', async () => {
		/** @param {string} id */
		const antworten = (id, bescheideOk) =>
			vi.mocked(apiFetch).mockImplementation(async (url) => {
				const u = String(url);
				if (u.includes('bescheide')) {
					return /** @type {any} */ (bescheideOk ? ok([{ id: 'bescheid-' + id }]) : fehler);
				}
				if (u.includes('schadensfaelle')) return /** @type {any} */ (ok([]));
				if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
				return /** @type {any} */ (ok({ id, vorname: id }));
			});

		const st = useLeserakte();
		antworten('A', true);
		await st.ladeAkte('A');
		expect(st.bescheide).toEqual([{ id: 'bescheid-A' }]);

		antworten('B', false);
		await st.ladeAkte('B');
		expect(st.akte?.id).toBe('B');
		expect(st.bescheide, 'der Bescheid von A steht unter dem Namen von B').toEqual([]);
	});

	// Ein gescheiterter Abruf ist kein „kein Bescheid" (Review 14.09.2026): Eltern
	// stehen mit dem Brief in der Bibliothek, GET …/bescheide läuft in 503 — die Akte zeigte
	// keine Karte, und die Auskunft lautete „bei uns liegt kein Bescheid vor". Seit dem
	// 15.09.2026 steht der Ausfall in fehlendeListen, wie in der Buch-Akte (useBuchakte).
	/** @param {Record<string, any>} je Antwort je Teil-URL; ohne Eintrag: ok und leer */
	const antwortenJe = (je) =>
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			for (const [teil, antwort] of Object.entries(je)) if (u.includes(teil)) return antwort;
			if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
			if (u.includes('schadensfaelle') || u.includes('bescheide'))
				return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: 'A', vorname: 'Anna' }));
		});

	it('vermerkt einen gescheiterten Abruf, statt ihn als „nichts da" zu zeigen', async () => {
		antwortenJe({ bescheide: { ok: false, status: 503, json: async () => ({}) } });
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.bescheide).toEqual([]);
		expect(st.fehlendeListen, 'der Ausfall muss in der Akte sichtbar sein').toEqual([
			{ name: 'Bescheide', grund: 'Fehler 503' }
		]);

		antwortenJe({
			schadensfaelle: fehler,
			vormerkungen: { ok: false, status: 504, json: async () => ({}) }
		});
		await st.ladeAkte('A');
		expect(st.fehlendeListen.map((l) => l.name)).toEqual(['Reservierungen', 'Gebühren']);
	});

	// Der Grund des Servers stand nicht da: „Nicht geladen: Reservierungen" und bei der Akte selbst
	// „Die Daten dieses Lesers konnten nicht abgerufen werden".
	it('nennt den Grund, wenn die Akte oder eine Liste nicht kam', async () => {
		antwortenJe({ vormerkungen: serverAntwort(503, { error: 'Datenbank nicht erreichbar' }) });
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.akte?.id).toBe('A');
		expect(st.fehlendeListen).toEqual([
			{ name: 'Reservierungen', grund: 'Datenbank nicht erreichbar' }
		]);

		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(404, { error: 'Leser nicht gefunden' }));
		await st.ladeAkte('A');
		expect(st.akte).toBeNull();
		expect(st.ladefehler).toBe('Leser nicht gefunden');
	});

	// Kam nur eine Liste ohne Antwort zurück, verschwand die ganze Akte hinter „Akte nicht
	// geladen". Wie bei einer Fehlantwort steht die Akte jetzt da, und nur die Liste fehlt.
	it('zeigt die Akte, wenn nur eine Liste ohne Antwort bleibt', async () => {
		antwortenJe({});
		const ohneNetz = new Error('Keine Verbindung zum Server');
		const vorher = /** @type {(url: any, o: any) => Promise<any>} */ (
			vi.mocked(apiFetch).getMockImplementation()
		);
		vi.mocked(apiFetch).mockImplementation(async (url, o) => {
			if (String(url).includes('bescheide')) throw ohneNetz;
			return vorher(url, o);
		});
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.akte?.id).toBe('A');
		expect(st.ladefehler).toBe('');
		expect(st.fehlendeListen).toEqual([
			{ name: 'Bescheide', grund: 'Keine Verbindung zum Server' }
		]);
	});

	it('403 (Rolle ohne Einsicht) und eine leere Liste sind kein Ladefehler', async () => {
		antwortenJe({ bescheide: { ok: false, status: 403, json: async () => ({}) } });
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.bescheide).toEqual([]);
		expect(st.fehlendeListen).toEqual([]);

		antwortenJe({});
		await st.ladeAkte('A');
		expect(st.fehlendeListen).toEqual([]);
	});

	it('ein Netzwerkfehler lässt keinen Vermerk des vorigen Laufs stehen und setzt alle', async () => {
		antwortenJe({ bescheide: { ok: false, status: 503, json: async () => ({}) } });
		const st = useLeserakte();
		await st.ladeAkte('A');
		// Der Netzwerkfehler wird im Hook protokolliert (console.error) — hier stumm, wie in liveEvents.test.js.
		vi.spyOn(console, 'error').mockImplementation(() => {});
		vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));
		await st.ladeAkte('B');
		expect(st.fehlendeListen.map((l) => l.name)).toEqual([
			'Reservierungen',
			'Gebühren',
			'Bescheide'
		]);
		expect(st.ladefehler).toBe('Keine Verbindung zum Server');
	});

	// Ein Rumpf, der sich nicht lesen lässt, ist ein Ladefehler: Die Akte des vorigen Lesers bleibt
	// nicht stehen, und die Seite nennt den Grund.
	it('ein unlesbarer Rumpf nennt den Fehler und räumt den vorigen Leser ab', async () => {
		antwortenJe({});
		const st = useLeserakte();
		await st.ladeAkte('A');
		vi.spyOn(console, 'error').mockImplementation(() => {});
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => {
					throw new SyntaxError('Unexpected token < in JSON');
				}
			})
		);
		await st.ladeAkte('B');
		expect(st.akte).toBeNull();
		expect(st.ladefehler).not.toBe('');
	});

	it('lässt die überholte Antwort nicht gewinnen', async () => {
		/** @type {() => void} */
		let loesenA = () => {};
		const aKam = new Promise((r) => (loesenA = /** @type {any} */ (r)));
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			const istA = u.includes('/A');
			if (istA) await aKam;
			if (u.includes('schadensfaelle')) return /** @type {any} */ (ok([]));
			if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: istA ? 'A' : 'B', vorname: istA ? 'Anna' : 'Ben' }));
		});
		const st = useLeserakte();
		const langsam = st.ladeAkte('A');
		await st.ladeAkte('B');
		expect(st.akte?.id).toBe('B');
		loesenA();
		await langsam;
		expect(st.akte?.id, 'die ältere Antwort hat die jüngere überschrieben').toBe('B');
		expect(st.laedt).toBe(false);
	});

	// Auch das Lesen eines Rumpfs dauert: Die Antworten zu A können schon da sein, während der
	// Rumpf ihrer Schadensfälle erst nach der ganzen Akte von B gelesen ist.
	it('mischt keine Schadensfälle des vorigen Lesers in die Akte, deren Rumpf zuletzt gelesen ist', async () => {
		/** @type {(daten: unknown) => void} */
		let gibFaelleA = () => {};
		const faelleA = vi.fn(() => new Promise((ja) => (gibFaelleA = ja)));
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			const istA = u.includes('/A');
			if (u.includes('schadensfaelle'))
				return /** @type {any} */ (istA ? { ok: true, json: faelleA } : ok([{ id: 'fall-B' }]));
			if (u.includes('vormerkungen')) return /** @type {any} */ (ok([]));
			if (u.includes('bescheide')) return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: istA ? 'A' : 'B' }));
		});
		const st = useLeserakte();
		const langsam = st.ladeAkte('A');
		await vi.waitFor(() => expect(faelleA).toHaveBeenCalled());
		await st.ladeAkte('B');
		gibFaelleA([{ id: 'fall-A' }]);
		await langsam;

		expect(st.akte?.id).toBe('B');
		expect(
			st.gebuehren.map((/** @type {any} */ f) => f.id),
			'„Zahlung verbucht" schriebe auf den Schadensfall von A'
		).toEqual(['fall-B']);
	});

	it('schließt beim Schülerwechsel jedes offene Blatt', () => {
		const st = useLeserakte();
		st.bearbeitenOffen = true;
		st.schadenOffen = true;
		st.sperreOffen = true;
		st.loeschfrageOffen = true;
		st.kameraOffen = true;
		st.schliesseAlleBlaetter();
		expect([
			st.bearbeitenOffen,
			st.schadenOffen,
			st.sperreOffen,
			st.loeschfrageOffen,
			st.kameraOffen
		]).toEqual([false, false, false, false, false]);
	});

	// Nach jedem Scan lädt die Theke denselben Leser neu, über die Antwort und die Live-Leitung.
	// laedt schaltet in Leserakte.svelte den Ladekreis statt des Profils: Die Akte verschwand
	// so je Scan zweimal und blendete sich neu ein.
	it('lässt die Akte desselben Lesers beim Neuladen stehen; ein anderer Leser lädt sichtbar', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			if (u.includes('schadensfaelle') || u.includes('bescheide') || u.includes('vormerkungen'))
				return /** @type {any} */ (ok([]));
			return /** @type {any} */ (ok({ id: u.endsWith('/B') ? 'B' : 'A', vorname: 'X' }));
		});
		const st = useLeserakte();
		await st.ladeAkte('A');
		expect(st.laedt).toBe(false);

		const neuLaden = st.ladeAkte('A');
		expect(st.laedt, 'die Akte desselben Lesers verschwindet beim Neuladen').toBe(false);
		expect(st.akte?.id).toBe('A');
		await neuLaden;

		const anderer = st.ladeAkte('B');
		expect(st.laedt).toBe(true);
		await anderer;
		expect([st.akte?.id, st.laedt]).toEqual(['B', false]);
	});
});

// Der Mensch an der Theke liest den Satz des Servers, nicht seinen JSON-Rumpf.
//
// Fund: Die Ersatzforderung antwortet mit {"error": "…"}, und der Toast
// zeigte `Error: {"error":"…"}` — mit Klammern und Anführungszeichen. Wer an der Theke
// steht, soll lesen können, was los ist.
describe('useLeserakte: Fehlermeldungen', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		snackbars.toasts.forEach((t) => snackbars.removeToast(t.id));
		vi.stubGlobal(
			'open',
			vi.fn(() => ({ closed: false, close: vi.fn(), location: { replace: vi.fn() } }))
		);
	});
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('zeigt den Satz des Servers statt seines JSON-Rumpfs', async () => {
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const u = String(url);
			if (u.includes('/api/print/rechnung/')) {
				return /** @type {any} */ ({
					ok: false,
					status: 404,
					text: async () => JSON.stringify({ error: 'Keine offene Forderung ohne Bescheid.' })
				});
			}
			return /** @type {any} */ ({ ok: true, json: async () => ({ id: 'A', vorname: 'Anna' }) });
		});

		const hook = useLeserakte();
		await hook.ladeAkte('A');
		await hook.zeigeRechnung();

		// Über die Meldungen der Anwendung, nicht über eine eigene Fläche der Akte.
		const meldung = snackbars.toasts.at(-1);
		expect(meldung?.type).toBe('error');
		expect(meldung?.message).toBe('Keine offene Forderung ohne Bescheid.');
	});
});

// Kontoauszug und Rechnung tragen den Namen des Kindes; als Download blieben sie im
// Download-Ordner des Arbeitsplatzes liegen. Sie gehen im Tab auf (utils/pdfImFenster.js).
describe('useLeserakte: Kontoauszug und Rechnung im Tab', () => {
	const erzeuge = URL.createObjectURL;
	/** @type {{ closed: boolean, close: any, location: { replace: any } }} */
	let fenster;

	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		fenster = { closed: false, close: vi.fn(), location: { replace: vi.fn() } };
		vi.stubGlobal(
			'open',
			vi.fn(() => fenster)
		);
		URL.createObjectURL = vi.fn(() => 'blob:akte');
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			if (String(url).startsWith('/api/print/')) {
				return /** @type {any} */ ({ ok: true, blob: async () => new Blob(['%PDF']) });
			}
			return /** @type {any} */ ({ ok: true, json: async () => ({ id: 'A', vorname: 'Anna' }) });
		});
	});
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
		URL.createObjectURL = erzeuge;
	});

	it('öffnet beide im Tab und lädt keine Datei herunter', async () => {
		const anker = vi.spyOn(HTMLAnchorElement.prototype, 'click');
		const hook = useLeserakte();
		await hook.ladeAkte('A');

		await hook.zeigeKontoauszug();
		await hook.zeigeRechnung();

		expect(vi.mocked(apiFetch).mock.calls.map(([url]) => url)).toEqual(
			expect.arrayContaining(['/api/print/kontoauszug/A', '/api/print/rechnung/A'])
		);
		expect(fenster.location.replace).toHaveBeenCalledTimes(2);
		expect(fenster.location.replace).toHaveBeenCalledWith('blob:akte');
		expect(anker).not.toHaveBeenCalled();
	});
});

// Das Fenster für den Kontoauszug öffnet vor der Antwort. Sperrt es der Browser, sagt die Akte das;
// lehnt der Server ab, steht sein Grund da; sonst bleibt es still.
describe('useLeserakte.zeigeKontoauszug', () => {
	/** @param {any} antwort */
	async function zeige(antwort) {
		vi.mocked(apiFetch).mockImplementation(async (url) =>
			String(url).includes('/kontoauszug/')
				? antwort
				: /** @type {any} */ (ok({ id: 'A', vorname: 'Anna' }))
		);
		const st = useLeserakte();
		await st.ladeAkte('A');
		const meldung = vi.spyOn(snackbars, 'addToast').mockClear();
		await st.zeigeKontoauszug();
		return meldung;
	}

	afterEach(() => vi.restoreAllMocks());

	it('nennt ein gesperrtes Fenster', async () => {
		vi.spyOn(window, 'open').mockReturnValue(null);
		const meldung = await zeige(ok({}));
		expect(meldung).toHaveBeenCalledWith(PDF_BLOCKIERT, 'warning');
	});

	it('nennt den Grund einer Ablehnung', async () => {
		vi.spyOn(window, 'open').mockReturnValue(/** @type {any} */ ({ close: vi.fn() }));
		const meldung = await zeige(serverAntwort(404, { error: 'Keine aktiven Ausleihen' }));
		expect(meldung).toHaveBeenCalledWith('Keine aktiven Ausleihen', 'error');
	});

	it('bleibt still, wenn das PDF kommt', async () => {
		URL.createObjectURL = vi.fn(() => 'blob:probe');
		URL.revokeObjectURL = vi.fn();
		vi.spyOn(window, 'open').mockReturnValue(
			/** @type {any} */ ({ close: vi.fn(), closed: true, location: { replace: vi.fn() } })
		);
		const meldung = await zeige({ ok: true, blob: async () => new Blob(['%PDF']) });
		expect(meldung).not.toHaveBeenCalled();
	});
});

describe('useLeserakte.nachFoto', () => {
	// Eine späte Antwort trifft nur die Aufnahme, aus der sie kam (ui/dialogAnfrage.svelte.js).
	it('schließt nur die Aufnahme, aus der das Foto kam', () => {
		const st = useLeserakte();
		st.kameraOffen = true;
		st.nachFoto('/p.jpg', false);
		expect(st.kameraOffen, 'eine später geöffnete Aufnahme schließt').toBe(true);
		st.nachFoto('/p.jpg', true);
		expect(st.kameraOffen).toBe(false);
	});
});
