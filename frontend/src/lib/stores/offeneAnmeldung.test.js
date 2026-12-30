import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../apiFetch.js';
import { bewacheOffeneAnmeldung } from './offeneAnmeldung.js';

const FRISTEN = '/api/einstellungen/sitzung';
const SPERREN = '/api/auth/sperren';
const AKTIVITAET = 'bibliothek.aktivitaet';
const MINUTE = 60_000;

/** @type {Record<string, { status: number, body?: any }>} */
let server;
const aufrufe = () => vi.mocked(apiFetch).mock.calls.map(([url]) => String(url));
const bedient = () => localStorage.setItem(AKTIVITAET, String(Date.now()));

/**
 * Der Katalog oder der Monitor steht im selben Browser, in dem das Personal angemeldet ist: Die
 * Anwendung selbst ist verlassen, ihre Uhren laufen nicht.
 */
describe('bewacheOffeneAnmeldung', () => {
	async function oeffneSeite() {
		bewacheOffeneAnmeldung();
		await vi.advanceTimersByTimeAsync(0);
	}

	beforeEach(() => {
		vi.useFakeTimers();
		localStorage.clear();
		server = {
			[FRISTEN]: { status: 200, body: { theke_leeren_minuten: 5, sperre_minuten: 15 } },
			[SPERREN]: { status: 200, body: { gesperrt: true } }
		};
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(async (url) => {
			const a = server[String(url)];
			return /** @type {any} */ ({
				ok: a.status < 300,
				status: a.status,
				json: async () => a.body ?? {}
			});
		});
	});

	afterEach(() => {
		// Damit endet auch das Nachsehen der geöffneten Seite.
		vi.clearAllTimers();
		vi.useRealTimers();
	});

	it('sperrt am Server, wenn die Frist seit der letzten Bedienung um ist, und sagt es den Fenstern', async () => {
		bedient();
		await oeffneSeite();
		await vi.advanceTimersByTimeAsync(14 * MINUTE);
		expect(aufrufe()).not.toContain(SPERREN);

		await vi.advanceTimersByTimeAsync(MINUTE);
		expect(aufrufe()).toContain(SPERREN);
		expect(localStorage.getItem('bibliothek.sperre')).toMatch(/^gesperrt:/);
	});

	it('wartet, solange in einem anderen Fenster gearbeitet wird', async () => {
		bedient();
		await oeffneSeite();
		for (let i = 0; i < 6; i++) {
			await vi.advanceTimersByTimeAsync(10 * MINUTE);
			bedient();
		}
		expect(aufrufe()).not.toContain(SPERREN);
	});

	it('fragt nichts, wo nie jemand gearbeitet hat', async () => {
		await oeffneSeite();
		await vi.advanceTimersByTimeAsync(60 * MINUTE);
		expect(aufrufe()).toEqual([]);
	});

	it.each([
		['niemand angemeldet ist', { [FRISTEN]: { status: 401 } }, 1],
		['schon gesperrt ist', { [FRISTEN]: { status: 423 } }, 1],
		[
			'die Sperre ausgeschaltet ist',
			{ [FRISTEN]: { status: 200, body: { sperre_minuten: 0 } } },
			1
		],
		['der Server gesperrt hat', {}, 2],
		['der Server nicht sperren kann', { [SPERREN]: { status: 200, body: { gesperrt: false } } }, 2]
	])('fragt nur einmal, wenn %s', async (_, antworten, anfragen) => {
		Object.assign(server, antworten);
		localStorage.setItem(AKTIVITAET, String(Date.now() - 60 * MINUTE));
		await oeffneSeite();
		await vi.advanceTimersByTimeAsync(30 * MINUTE);
		expect(aufrufe()).toHaveLength(anfragen);
	});

	it('fängt nach der nächsten Bedienung wieder an', async () => {
		localStorage.setItem(AKTIVITAET, String(Date.now() - 60 * MINUTE));
		await oeffneSeite();
		vi.mocked(apiFetch).mockClear();
		bedient();
		await vi.advanceTimersByTimeAsync(16 * MINUTE);
		expect(aufrufe()).toContain(SPERREN);
	});

	it('fragt kein zweites Mal, solange die erste Antwort fehlt', async () => {
		localStorage.setItem(AKTIVITAET, String(Date.now() - 60 * MINUTE));
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		await oeffneSeite();
		await vi.advanceTimersByTimeAsync(10 * MINUTE);
		expect(aufrufe()).toEqual([FRISTEN]);
	});

	it('gibt nicht auf, solange der Server nicht antwortet', async () => {
		server[FRISTEN] = { status: 503 };
		localStorage.setItem(AKTIVITAET, String(Date.now() - 60 * MINUTE));
		await oeffneSeite();
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		await vi.advanceTimersByTimeAsync(MINUTE);
		expect(aufrufe()).not.toContain(SPERREN);

		server[FRISTEN] = { status: 200, body: { sperre_minuten: 15 } };
		server[SPERREN] = { status: 503 };
		await vi.advanceTimersByTimeAsync(MINUTE);
		expect(localStorage.getItem('bibliothek.sperre')).toBeNull();

		server[SPERREN] = { status: 200, body: { gesperrt: true } };
		await vi.advanceTimersByTimeAsync(MINUTE);
		expect(localStorage.getItem('bibliothek.sperre')).toMatch(/^gesperrt:/);
	});
});
