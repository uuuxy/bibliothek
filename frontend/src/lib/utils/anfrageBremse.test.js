import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { holeTrotzBremse, WIEDERHOLUNGEN_NACH_BREMSE } from './anfrageBremse.js';
import { apiPost } from '../apiFetch.js';

// Die Anfragebremse des Servers antwortet 429 mit „Retry-After: 1“ (internal/api/anfrage_bremse.go),
// die Bremse der Anmeldung 429 ohne Wartezeit.
const abgewiesen = () =>
	new Response('{"error":"Zu viele Anfragen in kurzer Zeit. Bitte einen Moment warten."}', {
		status: 429,
		headers: { 'Retry-After': '1' }
	});
const gebucht = () => new Response('{"ok":true}', { status: 200 });

/** @param {(() => Response)[]} antworten der Reihe nach; die letzte gilt für jeden weiteren Aufruf */
function serverAntwortet(...antworten) {
	let n = 0;
	return vi.spyOn(globalThis, 'fetch').mockImplementation(async (_url, init) => {
		if (init?.signal?.aborted) throw new DOMException('Abgebrochen', 'AbortError');
		return antworten[Math.min(n++, antworten.length - 1)]();
	});
}

describe('holeTrotzBremse', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		vi.spyOn(Math, 'random').mockReturnValue(0);
	});
	afterEach(() => {
		vi.useRealTimers();
		vi.restoreAllMocks();
	});

	it('schickt eine abgewiesene Anfrage nach einer Sekunde unverändert noch einmal', async () => {
		const fetchMock = serverAntwortet(abgewiesen, gebucht);
		const init = { method: 'POST', body: '{"query":"B-1"}' };

		const antwort = holeTrotzBremse('/api/action', init);
		await vi.advanceTimersByTimeAsync(999);
		expect(fetchMock).toHaveBeenCalledTimes(1);
		await vi.advanceTimersByTimeAsync(1);

		expect((await antwort).status).toBe(200);
		expect(fetchMock.mock.calls).toEqual([
			['/api/action', init],
			['/api/action', init]
		]);
	});

	it('wartet jedes Mal doppelt so lange und gibt nach drei Wiederholungen die Abweisung weiter', async () => {
		const fetchMock = serverAntwortet(abgewiesen);

		const antwort = holeTrotzBremse('/api/titel');
		const zeitpunkte = [];
		for (const ms of [1000, 2000, 4000]) {
			await vi.advanceTimersByTimeAsync(ms - 1);
			zeitpunkte.push(fetchMock.mock.calls.length);
			await vi.advanceTimersByTimeAsync(1);
		}

		expect(zeitpunkte).toEqual([1, 2, 3]);
		expect((await antwort).status).toBe(429);
		expect(fetchMock).toHaveBeenCalledTimes(1 + WIEDERHOLUNGEN_NACH_BREMSE);
	});

	it('wiederholt keine 429 ohne Wartezeit: Die Meldung der Anmeldebremse kommt gleich an', async () => {
		const fetchMock = serverAntwortet(
			() => new Response('{"error":"Zu viele fehlgeschlagene Anmeldungen."}', { status: 429 })
		);

		expect((await holeTrotzBremse('/login')).status).toBe(429);
		expect(fetchMock).toHaveBeenCalledTimes(1);
	});

	it('bricht das Warten mit der Frist ab', async () => {
		serverAntwortet(abgewiesen, gebucht);
		const frist = new AbortController();

		const antwort = holeTrotzBremse('/api/titel', { signal: frist.signal });
		const fehler = expect(antwort).rejects.toThrow('Abgebrochen');
		await vi.advanceTimersByTimeAsync(100);
		frist.abort();
		await fehler;
	});
});

describe('apiFetch und die Anfragebremse', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => {
		vi.useRealTimers();
		vi.restoreAllMocks();
	});

	it('eine Abweisung der Bremse erreicht den Aufrufer nicht', async () => {
		document.cookie = 'csrf_token=probe';
		serverAntwortet(abgewiesen, gebucht);

		const antwort = apiPost('/api/action', { query: 'B-1' });
		await vi.advanceTimersByTimeAsync(1250);

		expect(await antwort).toEqual({ ok: true });
	});
});
