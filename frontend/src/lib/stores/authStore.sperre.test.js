import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { authStore, registriereStartPruefung } from './authStore.svelte.js';

const KONTO = { user_id: 'u1', email: 'theke@schule.example', rolle: 'admin', permissions: ['*'] };

/**
 * Stellt den Server je Pfad und merkt die Reihenfolge der Anfragen.
 * @param {Record<string, { status: number, body?: any }>} antworten
 * @returns {string[]} die angefragten Pfade, in der Reihenfolge ihres Eintreffens
 */
function serverAntwortet(antworten) {
	/** @type {string[]} */
	const pfade = [];
	// @ts-expect-error  Test-Double: Teilobjekt statt vollständiger Response
	globalThis.fetch = vi.fn(async (url) => {
		pfade.push(String(url));
		const a = antworten[String(url)] ?? { status: 200, body: {} };
		return {
			ok: a.status >= 200 && a.status < 300,
			status: a.status,
			json: async () => a.body ?? {}
		};
	});
	return pfade;
}

/**
 * Der Start in die Sperre: Der Server beantwortet ihn mit 423 (neu geladen, neuer Tab), oder das
 * Programm war länger zu als die Frist (leerlaufSperre.pruefeStart). Die Anwendung darf nicht
 * aufgehen — auch nicht für einen Augenblick.
 */
describe('authStore: Start in die Sperre', () => {
	/** @type {ReturnType<typeof vi.fn>} */
	let eventSource;
	/** @type {{ amServer: boolean, angemeldet: boolean }[]} */
	let pruefungen;
	let fristVorbei = false;

	beforeEach(() => {
		eventSource = vi.fn(function () {
			return { addEventListener: vi.fn(), close: vi.fn() };
		});
		// @ts-expect-error  Test-Double: Stub statt vollständiger EventSource
		globalThis.EventSource = eventSource;
		localStorage.clear();
		authStore.isLoggedIn = false;
		authStore.currentUser = null;
		authStore.sessionChecked = false;
		pruefungen = [];
		fristVorbei = false;
		registriereStartPruefung(async (amServer) => {
			pruefungen.push({ amServer, angemeldet: authStore.isLoggedIn });
			return amServer || fristVorbei;
		});
	});
	afterEach(() => {
		authStore.stopSessionRefresh();
		authStore.haltLiveAn();
		registriereStartPruefung(async (amServer) => amServer);
		localStorage.clear();
	});

	it('423: angemeldet, aber nur mit der E-Mail-Adresse — keine Rechte, keine Live-Leitung', async () => {
		serverAntwortet({
			'/api/auth/me': { status: 423, body: { error: 'gesperrt', email: KONTO.email } }
		});

		await authStore.restoreSession();

		expect(authStore.sessionChecked).toBe(true);
		expect(
			authStore.isLoggedIn,
			'sonst stünde die Anmeldemaske statt des Sperrbildschirms da'
		).toBe(true);
		expect(authStore.currentUser).toEqual({ email: KONTO.email, permissions: [] });
		expect(
			eventSource,
			'hinter der Sperre beantwortet der Server /events nicht'
		).not.toHaveBeenCalled();
	});

	it.each([
		['423', { status: 423, body: { email: KONTO.email } }, true],
		['200', { status: 200, body: KONTO }, false]
	])('%s: verdeckt wird, bevor die Anwendung als angemeldet gilt', async (_, antwort, amServer) => {
		serverAntwortet({ '/api/auth/me': antwort });
		await authStore.restoreSession();
		expect(
			pruefungen,
			'erst angemeldet, dann verdeckt: Die Anwendung würde einmal gerendert'
		).toEqual([{ amServer, angemeldet: false }]);
	});

	it('200, aber die Frist ist vorbei: gesperrt wie nach 423, ohne Rechte und ohne Live-Leitung', async () => {
		fristVorbei = true;
		serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
		await authStore.restoreSession();
		expect(authStore.isLoggedIn, 'sonst stünde die Anmeldemaske da').toBe(true);
		expect(authStore.currentUser).toEqual({ email: KONTO.email, permissions: [] });
		expect(eventSource).not.toHaveBeenCalled();
	});

	it('200 innerhalb der Frist: der Start fragt nur den Zustand der Anmeldung und geht auf', async () => {
		const pfade = serverAntwortet({ '/api/auth/me': { status: 200, body: KONTO } });
		await authStore.restoreSession();
		expect(pfade).toEqual(['/api/auth/me']);
		expect(authStore.currentUser?.rolle).toBe('admin');
	});

	it('ohne Anmeldung wird nichts geprüft', async () => {
		serverAntwortet({ '/api/auth/me': { status: 401 } });
		await authStore.restoreSession();
		expect(authStore.isLoggedIn).toBe(false);
		expect(pruefungen).toEqual([]);
	});
});
